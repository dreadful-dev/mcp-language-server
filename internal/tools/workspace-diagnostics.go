package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/dreadful-dev/mcp-language-server/internal/lsp"
	"github.com/dreadful-dev/mcp-language-server/internal/protocol"
)

// GetWorkspaceDiagnostics retrieves diagnostics for all files in the workspace
func GetWorkspaceDiagnostics(ctx context.Context, client *lsp.Client, showCodeActions bool) (string, error) {
	// Try workspace diagnostics first (LSP 3.17+ feature)
	params := protocol.WorkspaceDiagnosticParams{
		PreviousResultIds: []protocol.PreviousResultId{}, // Empty - get all diagnostics
	}

	result, err := client.DiagnosticWorkspace(ctx, params)
	if err != nil {
		// Check if this is a "method not implemented" error - fallback to cache-based approach
		if strings.Contains(err.Error(), "not yet implemented") || strings.Contains(err.Error(), "Method Not Found") {
			toolsLogger.Debug("Workspace diagnostics not supported by language server, using fallback")
			return getWorkspaceDiagnosticsFallback(ctx, client, showCodeActions)
		}
		return "", fmt.Errorf("failed to get workspace diagnostics: %v", err)
	}

	// Parse the results
	items := result.Items
	if len(items) == 0 {
		return "No diagnostics found in workspace", nil
	}

	// Count total diagnostics across all files
	totalDiagnostics := 0
	filesWithDiagnostics := 0
	
	// First pass - count diagnostics
	for _, item := range items {
		switch v := item.Value.(type) {
		case *protocol.WorkspaceFullDocumentDiagnosticReport:
			if len(v.Items) > 0 {
				totalDiagnostics += len(v.Items)
				filesWithDiagnostics++
			}
		case *protocol.WorkspaceUnchangedDocumentDiagnosticReport:
			// These represent unchanged files - we don't have current diagnostic counts
		}
	}

	// Build the output
	var output strings.Builder
	output.WriteString(fmt.Sprintf("Workspace Diagnostics Summary:\n"))
	output.WriteString(fmt.Sprintf("Files with diagnostics: %d\n", filesWithDiagnostics))
	output.WriteString(fmt.Sprintf("Total diagnostics: %d\n\n", totalDiagnostics))

	// Process each file with diagnostics
	for _, item := range items {
		switch v := item.Value.(type) {
		case *protocol.WorkspaceFullDocumentDiagnosticReport:
			if len(v.Items) > 0 {
				formatWorkspaceFileDiagnostics(&output, v, showCodeActions, client, ctx)
			}
		case *protocol.WorkspaceUnchangedDocumentDiagnosticReport:
			// Skip unchanged files for now - they don't contain current diagnostics
		}
	}

	return output.String(), nil
}

// getWorkspaceDiagnosticsFallback provides workspace diagnostics using cached diagnostics
// This is used when the language server doesn't support workspace/diagnostic
func getWorkspaceDiagnosticsFallback(ctx context.Context, client *lsp.Client, showCodeActions bool) (string, error) {
	// Get all cached diagnostics from the client
	allDiagnostics := client.GetAllDiagnostics()
	
	if len(allDiagnostics) == 0 {
		return "No diagnostics found in workspace", nil
	}

	// Count total diagnostics across all files
	totalDiagnostics := 0
	filesWithDiagnostics := len(allDiagnostics)
	
	for _, diagnostics := range allDiagnostics {
		totalDiagnostics += len(diagnostics)
	}

	// Build the output
	var output strings.Builder
	output.WriteString(fmt.Sprintf("Workspace Diagnostics Summary (from cache):\n"))
	output.WriteString(fmt.Sprintf("Files with diagnostics: %d\n", filesWithDiagnostics))
	output.WriteString(fmt.Sprintf("Total diagnostics: %d\n\n", totalDiagnostics))

	// Process each file with diagnostics
	for uri, diagnostics := range allDiagnostics {
		if len(diagnostics) > 0 {
			formatWorkspaceFileDiagnosticsFallback(&output, uri, diagnostics, showCodeActions, client, ctx)
		}
	}

	return output.String(), nil
}

// formatWorkspaceFileDiagnostics formats diagnostics for a single file in workspace context
func formatWorkspaceFileDiagnostics(output *strings.Builder, report *protocol.WorkspaceFullDocumentDiagnosticReport, showCodeActions bool, client *lsp.Client, ctx context.Context) {
	// Extract file path from URI
	filePath := strings.TrimPrefix(string(report.URI), "file://")
	
	output.WriteString(fmt.Sprintf("File: %s (%d diagnostics)\n", filePath, len(report.Items)))

	// Group diagnostics by severity for better organization
	var errors, warnings, info, hints []protocol.Diagnostic
	for _, diag := range report.Items {
		switch diag.Severity {
		case protocol.SeverityError:
			errors = append(errors, diag)
		case protocol.SeverityWarning:
			warnings = append(warnings, diag)
		case protocol.SeverityInformation:
			info = append(info, diag)
		case protocol.SeverityHint:
			hints = append(hints, diag)
		}
	}

	// Output diagnostics by severity
	if len(errors) > 0 {
		output.WriteString(fmt.Sprintf("  ERRORS (%d):\n", len(errors)))
		for _, diag := range errors {
			formatWorkspaceDiagnostic(output, diag, report.URI, showCodeActions, client, ctx)
		}
	}

	if len(warnings) > 0 {
		output.WriteString(fmt.Sprintf("  WARNINGS (%d):\n", len(warnings)))
		for _, diag := range warnings {
			formatWorkspaceDiagnostic(output, diag, report.URI, showCodeActions, client, ctx)
		}
	}

	if len(info) > 0 {
		output.WriteString(fmt.Sprintf("  INFO (%d):\n", len(info)))
		for _, diag := range info {
			formatWorkspaceDiagnostic(output, diag, report.URI, showCodeActions, client, ctx)
		}
	}

	if len(hints) > 0 {
		output.WriteString(fmt.Sprintf("  HINTS (%d):\n", len(hints)))
		for _, diag := range hints {
			formatWorkspaceDiagnostic(output, diag, report.URI, showCodeActions, client, ctx)
		}
	}

	output.WriteString("\n")
}

// formatWorkspaceDiagnostic formats a single diagnostic for workspace output
func formatWorkspaceDiagnostic(output *strings.Builder, diag protocol.Diagnostic, uri protocol.DocumentUri, showCodeActions bool, client *lsp.Client, ctx context.Context) {
	location := fmt.Sprintf("L%d:C%d",
		diag.Range.Start.Line+1,
		diag.Range.Start.Character+1)

	diagText := fmt.Sprintf("    %s: %s", location, diag.Message)

	// Add source and code if available
	if diag.Source != "" {
		diagText += fmt.Sprintf(" (Source: %s", diag.Source)
		if diag.Code != nil {
			diagText += fmt.Sprintf(", Code: %v", diag.Code)
		}
		diagText += ")"
	} else if diag.Code != nil {
		diagText += fmt.Sprintf(" (Code: %v)", diag.Code)
	}

	output.WriteString(diagText + "\n")

	// Get code actions for this diagnostic if requested
	if showCodeActions {
		actions := getCodeActionsForWorkspaceDiagnostic(ctx, client, uri, diag)
		if len(actions) > 0 {
			output.WriteString("      Available fixes:\n")
			for i, action := range actions {
				output.WriteString(fmt.Sprintf("        %d. %s\n", i+1, action))
			}
		}
	}
}

// getCodeActionsForWorkspaceDiagnostic retrieves available code actions for a workspace diagnostic
func getCodeActionsForWorkspaceDiagnostic(ctx context.Context, client *lsp.Client, uri protocol.DocumentUri, diag protocol.Diagnostic) []string {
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
		toolsLogger.Debug("Failed to get code actions for workspace diagnostic: %v", err)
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

// formatWorkspaceFileDiagnosticsFallback formats diagnostics for a single file using cached data
func formatWorkspaceFileDiagnosticsFallback(output *strings.Builder, uri protocol.DocumentUri, diagnostics []protocol.Diagnostic, showCodeActions bool, client *lsp.Client, ctx context.Context) {
	// Extract file path from URI
	filePath := strings.TrimPrefix(string(uri), "file://")
	
	output.WriteString(fmt.Sprintf("File: %s (%d diagnostics)\n", filePath, len(diagnostics)))

	// Group diagnostics by severity for better organization
	var errors, warnings, info, hints []protocol.Diagnostic
	for _, diag := range diagnostics {
		switch diag.Severity {
		case protocol.SeverityError:
			errors = append(errors, diag)
		case protocol.SeverityWarning:
			warnings = append(warnings, diag)
		case protocol.SeverityInformation:
			info = append(info, diag)
		case protocol.SeverityHint:
			hints = append(hints, diag)
		}
	}

	// Output diagnostics by severity
	if len(errors) > 0 {
		output.WriteString(fmt.Sprintf("  ERRORS (%d):\n", len(errors)))
		for _, diag := range errors {
			formatWorkspaceDiagnostic(output, diag, uri, showCodeActions, client, ctx)
		}
	}

	if len(warnings) > 0 {
		output.WriteString(fmt.Sprintf("  WARNINGS (%d):\n", len(warnings)))
		for _, diag := range warnings {
			formatWorkspaceDiagnostic(output, diag, uri, showCodeActions, client, ctx)
		}
	}

	if len(info) > 0 {
		output.WriteString(fmt.Sprintf("  INFO (%d):\n", len(info)))
		for _, diag := range info {
			formatWorkspaceDiagnostic(output, diag, uri, showCodeActions, client, ctx)
		}
	}

	if len(hints) > 0 {
		output.WriteString(fmt.Sprintf("  HINTS (%d):\n", len(hints)))
		for _, diag := range hints {
			formatWorkspaceDiagnostic(output, diag, uri, showCodeActions, client, ctx)
		}
	}

	output.WriteString("\n")
}