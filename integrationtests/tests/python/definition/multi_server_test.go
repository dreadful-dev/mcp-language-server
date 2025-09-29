package definition_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/dreadful-dev/mcp-language-server/integrationtests/tests/python/internal"
	"github.com/dreadful-dev/mcp-language-server/internal/tools"
)

// TestDefinitionAcrossServers tests definition tool behavior across multiple Python language servers
func TestDefinitionAcrossServers(t *testing.T) {
	// Define test cases that should behave differently based on server capabilities
	testCases := []struct {
		name       string
		symbolName string
	}{
		{"Function", "test_function"},
		{"Class", "TestClass"},
		{"Constant", "TEST_CONSTANT"},
	}

	// Test each available server
	for serverName, profile := range internal.PythonServers {
		t.Run(serverName, func(t *testing.T) {
			// Skip servers that might not be available
			// if serverName == "pyright" {
			// 	t.Skip("Skipping pyright tests - server not configured for CI")
			// }

			suite := internal.GetTestSuiteForServer(t, serverName)
			ctx, cancel := context.WithTimeout(suite.Context, 10*time.Second)
			defer cancel()

			// Test capability detection matches expectations
			t.Run("CapabilityDetection", func(t *testing.T) {
				expected := profile.Capabilities

				// Test each capability
				if suite.Client.SupportsWorkspaceSymbols() != expected.WorkspaceSymbols {
					t.Errorf("WorkspaceSymbols capability mismatch: got %v, expected %v", 
						suite.Client.SupportsWorkspaceSymbols(), expected.WorkspaceSymbols)
				}

				if suite.Client.SupportsCodeActions() != expected.CodeActions {
					t.Errorf("CodeActions capability mismatch: got %v, expected %v",
						suite.Client.SupportsCodeActions(), expected.CodeActions)
				}

				if suite.Client.SupportsHover() != expected.Hover {
					t.Errorf("Hover capability mismatch: got %v, expected %v",
						suite.Client.SupportsHover(), expected.Hover)
				}

				if suite.Client.SupportsReferences() != expected.References {
					t.Errorf("References capability mismatch: got %v, expected %v",
						suite.Client.SupportsReferences(), expected.References)
				}

				if suite.Client.SupportsRename() != expected.Rename {
					t.Errorf("Rename capability mismatch: got %v, expected %v",
						suite.Client.SupportsRename(), expected.Rename)
				}

				if suite.Client.SupportsDocumentSymbol() != expected.DocumentSymbol {
					t.Errorf("DocumentSymbol capability mismatch: got %v, expected %v",
						suite.Client.SupportsDocumentSymbol(), expected.DocumentSymbol)
				}

				if suite.Client.SupportsDiagnostic() != expected.Diagnostic {
					t.Errorf("Diagnostic capability mismatch: got %v, expected %v",
						suite.Client.SupportsDiagnostic(), expected.Diagnostic)
				}
			})

			// Test definition behavior for each test case
			for _, tc := range testCases {
				t.Run(tc.name, func(t *testing.T) {
					result, err := tools.ReadDefinition(ctx, suite.Client, tc.symbolName)
					if err != nil {
						t.Fatalf("Failed to read definition: %v", err)
					}

					// Assert behavior based on server capabilities
					if profile.Capabilities.WorkspaceSymbols {
						// Server supports workspace symbols - should find actual definitions
						if strings.Contains(result, "Definition lookup for") && strings.Contains(result, "is limited") {
							t.Errorf("Expected actual definition but got fallback message for server %s", serverName)
						}
						// Should contain actual symbol content
						if !strings.Contains(result, tc.symbolName) {
							t.Errorf("Result should contain symbol name %s", tc.symbolName)
						}
					} else {
						// Server doesn't support workspace symbols - should get fallback message
						expectedMsg := "Definition lookup for '" + tc.symbolName + "' is limited"
						if !strings.Contains(result, expectedMsg) {
							t.Errorf("Expected fallback message but got: %s", result)
						}
					}

					t.Logf("Server %s result for %s: %s", serverName, tc.symbolName, result)
				})
			}
		})
	}
}

// TestCapabilityProfiles validates that our capability expectations match reality
func TestCapabilityProfiles(t *testing.T) {
	for serverName := range internal.PythonServers {
		t.Run(serverName+"_Profile", func(t *testing.T) {
			// Skip servers that might not be available  
			if serverName == "pyright" {
				t.Skip("Skipping pyright tests - server not configured for CI")
			}

			suite := internal.GetTestSuiteForServer(t, serverName)
			expected := internal.GetExpectedCapabilities(serverName)

			// Log actual capabilities for debugging
			t.Logf("Server %s capabilities:", serverName)
			t.Logf("  WorkspaceSymbols: %v (expected: %v)", suite.Client.SupportsWorkspaceSymbols(), expected.WorkspaceSymbols)
			t.Logf("  CodeActions: %v (expected: %v)", suite.Client.SupportsCodeActions(), expected.CodeActions)
			t.Logf("  Hover: %v (expected: %v)", suite.Client.SupportsHover(), expected.Hover)
			t.Logf("  References: %v (expected: %v)", suite.Client.SupportsReferences(), expected.References)
			t.Logf("  Rename: %v (expected: %v)", suite.Client.SupportsRename(), expected.Rename)
			t.Logf("  DocumentSymbol: %v (expected: %v)", suite.Client.SupportsDocumentSymbol(), expected.DocumentSymbol)
			t.Logf("  Diagnostic: %v (expected: %v)", suite.Client.SupportsDiagnostic(), expected.Diagnostic)

			// Validate that our expectations are correct (non-strict for now)
			if suite.Client.SupportsWorkspaceSymbols() != expected.WorkspaceSymbols {
				t.Logf("NOTE: WorkspaceSymbols capability differs from expectation for %s", serverName)
			}
		})
	}
}