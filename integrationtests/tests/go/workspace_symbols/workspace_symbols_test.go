package workspace_symbols_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/dreadful-dev/mcp-language-server/integrationtests/tests/common"
	"github.com/dreadful-dev/mcp-language-server/integrationtests/tests/go/internal"
	"github.com/dreadful-dev/mcp-language-server/internal/tools"
)

// TestGetWorkspaceSymbols tests the GetWorkspaceSymbols tool with Go workspace
func TestGetWorkspaceSymbols(t *testing.T) {
	suite := internal.GetTestSuite(t)

	ctx, cancel := context.WithTimeout(suite.Context, 10*time.Second)
	defer cancel()

	tests := []struct {
		name           string
		query          string
		expectedSymbol string
		snapshotName   string
	}{
		{
			name:           "EmptyQuery_GetAllSymbols",
			query:          "",
			expectedSymbol: "main",
			snapshotName:   "all_symbols",
		},
		{
			name:           "SearchForMain",
			query:          "main",
			expectedSymbol: "main",
			snapshotName:   "search_main",
		},
		{
			name:           "SearchForShared",
			query:          "Shared",
			expectedSymbol: "SharedStruct",
			snapshotName:   "search_shared",
		},
		{
			name:           "SearchForFunction",
			query:          "Function",
			expectedSymbol: "HelperFunction",
			snapshotName:   "search_function",
		},
		{
			name:           "NoMatches",
			query:          "NonExistentSymbol",
			expectedSymbol: "",
			snapshotName:   "no_matches",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Call the GetWorkspaceSymbols tool
			result, err := tools.GetWorkspaceSymbols(ctx, suite.Client, tc.query)
			if err != nil {
				t.Fatalf("Failed to get workspace symbols: %v", err)
			}

			// Check that the result contains expected symbol (if specified)
			if tc.expectedSymbol != "" && !strings.Contains(result, tc.expectedSymbol) {
				t.Errorf("Workspace symbols do not contain expected symbol: %s\nResult:\n%s", tc.expectedSymbol, result)
			}

			// Log the result for inspection
			t.Logf("Query: '%s' -> Result:\n%s", tc.query, result)

			// Use snapshot testing to verify exact output
			common.SnapshotTest(t, "go", "workspace_symbols", tc.snapshotName, result)
		})
	}
}

// TestWorkspaceSymbolsErrors tests error conditions
func TestWorkspaceSymbolsErrors(t *testing.T) {
	suite := internal.GetTestSuite(t)

	ctx, cancel := context.WithTimeout(suite.Context, 5*time.Second)
	defer cancel()

	t.Run("BasicFunctionality", func(t *testing.T) {
		// Just test that the function doesn't crash and returns something reasonable
		result, err := tools.GetWorkspaceSymbols(ctx, suite.Client, "test")
		if err != nil {
			t.Fatalf("GetWorkspaceSymbols should not error with basic query: %v", err)
		}

		// Should return a string (even if no matches)
		if result == "" {
			t.Error("Expected some result, even if no matches found")
		}

		t.Logf("Basic test result: %s", result)
	})
}