package diagnostics_test

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/dreadful-dev/mcp-language-server/integrationtests/tests/typescript/internal"
	"github.com/dreadful-dev/mcp-language-server/internal/protocol"
)

// TestDiagnosticFieldAnalysis analyzes what diagnostic fields are populated by language servers
func TestDiagnosticFieldAnalysis(t *testing.T) {
	suite := internal.GetTestSuite(t)

	ctx, cancel := context.WithTimeout(suite.Context, 10*time.Second)
	defer cancel()

	// Create a file with various error types to get comprehensive diagnostics
	fileContent := `
// File with comprehensive errors for field analysis
import { NonExistentImport, AnotherMissing } from './missing-module';

function testFunction(): string {
  let unusedVariable = "not used";
  const wrongType: number = "should be number"; // Type error
  return wrongType; // Return type error
}

// Interface implementation error
interface RequiredInterface {
  requiredMethod(): void;
  requiredProperty: string;
}

class IncompleteClass implements RequiredInterface {
  // Missing required members - should generate helpful diagnostics
}

// Duplicate declaration error
function duplicateFunction() {}
function duplicateFunction() {} // Duplicate

export { testFunction };
`
	
	testFilePath := filepath.Join(suite.WorkspaceDir, "comprehensive_errors.ts")
	err := suite.WriteFile("comprehensive_errors.ts", fileContent)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Open the file to trigger diagnostics
	err = suite.Client.OpenFile(ctx, testFilePath)
	if err != nil {
		t.Fatalf("Failed to open test file: %v", err)
	}

	// Wait for diagnostics to be generated
	time.Sleep(5 * time.Second)

	// Get diagnostics directly from LSP client
	uri := protocol.DocumentUri("file://" + testFilePath)
	diagnostics := suite.Client.GetFileDiagnostics(uri)

	t.Logf("=== DIAGNOSTIC FIELD ANALYSIS ===")
	t.Logf("Found %d diagnostics", len(diagnostics))

	// Track which fields are being used
	fieldUsage := map[string]int{
		"Range":              0,
		"Severity":           0,
		"Code":               0,
		"CodeDescription":    0,
		"Source":             0,
		"Message":            0,
		"Tags":               0,
		"RelatedInformation": 0,
		"Data":               0,
	}

	for i, diag := range diagnostics {
		t.Logf("\n--- Diagnostic #%d ---", i+1)
		
		// Analyze Range - always present
		fieldUsage["Range"]++
		t.Logf("✓ Range: L%d:C%d to L%d:C%d", 
			diag.Range.Start.Line+1, diag.Range.Start.Character+1,
			diag.Range.End.Line+1, diag.Range.End.Character+1)
		
		// Analyze Severity
		if diag.Severity != 0 {
			fieldUsage["Severity"]++
			t.Logf("✓ Severity: %v (%s)", diag.Severity, getSeverityString(diag.Severity))
		}
		
		// Analyze Message - always present
		fieldUsage["Message"]++
		t.Logf("✓ Message: %q", diag.Message)
		
		// Analyze Source
		if diag.Source != "" {
			fieldUsage["Source"]++
			t.Logf("✓ Source: %q", diag.Source)
		}
		
		// Analyze Code
		if diag.Code != nil {
			fieldUsage["Code"]++
			t.Logf("✓ Code: %v (type: %T)", diag.Code, diag.Code)
		}
		
		// Analyze CodeDescription
		if diag.CodeDescription != nil {
			fieldUsage["CodeDescription"]++
			t.Logf("✓ CodeDescription: %+v", diag.CodeDescription)
		}
		
		// Analyze Tags
		if len(diag.Tags) > 0 {
			fieldUsage["Tags"]++
			t.Logf("✓ Tags: %v", diag.Tags)
			for _, tag := range diag.Tags {
				t.Logf("  - Tag value: %d", tag)
			}
		}
		
		// Analyze RelatedInformation
		if len(diag.RelatedInformation) > 0 {
			fieldUsage["RelatedInformation"]++
			t.Logf("✓ RelatedInformation: %d items", len(diag.RelatedInformation))
			for j, rel := range diag.RelatedInformation {
				t.Logf("  Related #%d: %q at %s L%d:C%d", j+1, rel.Message, 
					rel.Location.URI, rel.Location.Range.Start.Line+1, rel.Location.Range.Start.Character+1)
			}
		}
		
		// Analyze Data
		if diag.Data != nil {
			fieldUsage["Data"]++
			t.Logf("✓ Data: %s", string(*diag.Data))
		}
		
		// Show complete JSON for first few diagnostics
		if i < 2 {
			diagJSON, err := json.MarshalIndent(diag, "", "  ")
			if err == nil {
				t.Logf("Raw JSON:\n%s", diagJSON)
			}
		}
	}

	// Summary of field usage
	t.Logf("\n=== FIELD USAGE SUMMARY ===")
	for field, count := range fieldUsage {
		percentage := float64(count) / float64(len(diagnostics)) * 100
		if count > 0 {
			t.Logf("✓ %s: Used in %d/%d diagnostics (%.1f%%)", field, count, len(diagnostics), percentage)
		} else {
			t.Logf("✗ %s: NOT USED", field)
		}
	}

	// Identify what we're currently using vs missing
	t.Logf("\n=== CURRENT IMPLEMENTATION ANALYSIS ===")
	currentlyUsed := []string{"Range", "Severity", "Message", "Source", "Code"}
	potentiallyMissing := []string{"CodeDescription", "Tags", "RelatedInformation", "Data"}

	t.Logf("Currently used fields:")
	for _, field := range currentlyUsed {
		if fieldUsage[field] > 0 {
			t.Logf("  ✓ %s - USED", field)
		} else {
			t.Logf("  ✗ %s - Available but not populated by language server", field)
		}
	}

	t.Logf("Potentially missing fields:")
	for _, field := range potentiallyMissing {
		if fieldUsage[field] > 0 {
			t.Logf("  ⚠️  %s - AVAILABLE but NOT USED in our output (POTENTIAL ENHANCEMENT)", field)
		} else {
			t.Logf("  ✗ %s - Not populated by language server", field)
		}
	}
}

func getSeverityString(severity protocol.DiagnosticSeverity) string {
	switch severity {
	case protocol.SeverityError:
		return "ERROR"
	case protocol.SeverityWarning:
		return "WARNING"
	case protocol.SeverityInformation:
		return "INFO"
	case protocol.SeverityHint:
		return "HINT"
	default:
		return "UNKNOWN"
	}
}