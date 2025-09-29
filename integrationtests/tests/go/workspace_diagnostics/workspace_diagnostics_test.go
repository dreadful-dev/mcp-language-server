package workspace_diagnostics_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/dreadful-dev/mcp-language-server/integrationtests/tests/common"
	"github.com/dreadful-dev/mcp-language-server/integrationtests/tests/go/internal"
	"github.com/dreadful-dev/mcp-language-server/internal/tools"
)

// TestGetWorkspaceDiagnostics tests the GetWorkspaceDiagnostics tool with Go workspace
func TestGetWorkspaceDiagnostics(t *testing.T) {
	suite := internal.GetTestSuite(t)

	ctx, cancel := context.WithTimeout(suite.Context, 10*time.Second)
	defer cancel()

	tests := []struct {
		name             string
		showCodeActions  bool
		expectDiagnostic bool
		snapshotName     string
	}{
		{
			name:             "BasicWorkspaceDiagnostics",
			showCodeActions:  false,
			expectDiagnostic: true,
			snapshotName:     "basic_workspace",
		},
		{
			name:             "WorkspaceDiagnosticsWithCodeActions",
			showCodeActions:  true,
			expectDiagnostic: true,
			snapshotName:     "workspace_with_actions",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Call the GetWorkspaceDiagnostics tool
			result, err := tools.GetWorkspaceDiagnostics(ctx, suite.Client, tc.showCodeActions)
			if err != nil {
				t.Fatalf("Failed to get workspace diagnostics: %v", err)
			}

			// Log the result for inspection
			t.Logf("showCodeActions: %t -> Result:\n%s", tc.showCodeActions, result)

			// Basic sanity checks
			if !strings.Contains(result, "Workspace Diagnostics Summary") {
				t.Errorf("Workspace diagnostics should contain summary header")
			}

			// Use snapshot testing to verify exact output
			common.SnapshotTest(t, "go", "workspace_diagnostics", tc.snapshotName, result)
		})
	}
}

// TestWorkspaceDiagnosticsErrors tests error conditions
func TestWorkspaceDiagnosticsErrors(t *testing.T) {
	suite := internal.GetTestSuite(t)

	ctx, cancel := context.WithTimeout(suite.Context, 5*time.Second)
	defer cancel()

	t.Run("BasicFunctionality", func(t *testing.T) {
		// Just test that the function doesn't crash and returns something reasonable
		result, err := tools.GetWorkspaceDiagnostics(ctx, suite.Client, false)
		if err != nil {
			t.Fatalf("GetWorkspaceDiagnostics should not error with basic usage: %v", err)
		}

		// Should return a string (even if no diagnostics found)
		if result == "" {
			t.Error("Expected some result, even if no diagnostics found")
		}

		// Should contain workspace summary
		if !strings.Contains(result, "Workspace Diagnostics Summary") {
			t.Error("Expected workspace diagnostics summary in output")
		}

		t.Logf("Basic test result: %s", result)
	})
}