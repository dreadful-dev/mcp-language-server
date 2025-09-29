# MCP Language Server Enhancement Plan

## Overview

This document outlines the implementation plan for adding high-value LSP features to the MCP Language Server, specifically optimized for AI agent workflows that perform batch code operations rather than real-time incremental editing.

## Feature Priority for AI Agents

Based on AI agent coding patterns (batch edits, large section replacements), the following features provide the highest value:

1. **Document Symbols** - Enable surgical edits, reduce context usage
2. **Code Actions** - Fix generated code automatically  
3. **Formatting** - Clean up generated code style
4. **Workspace Symbols** - Better cross-file navigation (enhance existing)
5. **Folding Ranges** - Understand code structure for targeted edits

## Implementation Phases

### Phase 1: Document Symbols (High Priority)
**Goal**: Enable AI agents to navigate file structure efficiently without reading entire files

**LSP Method**: `textDocument/documentSymbol`
**Benefit**: Reduce context usage, enable targeted edits

#### Implementation Steps:
1. **Add tool definition** in `tools.go`
   - Tool name: `document_symbols` 
   - Parameters: `filePath` (required)
   - Optional: `symbolKinds` filter (functions, classes, etc.)

2. **Create implementation** in `internal/tools/document-symbols.go`
   - Call `client.DocumentSymbol()` 
   - Parse hierarchical symbol tree
   - Format output with symbol names, kinds, and line ranges
   - Include nested symbols (methods within classes)

3. **Add response formatting**
   - Structured output: symbol name, kind, range, children
   - Human-readable format for AI consumption
   - Line number references for navigation

4. **Testing**
   - Add integration tests for Go, Rust, Python, TypeScript
   - Test symbol hierarchy parsing
   - Verify line range accuracy

### Phase 2: Code Actions (High Priority)
**Goal**: Provide automatic fixes for diagnostics and refactoring suggestions

**LSP Method**: `textDocument/codeAction`
**Benefit**: Fix generated code automatically instead of guessing

#### Implementation Steps:
1. **Add tool definition** in `tools.go`
   - Tool name: `code_actions`
   - Parameters: `filePath`, `startLine`, `endLine` (for range)
   - Optional: `diagnosticCodes` filter, `actionKinds` filter

2. **Create implementation** in `internal/tools/code-actions.go`
   - Call `client.CodeAction()` with range and context
   - Include relevant diagnostics in context
   - Parse and format available actions
   - Provide action titles and kinds (quickfix, refactor, etc.)

3. **Add action execution** 
   - Tool name: `execute_code_action`
   - Parameters: `filePath`, `actionIndex` or `actionId`
   - Apply workspace edits returned by action
   - Reuse existing workspace edit application logic

4. **Integration with diagnostics**
   - Enhance existing diagnostics tool to include action hints
   - Show available quick fixes alongside error messages

5. **Testing**
   - Test with various diagnostic scenarios
   - Verify workspace edit application
   - Test refactoring actions (extract method, etc.)

### Phase 3: Formatting (Medium Priority)
**Goal**: Clean up generated code according to language conventions

**LSP Methods**: `textDocument/formatting`, `textDocument/rangeFormatting`
**Benefit**: Ensure generated code follows project style guidelines

#### Implementation Steps:
1. **Add tool definitions** in `tools.go`
   - Tool name: `format_document`
   - Parameters: `filePath`
   - Tool name: `format_range` 
   - Parameters: `filePath`, `startLine`, `endLine`

2. **Create implementation** in `internal/tools/formatting.go`
   - Call appropriate formatting method
   - Handle formatting options from language server
   - Apply text edits to format code
   - Return formatted result or confirmation

3. **Testing**
   - Test document formatting across languages
   - Test range formatting for partial edits
   - Verify formatting options handling

### Phase 4: Enhanced Workspace Symbols (Low Priority)
**Goal**: Improve existing workspace symbol search with better filtering and exposure

**LSP Method**: `workspace/symbol` (enhance existing)
**Benefit**: Better cross-file navigation and symbol discovery

#### Implementation Steps:
1. **Expose existing functionality** in `tools.go`
   - Tool name: `workspace_symbols`
   - Parameters: `query`, optional `symbolKinds` filter
   - Currently used internally, make available to AI agents

2. **Enhance search capabilities**
   - Add fuzzy matching options
   - Filter by symbol kinds
   - Limit results for performance

3. **Improve output formatting**
   - Include container information
   - Show file paths and line numbers
   - Group by file or symbol type

### Phase 5: Folding Ranges (Low Priority)
**Goal**: Understand code structure for better edit targeting

**LSP Method**: `textDocument/foldingRange`
**Benefit**: Identify logical code blocks for replacement

#### Implementation Steps:
1. **Add tool definition** in `tools.go`
   - Tool name: `folding_ranges`
   - Parameters: `filePath`

2. **Create implementation** in `internal/tools/folding-ranges.go`
   - Call `client.FoldingRange()`
   - Parse folding ranges (imports, functions, classes, etc.)
   - Format with range types and line numbers

3. **Testing**
   - Test folding range detection
   - Verify range types across languages

## Technical Implementation Notes

### Code Organization
- Follow existing pattern: tool definition in `tools.go`, implementation in `internal/tools/`
- Reuse existing utilities for file handling, error formatting, line numbering
- Leverage existing LSP client methods in `internal/lsp/methods.go`

### Error Handling
- Consistent error messages across new tools
- Graceful degradation when LSP server doesn't support feature
- Proper context cancellation for long-running operations

### Testing Strategy
- Add integration tests following existing pattern in `integrationtests/`
- Create test snapshots for each new tool
- Test across all supported language servers (gopls, rust-analyzer, pyright, etc.)

### Performance Considerations
- Cache document symbols for frequently accessed files
- Implement reasonable timeouts for LSP operations
- Consider rate limiting for workspace-wide operations

## Validation Criteria

### Phase 1 Success Metrics
- AI agents can navigate to specific functions without reading entire files
- Context usage reduced by >50% for targeted edits
- Document symbols work across all supported languages

### Phase 2 Success Metrics  
- AI agents can automatically fix common diagnostics
- Quick fixes applied successfully without manual intervention
- Refactoring suggestions available and actionable

### Phase 3 Success Metrics
- Generated code consistently formatted per language conventions
- Formatting works for both full files and ranges
- No formatting conflicts with existing code style

## Future Considerations

### Performance Optimizations
- Implement caching layer for expensive operations
- Add background symbol indexing for large codebases
- Consider LSP server-specific optimizations

### Additional Features
- Semantic tokens for syntax highlighting context
- Call hierarchy for understanding code relationships  
- Type hierarchy for object-oriented codebases

### Integration Improvements
- Better error messages with actionable suggestions
- Unified output format across all tools
- Enhanced logging and debugging capabilities

## Risk Assessment

### Low Risk
- Document symbols, formatting - well-established LSP features
- Existing infrastructure handles similar operations

### Medium Risk  
- Code actions - more complex due to workspace edit handling
- Testing across multiple language servers for consistency

### Mitigation Strategies
- Implement features incrementally with thorough testing
- Graceful fallbacks when LSP servers don't support features
- Comprehensive integration test coverage