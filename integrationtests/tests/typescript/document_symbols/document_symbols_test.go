package document_symbols_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dreadful-dev/mcp-language-server/integrationtests/tests/common"
	"github.com/dreadful-dev/mcp-language-server/integrationtests/tests/typescript/internal"
	"github.com/dreadful-dev/mcp-language-server/internal/tools"
)

// TestGetDocumentSymbols tests the GetDocumentSymbols tool with TypeScript files
func TestGetDocumentSymbols(t *testing.T) {
	suite := internal.GetTestSuite(t)

	ctx, cancel := context.WithTimeout(suite.Context, 10*time.Second)
	defer cancel()

	workspaceDir := filepath.Join("..", "..", "..", "workspaces", "typescript")

	tests := []struct {
		name           string
		filename       string
		symbolKinds    []string
		expectedSymbol string
		snapshotName   string
	}{
		{
			name:           "AllSymbolsInMain",
			filename:       "main.ts",
			symbolKinds:    nil, // All symbols
			expectedSymbol: "TestFunction",
			snapshotName:   "all_symbols_main",
		},
		{
			name:           "OnlyFunctions",
			filename:       "main.ts", 
			symbolKinds:    []string{"Function"},
			expectedSymbol: "TestFunction",
			snapshotName:   "functions_only",
		},
		{
			name:           "OnlyClassesAndInterfaces",
			filename:       "main.ts",
			symbolKinds:    []string{"Class", "Interface"},
			expectedSymbol: "TestClass",
			snapshotName:   "classes_interfaces_only",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			filePath := filepath.Join(workspaceDir, tc.filename)
			
			// Call the GetDocumentSymbols tool
			result, err := tools.GetDocumentSymbols(ctx, suite.Client, filePath, tc.symbolKinds)
			if err != nil {
				t.Fatalf("Failed to get document symbols: %v", err)
			}

			// Check that the result contains expected symbol
			if tc.expectedSymbol != "" && !strings.Contains(result, tc.expectedSymbol) {
				t.Errorf("Document symbols do not contain expected symbol: %s\nResult:\n%s", tc.expectedSymbol, result)
			}

			// Use snapshot testing to verify exact output
			common.SnapshotTest(t, "typescript", "document_symbols", tc.snapshotName, result)
		})
	}
}