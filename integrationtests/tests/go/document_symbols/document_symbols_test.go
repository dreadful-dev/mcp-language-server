package document_symbols_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dreadful-dev/mcp-language-server/integrationtests/tests/common"
	"github.com/dreadful-dev/mcp-language-server/integrationtests/tests/go/internal"
	"github.com/dreadful-dev/mcp-language-server/internal/tools"
)

// TestGetDocumentSymbols tests the GetDocumentSymbols tool with various Go files
func TestGetDocumentSymbols(t *testing.T) {
	suite := internal.GetTestSuite(t)

	ctx, cancel := context.WithTimeout(suite.Context, 10*time.Second)
	defer cancel()

	workspaceDir := filepath.Join("..", "..", "..", "workspaces", "go")

	tests := []struct {
		name           string
		filename       string
		symbolKinds    []string
		expectedSymbol string
		snapshotName   string
	}{
		{
			name:           "AllSymbolsInTypes",
			filename:       "types.go",
			symbolKinds:    nil, // All symbols
			expectedSymbol: "SharedStruct",
			snapshotName:   "all_symbols_types",
		},
		{
			name:           "OnlyFunctions",
			filename:       "main.go", 
			symbolKinds:    []string{"Function"},
			expectedSymbol: "FooBar",
			snapshotName:   "functions_only",
		},
		{
			name:           "OnlyStructsAndInterfaces",
			filename:       "types.go",
			symbolKinds:    []string{"Struct", "Interface"},
			expectedSymbol: "SharedInterface",
			snapshotName:   "structs_interfaces_only",
		},
		{
			name:           "MainFile",
			filename:       "main.go",
			symbolKinds:    nil,
			expectedSymbol: "main",
			snapshotName:   "main_file",
		},
		{
			name:           "HelperFile",
			filename:       "helper.go",
			symbolKinds:    nil,
			expectedSymbol: "helper",
			snapshotName:   "helper_file",
		},
		{
			name:           "OnlyMethods",
			filename:       "types.go",
			symbolKinds:    []string{"Method"},
			expectedSymbol: "Method",
			snapshotName:   "methods_only",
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

			// Check that filtered results only contain expected types
			if tc.symbolKinds != nil {
				for _, kind := range tc.symbolKinds {
					if !strings.Contains(result, kind) && !strings.Contains(result, "No symbols found") {
						t.Errorf("Expected to find symbol kind: %s in filtered results", kind)
					}
				}
			}

			// Use snapshot testing to verify exact output
			common.SnapshotTest(t, "go", "document_symbols", tc.snapshotName, result)
		})
	}
}

// TestGetDocumentSymbolsErrors tests error conditions
func TestGetDocumentSymbolsErrors(t *testing.T) {
	suite := internal.GetTestSuite(t)

	ctx, cancel := context.WithTimeout(suite.Context, 10*time.Second)
	defer cancel()

	t.Run("NonexistentFile", func(t *testing.T) {
		filePath := "/nonexistent/file.go"
		
		_, err := tools.GetDocumentSymbols(ctx, suite.Client, filePath, nil)
		if err == nil {
			t.Error("Expected error for nonexistent file")
		}
	})
}