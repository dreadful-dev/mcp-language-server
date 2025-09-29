# Phase 3: Formatting Implementation

**Priority**: Medium  
**Status**: Not Started  
**Estimate**: 2 days  
**Dependencies**: None (can be implemented independently)  

## Goal
Clean up generated code according to language conventions, ensuring AI-generated code follows project style guidelines.

## Technical Details
- **LSP Methods**: `textDocument/formatting`, `textDocument/rangeFormatting`
- **Tool Names**: `format_document`, `format_range`
- **Implementation File**: `internal/tools/formatting.go`

## MVP Scope
Basic document and range formatting for all supported languages.

### Must Have (MVP)
- [ ] Add tool definitions in `tools.go`
  - Tool name: `format_document`
  - Required parameter: `filePath`
  - Tool name: `format_range` 
  - Required parameters: `filePath`, `startLine`, `endLine`
- [ ] Create `internal/tools/formatting.go`
  - Call appropriate LSP formatting method
  - Handle formatting options from language server
  - Apply text edits to format code
  - Return formatted result or confirmation message
- [ ] Error handling
  - Graceful degradation when server doesn't support formatting
  - Clear error messages for formatting failures
  - Handle edge cases (empty files, invalid ranges)

### Testing (MVP)
- [ ] Add integration tests for supported languages:
  - [ ] Go - test gofmt integration
  - [ ] TypeScript - test prettier/tslint integration  
  - [ ] Python - test autopep8/black integration
  - [ ] Rust - test rustfmt integration
- [ ] Test document formatting
- [ ] Test range formatting for partial edits
- [ ] Verify formatting doesn't break code functionality

### Nice to Have (Post-MVP)
- Custom formatting options configuration
- Format-on-save simulation
- Formatting preview mode

## Success Criteria
- ✅ Generated code consistently formatted per language conventions
- ✅ Document formatting works for full files
- ✅ Range formatting works for partial edits  
- ✅ No formatting conflicts with existing code style
- ✅ Formatting preserves code functionality

## Files to Modify
- `tools.go` - Add tool definitions
- `internal/tools/formatting.go` - New implementation file
- `integrationtests/` - Add test cases

## Technical Notes
- Relatively straightforward implementation compared to other phases
- Well-established LSP feature with good server support
- Reuse existing file handling and text edit patterns
- Handle language-specific formatting configurations

## Risks & Mitigations
- **Low Risk**: Well-established LSP feature
- **Risk**: Language server configuration differences
- **Mitigation**: Test with default configurations, document requirements
- **Risk**: Formatting breaking code in edge cases
- **Mitigation**: Comprehensive testing, validation of formatted output