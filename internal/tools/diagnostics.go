package tools

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/dreadful-dev/mcp-language-server/internal/lsp"
	"github.com/dreadful-dev/mcp-language-server/internal/protocol"
)

// GetDiagnosticsForFile retrieves diagnostics for a specific file from the language server
func GetDiagnosticsForFile(ctx context.Context, client *lsp.Client, filePath string, contextLines int, showLineNumbers bool) (string, error) {
	return GetDiagnosticsForFileWithActions(ctx, client, filePath, contextLines, showLineNumbers, false)
}

// GetDiagnosticsForFileWithActions retrieves diagnostics and optionally code actions for a specific file
func GetDiagnosticsForFileWithActions(ctx context.Context, client *lsp.Client, filePath string, contextLines int, showLineNumbers bool, showCodeActions bool) (string, error) {
	// Override with environment variable if specified
	if envLines := os.Getenv("LSP_CONTEXT_LINES"); envLines != "" {
		if val, err := strconv.Atoi(envLines); err == nil && val >= 0 {
			contextLines = val
		}
	}

	err := client.OpenFile(ctx, filePath)
	if err != nil {
		return "", fmt.Errorf("could not open file: %v", err)
	}

	// Wait for diagnostics
	// TODO: wait for notification
	time.Sleep(time.Second * 3)

	// Convert the file path to URI format
	uri := protocol.DocumentUri("file://" + filePath)

	// Request fresh diagnostics if the server supports it
	if client.SupportsDiagnostic() {
		diagParams := protocol.DocumentDiagnosticParams{
			TextDocument: protocol.TextDocumentIdentifier{URI: uri},
		}
		_, err = client.Diagnostic(ctx, diagParams)
		if err != nil {
			toolsLogger.Error("Failed to get diagnostics: %v", err)
		}
	} else {
		toolsLogger.Debug("Server doesn't support textDocument/diagnostic, using cached diagnostics")
	}

	// Get diagnostics from the cache
	diagnostics := client.GetFileDiagnostics(uri)

	if len(diagnostics) == 0 {
		return "No diagnostics found for " + filePath, nil
	}

	// Format file header
	fileInfo := fmt.Sprintf("%s\nDiagnostics in File: %d\n",
		filePath,
		len(diagnostics),
	)

	// Create a summary of all the diagnostics
	var diagSummaries []string
	var diagLocations []protocol.Location

	for _, diag := range diagnostics {
		severity := getSeverityString(diag.Severity)
		location := fmt.Sprintf("L%d:C%d",
			diag.Range.Start.Line+1,
			diag.Range.Start.Character+1)

		summary := fmt.Sprintf("%s at %s: %s",
			severity,
			location,
			diag.Message)

		// Add source and code if available
		if diag.Source != "" {
			summary += fmt.Sprintf(" (Source: %s", diag.Source)
			if diag.Code != nil {
				summary += fmt.Sprintf(", Code: %v", diag.Code)
			}
			summary += ")"
		} else if diag.Code != nil {
			summary += fmt.Sprintf(" (Code: %v)", diag.Code)
		}

		// Get code actions for this diagnostic if requested
		if showCodeActions {
			actions := getCodeActionsForDiagnostic(ctx, client, uri, diag)
			if len(actions) > 0 {
				summary += "\n  Available fixes:"
				for i, action := range actions {
					summary += fmt.Sprintf("\n    %d. %s", i+1, action)
				}
			}
		}

		diagSummaries = append(diagSummaries, summary)

		// Create a location for this diagnostic to use with line ranges
		diagLocations = append(diagLocations, protocol.Location{
			URI:   uri,
			Range: diag.Range,
		})
	}

	// Format content with context
	fileContent, err := os.ReadFile(filePath)
	if err != nil {
		return fileInfo + "\nError reading file: " + err.Error(), nil
	}

	lines := strings.Split(string(fileContent), "\n")

	// Collect lines to display
	var linesToShow map[int]bool
	if contextLines > 0 {
		// Use GetLineRangesToDisplay for context
		linesToShow, err = GetLineRangesToDisplay(ctx, client, diagLocations, len(lines), contextLines)
		if err != nil {
			// If error, just show the diagnostic lines
			linesToShow = make(map[int]bool)
			for _, diag := range diagnostics {
				linesToShow[int(diag.Range.Start.Line)] = true
			}
		}
	} else {
		// Just show the diagnostic lines
		linesToShow = make(map[int]bool)
		for _, diag := range diagnostics {
			linesToShow[int(diag.Range.Start.Line)] = true
		}
	}

	// Convert to line ranges
	lineRanges := ConvertLinesToRanges(linesToShow, len(lines))

	// Format with diagnostics summary in header
	result := fileInfo
	if len(diagSummaries) > 0 {
		result += strings.Join(diagSummaries, "\n") + "\n"
	}

	// Format the content with ranges
	if showLineNumbers {
		result += "\n" + FormatLinesWithRanges(lines, lineRanges)
	}

	return result, nil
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

// getCodeActionsForDiagnostic retrieves available code actions for a specific diagnostic
func getCodeActionsForDiagnostic(ctx context.Context, client *lsp.Client, uri protocol.DocumentUri, diag protocol.Diagnostic) []string {
	// Check if server supports code actions
	if !client.SupportsCodeActions() {
		toolsLogger.Debug("Server doesn't support code actions, skipping")
		return nil
	}

	// Create code action context with this specific diagnostic
	triggerKind := protocol.CodeActionInvoked
	codeActionContext := protocol.CodeActionContext{
		Diagnostics: []protocol.Diagnostic{diag},
		Only:        nil,           // Don't filter by action kind
		TriggerKind: &triggerKind, // Invoked
	}

	// Call LSP server for code actions
	codeActionParams := protocol.CodeActionParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: uri},
		Range:        diag.Range,
		Context:      codeActionContext,
	}

	result, err := client.CodeAction(ctx, codeActionParams)
	if err != nil {
		toolsLogger.Debug("Failed to get code actions for diagnostic: %v", err)
		return nil
	}

	var actions []string
	for _, item := range result {
		switch v := item.Value.(type) {
		case *protocol.CodeAction:
			if v.Title != "" {
				// Format the action description
				actionDesc := v.Title
				if v.Kind != "" {
					actionDesc += fmt.Sprintf(" (%s)", v.Kind)
				}
				actions = append(actions, actionDesc)
			}
		case *protocol.Command:
			if v.Title != "" {
				actions = append(actions, v.Title+" (command)")
			}
		}
	}

	return actions
}
