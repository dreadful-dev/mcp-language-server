package definition_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/dreadful-dev/mcp-language-server/integrationtests/tests/common"
	"github.com/dreadful-dev/mcp-language-server/integrationtests/tests/python/internal"
	"github.com/dreadful-dev/mcp-language-server/internal/tools"
)

// TestReadDefinition tests the ReadDefinition tool with various Python type definitions using default server
func TestReadDefinition(t *testing.T) {
	suite := internal.GetTestSuite(t) // Uses default server (pylsp)

	ctx, cancel := context.WithTimeout(suite.Context, 10*time.Second)
	defer cancel()

	tests := []struct {
		name         string
		symbolName   string
		expectedText string
		snapshotName string
		mayFail      bool // Some symbols might not be found
	}{
		{
			name:         "Function",
			symbolName:   "test_function",
			expectedText: "Definition lookup for 'test_function' is limited", // pylsp doesn't support workspace symbols
			snapshotName: "function",
		},
		{
			name:         "Class",
			symbolName:   "TestClass",
			expectedText: "Definition lookup for 'TestClass' is limited", // pylsp doesn't support workspace symbols
			snapshotName: "class",
		},
		{
			name:         "Method",
			symbolName:   "test_method",
			expectedText: "Definition lookup for 'test_method' is limited", // pylsp doesn't support workspace symbols
			snapshotName: "method",
		},
		{
			name:         "StaticMethod",
			symbolName:   "static_method",
			expectedText: "Definition lookup for 'static_method' is limited", // pylsp doesn't support workspace symbols
			snapshotName: "static-method",
		},
		{
			name:         "Constant",
			symbolName:   "TEST_CONSTANT",
			expectedText: "Definition lookup for 'TEST_CONSTANT' is limited", // pylsp doesn't support workspace symbols
			snapshotName: "constant",
		},
		{
			name:         "Variable",
			symbolName:   "test_variable",
			expectedText: "Definition lookup for 'test_variable' is limited", // pylsp doesn't support workspace symbols
			snapshotName: "variable",
		},
		{
			name:         "DerivedClass",
			symbolName:   "DerivedClass",
			expectedText: "Definition lookup for 'DerivedClass' is limited", // pylsp doesn't support workspace symbols
			snapshotName: "derived-class",
		},
		{
			name:         "MultipleFiles",
			symbolName:   "SameName",
			expectedText: "Definition lookup for 'SameName' is limited", // pylsp doesn't support workspace symbols
			snapshotName: "same-name",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Call the ReadDefinition tool
			result, err := tools.ReadDefinition(ctx, suite.Client, tc.symbolName)
			if err != nil {
				t.Fatalf("Failed to read definition: %v", err)
			}

			// Check that the result contains relevant information
			if !strings.Contains(result, tc.expectedText) && !tc.mayFail {
				t.Errorf("Definition does not contain expected text: %s", tc.expectedText)
			}

			// Skip further validation if we know this test might fail but
			// continue with snapshot testing for future reference
			if tc.mayFail && strings.Contains(result, "not found") {
				t.Logf("Symbol might not be directly findable by pyright: %s", tc.symbolName)
			}

			// Use snapshot testing to verify exact output
			common.SnapshotTest(t, "python", "definition", tc.snapshotName, result)
		})
	}
}
