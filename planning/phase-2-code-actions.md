# Phase 2: Code Actions Implementation

**Priority**: High  
**Status**: Not Started  
**Estimate**: 3-4 days  
**Dependencies**: Phase 1 (Document Symbols) recommended but not required  

## Goal
Provide automatic fixes for diagnostics and refactoring suggestions, enabling AI agents to fix generated code automatically instead of guessing.

## Technical Details
- **LSP Methods**: `textDocument/codeAction`
- **Tool Names**: `code_actions`, `execute_code_action`
- **Implementation File**: `internal/tools/code-actions.go`

## MVP Scope
Focus on diagnostic fixes and basic refactoring actions for core supported languages.

### Must Have (MVP)
- [ ] Add tool definitions in `tools.go`
  - Tool name: `code_actions`
  - Required parameters: `filePath`, `startLine`, `endLine` 
  - Optional parameters: `diagnosticCodes` filter, `actionKinds` filter
  - Tool name: `execute_code_action`
  - Required parameters: `filePath`, `actionIndex` or `actionId`
- [ ] Create `internal/tools/code-actions.go`
  - Call `client.CodeAction()` with range and context
  - Include relevant diagnostics in context
  - Parse and format available actions
  - Provide action titles and kinds (quickfix, refactor, etc.)
- [ ] Implement action execution
  - Apply workspace edits returned by action
  - Reuse existing workspace edit application logic from `edit_file.go`
- [ ] Integration with diagnostics
  - Enhance existing diagnostics tool to include action hints
  - Show available quick fixes alongside error messages

### Testing (MVP)
- [ ] Add integration tests for supported languages:
  - [ ] Go - test quickfixes for common issues
  - [ ] TypeScript - test import fixes, type errors
  - [ ] Python - test import organization, type hints
  - [ ] Rust - test common compiler suggestions
- [ ] Test workspace edit application
- [ ] Test refactoring actions (extract method, rename, etc.)

### Nice to Have (Post-MVP)
- Advanced filtering by action kinds
- Bulk action execution
- Preview mode for actions before execution

## Success Criteria
- ✅ AI agents can automatically fix common diagnostics
- ✅ Quick fixes applied successfully without manual intervention
- ✅ Refactoring suggestions available and actionable
- ✅ Integration with existing diagnostics workflow
- ✅ Workspace edits applied correctly

## Files to Modify
- `tools.go` - Add tool definitions
- `internal/tools/code-actions.go` - New implementation file
- `internal/tools/diagnostics.go` - Enhance with action hints
- `integrationtests/` - Add test cases

## Technical Notes
- More complex than Phase 1 due to workspace edit handling
- Reuse existing workspace edit logic from `internal/tools/edit_file.go`
- Handle cases where LSP server doesn't support code actions
- Ensure proper error handling for action execution failures

## Risks & Mitigations
- **Medium Risk**: Complex workspace edit handling
- **Mitigation**: Thorough testing across language servers, reuse proven edit logic
- **Risk**: Inconsistency across different LSP servers  
- **Mitigation**: Graceful fallbacks, comprehensive test coverage