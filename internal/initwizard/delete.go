package initwizard

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/zerochirou/codegen/internal/chroma"
)

// DeleteOptions configures `codegen delete`.
type DeleteOptions struct {
	Global      bool
	ProjectPath string
	Purge       bool
	HomeDir     string
}

// DeleteResult summarizes what was removed by Delete.
type DeleteResult struct {
	Scope        string
	RemovedPaths []string
	UpdatedPaths []string
}

// Delete removes codegen configuration and MCP registrations for a project or globally.
func Delete(opts DeleteOptions) (DeleteResult, error) {
	if opts.Global && strings.TrimSpace(opts.ProjectPath) != "" {
		return DeleteResult{}, errors.New("--global and --path cannot be used together")
	}

	homeDir := strings.TrimSpace(opts.HomeDir)
	if homeDir == "" {
		var err error
		homeDir, err = os.UserHomeDir()
		if err != nil {
			return DeleteResult{}, err
		}
	}

	if opts.Global {
		return deleteGlobal(homeDir, opts.Purge)
	}

	projectDir := strings.TrimSpace(opts.ProjectPath)
	if projectDir == "" {
		var err error
		projectDir, err = os.Getwd()
		if err != nil {
			return DeleteResult{}, err
		}
	}
	absProject, err := filepath.Abs(projectDir)
	if err != nil {
		return DeleteResult{}, err
	}
	return deleteProject(absProject, opts.Purge)
}

func deleteProject(projectDir string, purge bool) (DeleteResult, error) {
	res := DeleteResult{Scope: "project"}

	if purge {
		if persistDir, ok := chroma.FindProjectPersistDir(projectDir); ok {
			if removePath(persistDir) {
				res.RemovedPaths = append(res.RemovedPaths, persistDir)
			}
		}
	}

	for _, rel := range []string{
		".codegen",
		filepath.Join(".agents", "plugins", "codegen-memory"),
		filepath.Join(".agents", "rules", "antislop.md"),
	} {
		p := filepath.Join(projectDir, rel)
		if removePath(p) {
			res.RemovedPaths = append(res.RemovedPaths, p)
		}
	}

	geminiMCP := filepath.Join(projectDir, ".gemini", "mcp_config.json")
	if status := removeMCPServerEntry(geminiMCP, "codegen-memory"); status == "removed" {
		res.RemovedPaths = append(res.RemovedPaths, geminiMCP)
		_ = os.Remove(filepath.Join(projectDir, ".gemini"))
	} else if status == "updated" {
		res.UpdatedPaths = append(res.UpdatedPaths, geminiMCP)
	}

	return res, nil
}

func deleteGlobal(homeDir string, purge bool) (DeleteResult, error) {
	res := DeleteResult{Scope: "global"}

	if purge {
		globalData := chroma.ResolveGlobalPersistDir()
		if removePath(globalData) {
			res.RemovedPaths = append(res.RemovedPaths, globalData)
		}
	}

	for _, p := range []string{
		chroma.GlobalConfigPath(),
		filepath.Join(homeDir, ".gemini", "config", "plugins", "codegen-rules"),
	} {
		if removePath(p) {
			res.RemovedPaths = append(res.RemovedPaths, p)
		}
	}

	mcpFiles := []string{
		filepath.Join(homeDir, ".gemini", "config", "mcp_config.json"),
		filepath.Join(homeDir, ".gemini", "antigravity", "mcp_config.json"),
		filepath.Join(homeDir, ".gemini", "settings.json"),
	}
	if t3Dirs, err := filepath.Glob(filepath.Join(homeDir, ".t3", "userdata", "providers", "antigravity", "*", "config")); err == nil {
		for _, d := range t3Dirs {
			mcpFiles = append(mcpFiles, filepath.Join(d, "mcp_config.json"))
		}
	}

	for _, p := range mcpFiles {
		switch removeMCPServerEntry(p, "codegen-memory") {
		case "removed":
			res.RemovedPaths = append(res.RemovedPaths, p)
		case "updated":
			res.UpdatedPaths = append(res.UpdatedPaths, p)
		}
	}

	return res, nil
}

func removePath(p string) bool {
	if _, err := os.Stat(p); err != nil {
		return false
	}
	return os.RemoveAll(p) == nil
}

func removeMCPServerEntry(path, serverName string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	var root map[string]any
	if err := json.Unmarshal(data, &root); err != nil {
		return ""
	}
	servers, ok := root["mcpServers"].(map[string]any)
	if !ok {
		return ""
	}
	if _, exists := servers[serverName]; !exists {
		return ""
	}
	delete(servers, serverName)

	if len(servers) == 0 && len(root) == 1 {
		if os.Remove(path) == nil {
			return "removed"
		}
		return ""
	}

	out, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return ""
	}
	if os.WriteFile(path, append(out, '\n'), 0o644) != nil {
		return ""
	}
	return "updated"
}
