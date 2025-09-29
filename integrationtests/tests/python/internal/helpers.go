// Package internal contains shared helpers for Python tests
package internal

import (
	"path/filepath"
	"testing"

	"github.com/dreadful-dev/mcp-language-server/integrationtests/tests/common"
)

// PythonServerConfig defines configuration for a Python language server
type PythonServerConfig struct {
	Name             string
	Command          string
	Args             []string
	InitializeTimeMs int
}

// ExpectedCapabilities defines what capabilities we expect from a server
type ExpectedCapabilities struct {
	WorkspaceSymbols bool
	CodeActions      bool
	Hover           bool
	References      bool
	Rename          bool
	DocumentSymbol  bool
	Diagnostic      bool
}

// ServerProfile combines server config with expected capabilities
type ServerProfile struct {
	Config       PythonServerConfig
	Capabilities ExpectedCapabilities
}

// Available Python language servers for testing
var PythonServers = map[string]ServerProfile{
	"pylsp": {
		Config: PythonServerConfig{
			Name:             "python-pylsp",
			Command:          "uvx",
			Args:             []string{"--from", "python-lsp-server", "pylsp"},
			InitializeTimeMs: 3000,
		},
		Capabilities: ExpectedCapabilities{
			WorkspaceSymbols: false, // pylsp doesn't support workspace/symbol
			CodeActions:      true,
			Hover:           true,
			References:      true,
			Rename:          true,
			DocumentSymbol:  true,
			Diagnostic:      false, // pylsp doesn't support textDocument/diagnostic
		},
	},
	"pyright": {
		Config: PythonServerConfig{
			Name:             "python-pyright",
			Command:          "pyright-langserver",
			Args:             []string{"--stdio"},
			InitializeTimeMs: 2000,
		},
		Capabilities: ExpectedCapabilities{
			WorkspaceSymbols: true, // pyright supports workspace/symbol
			CodeActions:      true,
			Hover:           true,
			References:      true,
			Rename:          true,
			DocumentSymbol:  true,
			Diagnostic:      true, // pyright supports textDocument/diagnostic
		},
	},
}

// GetTestSuite returns a test suite for Python language server tests using the default server (pylsp)
func GetTestSuite(t *testing.T) *common.TestSuite {
	return GetTestSuiteForServer(t, "pyright")
}

// GetTestSuiteForServer returns a test suite for a specific Python language server
func GetTestSuiteForServer(t *testing.T, serverName string) *common.TestSuite {
	profile, exists := PythonServers[serverName]
	if !exists {
		t.Fatalf("Unknown Python server: %s", serverName)
	}

	repoRoot, err := filepath.Abs("../../../..")
	if err != nil {
		t.Fatalf("Failed to get repo root: %v", err)
	}

	config := common.LSPTestConfig{
		Name:             profile.Config.Name,
		Command:          profile.Config.Command,
		Args:             profile.Config.Args,
		WorkspaceDir:     filepath.Join(repoRoot, "integrationtests/workspaces/python"),
		InitializeTimeMs: profile.Config.InitializeTimeMs,
	}

	// Create a test suite
	suite := common.NewTestSuite(t, config)

	// Set up the suite
	err = suite.Setup()
	if err != nil {
		t.Fatalf("Failed to set up test suite: %v", err)
	}

	// Register cleanup
	t.Cleanup(func() {
		suite.Cleanup()
	})

	return suite
}

// GetExpectedCapabilities returns the expected capabilities for a server
func GetExpectedCapabilities(serverName string) ExpectedCapabilities {
	profile, exists := PythonServers[serverName]
	if !exists {
		// Return conservative defaults
		return ExpectedCapabilities{
			WorkspaceSymbols: false,
			CodeActions:      true,
			Hover:           true,
			References:      true,
			Rename:          false,
			DocumentSymbol:  true,
			Diagnostic:      false,
		}
	}
	return profile.Capabilities
}
