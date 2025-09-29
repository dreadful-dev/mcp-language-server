# Phase 5: Folding Ranges Implementation

**Priority**: Low (Post-MVP)  
**Status**: Not Started  
**Estimate**: 1-2 days  
**Dependencies**: None  

## Goal
Understand code structure for better edit targeting, enabling AI agents to identify logical code blocks for replacement operations.

## Technical Details
- **LSP Method**: `textDocument/foldingRange`
- **Tool Name**: `folding_ranges`
- **Implementation File**: `internal/tools/folding-ranges.go`

## MVP Scope
Basic folding range detection for structural code understanding.

### Must Have (MVP)
- [ ] Add tool definition in `tools.go`
  - Tool name: `folding_ranges`
  - Required parameter: `filePath`
- [ ] Create `internal/tools/folding-ranges.go`
  - Call `client.FoldingRange()`
  - Parse folding ranges (imports, functions, classes, etc.)
  - Format output with range types and line numbers
  - Include range kinds (comment, imports, region)
- [ ] Output formatting
  - Clear indication of foldable regions
  - Range types (comment, imports, region, function, etc.)
  - Start and end line numbers
  - Hierarchical structure when available

### Testing (MVP)
- [ ] Add integration tests for supported languages:
  - [ ] Go - test function/struct/import folding
  - [ ] TypeScript - test class/function/import folding
  - [ ] Python - test class/function/import folding  
  - [ ] Rust - test module/function/struct folding
- [ ] Test folding range detection accuracy
- [ ] Verify range types are correctly identified
- [ ] Test nested folding ranges

### Nice to Have (Post-MVP)
- Custom folding region support
- Integration with document symbols for enhanced structure understanding
- Performance optimizations for large files

## Success Criteria
- ✅ AI agents can identify logical code blocks for targeted edits
- ✅ Folding ranges accurately represent code structure
- ✅ Range types are correctly identified across languages
- ✅ Hierarchical structure is preserved where available
- ✅ Performance is acceptable for typical file sizes

## Files to Modify
- `tools.go` - Add tool definition
- `internal/tools/folding-ranges.go` - New implementation file
- `integrationtests/` - Add test cases

## Technical Notes
- Straightforward LSP feature implementation
- Good for understanding code structure without parsing
- Complements document symbols for comprehensive code analysis
- Well-supported feature across most language servers

## Use Cases for AI Agents
- Identify function boundaries for targeted replacement
- Understand import organization for dependency management
- Locate comment blocks for documentation updates
- Find class/module boundaries for structural changes

## Risks & Mitigations
- **Low Risk**: Well-established LSP feature with good server support
- **Risk**: Inconsistent folding range support across servers
- **Mitigation**: Test across all language servers, document limitations
- **Risk**: Performance with very large files  
- **Mitigation**: Implement reasonable timeouts, test with large files