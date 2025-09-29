package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/dreadful-dev/mcp-language-server/internal/lsp"
	"github.com/dreadful-dev/mcp-language-server/internal/protocol"
)

// GetDocumentSymbols retrieves all symbols from a document with their hierarchical structure
func GetDocumentSymbols(ctx context.Context, client *lsp.Client, filePath string, symbolKinds []string) (string, error) {
	// Convert file path to URI
	uri := protocol.DocumentUri("file://" + filePath)

	// Open the document
	err := client.OpenFile(ctx, filePath)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %v", err)
	}

	// Create a set for faster symbol kind filtering
	var kindFilter map[string]bool
	if len(symbolKinds) > 0 {
		kindFilter = make(map[string]bool)
		for _, kind := range symbolKinds {
			kindFilter[kind] = true
		}
	}

	// Call the LSP server for document symbols
	result, err := client.DocumentSymbol(ctx, protocol.DocumentSymbolParams{
		TextDocument: protocol.TextDocumentIdentifier{
			URI: uri,
		},
	})
	if err != nil {
		return "", fmt.Errorf("failed to get document symbols: %v", err)
	}

	// Parse the results
	symbols, err := result.Results()
	if err != nil {
		return "", fmt.Errorf("failed to parse symbol results: %v", err)
	}

	if len(symbols) == 0 {
		return fmt.Sprintf("No symbols found in %s", filePath), nil
	}

	// Build the output
	var output strings.Builder
	output.WriteString(fmt.Sprintf("Document symbols for: %s\n\n", filePath))

	// Process symbols hierarchically
	for _, symbol := range symbols {
		switch v := symbol.(type) {
		case *protocol.DocumentSymbol:
			// Hierarchical document symbols (preferred)
			formatDocumentSymbol(&output, v, 0, kindFilter)
		case *protocol.SymbolInformation:
			// Flat symbol information (fallback)
			if shouldIncludeSymbol(protocol.TableKindMap[v.Kind], kindFilter) {
				formatSymbolInformation(&output, v)
			}
		}
	}

	result_str := output.String()
	if result_str == fmt.Sprintf("Document symbols for: %s\n\n", filePath) {
		return fmt.Sprintf("No symbols found matching the specified kinds in %s", filePath), nil
	}

	return result_str, nil
}

// formatDocumentSymbol formats a hierarchical DocumentSymbol
func formatDocumentSymbol(output *strings.Builder, symbol *protocol.DocumentSymbol, indent int, kindFilter map[string]bool) {
	kindName := protocol.TableKindMap[symbol.Kind]
	
	// Check if we should include this symbol
	if !shouldIncludeSymbol(kindName, kindFilter) {
		// Still check children even if parent is filtered
		for _, child := range symbol.Children {
			formatDocumentSymbol(output, &child, indent, kindFilter)
		}
		return
	}

	// Create indentation
	indentStr := strings.Repeat("  ", indent)

	// Format the symbol
	output.WriteString(fmt.Sprintf("%s%s %s", indentStr, kindName, symbol.Name))
	
	// Add detail if available
	if symbol.Detail != "" {
		output.WriteString(fmt.Sprintf(" (%s)", symbol.Detail))
	}

	// Add range information
	output.WriteString(fmt.Sprintf(" [L%d:C%d-L%d:C%d]",
		symbol.Range.Start.Line+1,
		symbol.Range.Start.Character+1,
		symbol.Range.End.Line+1,
		symbol.Range.End.Character+1,
	))

	// Add selection range if different from range
	if symbol.SelectionRange != symbol.Range {
		output.WriteString(fmt.Sprintf(" (sel: L%d:C%d-L%d:C%d)",
			symbol.SelectionRange.Start.Line+1,
			symbol.SelectionRange.Start.Character+1,
			symbol.SelectionRange.End.Line+1,
			symbol.SelectionRange.End.Character+1,
		))
	}

	// Add deprecation indicator
	if symbol.Deprecated {
		output.WriteString(" [DEPRECATED]")
	}

	output.WriteString("\n")

	// Process children with increased indentation
	for _, child := range symbol.Children {
		formatDocumentSymbol(output, &child, indent+1, kindFilter)
	}
}

// formatSymbolInformation formats a flat SymbolInformation (fallback)
func formatSymbolInformation(output *strings.Builder, symbol *protocol.SymbolInformation) {
	kindName := protocol.TableKindMap[symbol.Kind]
	
	output.WriteString(fmt.Sprintf("%s %s", kindName, symbol.Name))

	// Add container information if available
	if symbol.ContainerName != "" {
		output.WriteString(fmt.Sprintf(" (in %s)", symbol.ContainerName))
	}

	// Add location information
	output.WriteString(fmt.Sprintf(" [L%d:C%d-L%d:C%d]",
		symbol.Location.Range.Start.Line+1,
		symbol.Location.Range.Start.Character+1,
		symbol.Location.Range.End.Line+1,
		symbol.Location.Range.End.Character+1,
	))

	// Add deprecation indicator
	if symbol.Deprecated {
		output.WriteString(" [DEPRECATED]")
	}

	output.WriteString("\n")
}

// shouldIncludeSymbol checks if a symbol should be included based on kind filtering
func shouldIncludeSymbol(kindName string, kindFilter map[string]bool) bool {
	// If no filter is specified, include all symbols
	if kindFilter == nil || len(kindFilter) == 0 {
		return true
	}
	
	// Check if the symbol kind is in the filter
	return kindFilter[kindName]
}