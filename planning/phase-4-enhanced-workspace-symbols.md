# Phase 4: Enhanced Workspace Symbols

**Priority**: Low (Post-MVP)  
**Status**: Not Started  
**Estimate**: 1-2 days  
**Dependencies**: None (enhancement of existing functionality)  

## Goal
Improve existing workspace symbol search with better filtering and exposure, providing better cross-file navigation and symbol discovery for AI agents.

## Technical Details
- **LSP Method**: `workspace/symbol` (enhance existing implementation)
- **Tool Name**: `workspace_symbols` (expose existing internal functionality)
- **Implementation File**: Enhance existing workspace symbol logic

## MVP Scope
Expose existing workspace symbol functionality that's currently used internally.

### Must Have (MVP)
- [ ] Expose existing functionality in `tools.go`
  - Tool name: `workspace_symbols`
  - Required parameter: `query`
  - Optional parameter: `symbolKinds` filter
  - Currently used internally, make available to AI agents
- [ ] Enhance search capabilities (minimal scope)
  - Add basic symbol kind filtering
  - Limit results for performance (configurable limit)
  - Improve error handling and messaging
- [ ] Improve output formatting
  - Include container information (class/namespace context)
  - Show file paths and line numbers clearly
  - Group results logically (by file or symbol type)

### Testing (MVP)
- [ ] Add integration tests for workspace symbol search:
  - [ ] Cross-file symbol discovery
  - [ ] Symbol kind filtering
  - [ ] Large workspace performance
  - [ ] Query matching behavior
- [ ] Test output formatting and readability
- [ ] Verify performance with reasonable result limits

### Nice to Have (Post-MVP)
- Advanced fuzzy matching options
- Symbol popularity/relevance scoring
- Caching for large workspaces
- Symbol relationship information

## Success Criteria
- ✅ AI agents can discover symbols across the entire workspace
- ✅ Filtering works correctly for different symbol types
- ✅ Performance is acceptable for typical project sizes
- ✅ Output format is clear and actionable for AI agents
- ✅ Integration with existing workflow

## Files to Modify
- `tools.go` - Add tool definition
- Existing workspace symbol implementation - Minor enhancements
- `integrationtests/` - Add test cases

## Technical Notes
- Low complexity - mostly exposing existing functionality
- Focus on making the tool accessible rather than major new features
- Leverage existing workspace symbol infrastructure
- Minimal risk since it builds on proven functionality

## Risks & Mitigations
- **Low Risk**: Building on existing, tested functionality  
- **Risk**: Performance issues with large workspaces
- **Mitigation**: Implement result limits, add timeout handling
- **Risk**: Inconsistent behavior across language servers
- **Mitigation**: Test across all supported languages, document limitations