package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/dreadful-dev/mcp-language-server/internal/lsp"
	"github.com/dreadful-dev/mcp-language-server/internal/protocol"
)

// GetWorkspaceSymbols searches for symbols across the entire workspace
func GetWorkspaceSymbols(ctx context.Context, client *lsp.Client, query string) (string, error) {
	// Call the LSP server for workspace symbols
	params := protocol.WorkspaceSymbolParams{
		Query: query,
	}

	result, err := client.Symbol(ctx, params)
	if err != nil {
		return "", fmt.Errorf("failed to get workspace symbols: %v", err)
	}

	// Parse the results
	symbols, err := result.Results()
	if err != nil {
		return "", fmt.Errorf("failed to parse workspace symbol results: %v", err)
	}

	if len(symbols) == 0 {
		if query == "" {
			return "No symbols found in workspace", nil
		}
		return fmt.Sprintf("No symbols found matching query: '%s'", query), nil
	}

	// Build the output
	var output strings.Builder
	if query == "" {
		output.WriteString(fmt.Sprintf("All workspace symbols (%d results):\n\n", len(symbols)))
	} else {
		output.WriteString(fmt.Sprintf("Workspace symbols matching '%s' (%d results):\n\n", query, len(symbols)))
	}

	// Process each symbol
	for _, symbol := range symbols {
		switch v := symbol.(type) {
		case *protocol.WorkspaceSymbol:
			formatWorkspaceSymbol(&output, v)
		case *protocol.SymbolInformation:
			formatWorkspaceSymbolInformation(&output, v)
		}
	}

	return output.String(), nil
}

// formatWorkspaceSymbol formats a WorkspaceSymbol
func formatWorkspaceSymbol(output *strings.Builder, symbol *protocol.WorkspaceSymbol) {
	kindName := protocol.TableKindMap[symbol.Kind]
	
	output.WriteString(fmt.Sprintf("%s %s", kindName, symbol.Name))

	// Add container information if available
	if symbol.ContainerName != "" {
		output.WriteString(fmt.Sprintf(" (in %s)", symbol.ContainerName))
	}

	// Add location information
	if symbol.Location.Value != nil {
		switch loc := symbol.Location.Value.(type) {
		case *protocol.Location:
			// Full location with range
			output.WriteString(fmt.Sprintf(" at %s L%d:C%d", 
				loc.URI, 
				loc.Range.Start.Line+1, 
				loc.Range.Start.Character+1))
		case string:
			// URI only
			output.WriteString(fmt.Sprintf(" at %s", loc))
		}
	}

	// Add tags if present
	if len(symbol.Tags) > 0 {
		var tagNames []string
		for _, tag := range symbol.Tags {
			switch tag {
			case protocol.DeprecatedSymbol:
				tagNames = append(tagNames, "DEPRECATED")
			default:
				tagNames = append(tagNames, fmt.Sprintf("TAG:%d", tag))
			}
		}
		if len(tagNames) > 0 {
			output.WriteString(fmt.Sprintf(" [%s]", strings.Join(tagNames, ", ")))
		}
	}

	output.WriteString("\n")
}

// formatWorkspaceSymbolInformation formats a SymbolInformation for workspace symbols (fallback)
func formatWorkspaceSymbolInformation(output *strings.Builder, symbol *protocol.SymbolInformation) {
	kindName := protocol.TableKindMap[symbol.Kind]
	
	output.WriteString(fmt.Sprintf("%s %s", kindName, symbol.Name))

	// Add container information if available
	if symbol.ContainerName != "" {
		output.WriteString(fmt.Sprintf(" (in %s)", symbol.ContainerName))
	}

	// Add location information
	output.WriteString(fmt.Sprintf(" at %s L%d:C%d", 
		symbol.Location.URI, 
		symbol.Location.Range.Start.Line+1, 
		symbol.Location.Range.Start.Character+1))

	// Add deprecation indicator
	if symbol.Deprecated {
		output.WriteString(" [DEPRECATED]")
	}

	output.WriteString("\n")
}