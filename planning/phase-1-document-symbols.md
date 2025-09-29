# Phase 1: Document Symbols Implementation

**Priority**: High  
**Status**: Not Started  
**Estimate**: 2-3 days  
**Dependencies**: None  

## Goal
Enable AI agents to navigate file structure efficiently without reading entire files, reducing context usage by >50% for targeted edits.

## Technical Details
- **LSP Method**: `textDocument/documentSymbol`
- **Tool Name**: `document_symbols`
- **Implementation File**: `internal/tools/document-symbols.go`

## MVP Scope
Focus on core functionality for the most common programming languages already supported.

### Must Have (MVP)
- [ ] Add tool definition in `tools.go`
  - Tool name: `document_symbols`
  - Required parameter: `filePath`
  - Optional parameter: `symbolKinds` filter
- [ ] Create `internal/tools/document-symbols.go`
  - Call `client.DocumentSymbol()` 
  - Parse hierarchical symbol tree
  - Format output with symbol names, kinds, and line ranges
  - Include nested symbols (methods within classes)
- [ ] Implement response formatting
  - Structured output: symbol name, kind, range, children
  - Human-readable format for AI consumption
  - Line number references for navigation

### Testing (MVP)
- [ ] Add basic integration tests for supported languages:
  - [ ] Go (existing workspace)
  - [ ] TypeScript (existing workspace) 
  - [ ] Python (existing workspace)
  - [ ] Rust (existing workspace)
- [ ] Test symbol hierarchy parsing
- [ ] Verify line range accuracy

### Nice to Have (Post-MVP)
- Advanced filtering options
- Performance optimizations
- Caching for frequently accessed files

## Success Criteria
- ✅ AI agents can navigate to specific functions without reading entire files
- ✅ Context usage reduced for targeted edits
- ✅ Document symbols work across all supported languages
- ✅ Integration tests pass for all target languages

## Files to Modify
- `tools.go` - Add tool definition
- `internal/tools/document-symbols.go` - New implementation file
- `integrationtests/` - Add test cases

## Notes
- Follow existing code patterns in `internal/tools/`
- Reuse existing utilities for file handling and error formatting
- Leverage existing LSP client methods in `internal/lsp/methods.go`