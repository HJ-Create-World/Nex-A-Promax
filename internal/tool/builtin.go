// Package tool 实现 M0 内置工具集：read_file / write_file / list_dir / run_command。
// M1 在这里接入审批拦截器（tool.before/tool.after）与沙箱。
package tool

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/hj/nex-a-promax/internal/provider"
)

// Builtin M0 内置工具集
type Builtin struct {
	WorkDir string // 工作目录（相对路径以此为根；安全边界 M1 收紧）
}

func NewBuiltin(workDir string) *Builtin { return &Builtin{WorkDir: workDir} }

// Definitions 实现 agent.ToolExecutor
func (b *Builtin) Definitions() []provider.ToolDef {
	return []provider.ToolDef{
		{
			Name: "read_file",
			Description: "Read a text file and return its content. Use relative paths under the workspace.",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"path": map[string]interface{}{"type": "string", "description": "File path (relative or absolute)"},
				},
				"required": []string{"path"},
			},
		},
		{
			Name: "write_file",
			Description: "Write text content to a file (overwrites). Creates parent directories.",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"path": map[string]interface{}{"type": "string"},
					"content": map[string]interface{}{"type": "string"},
				},
				"required": []string{"path", "content"},
			},
		},
		{
			Name: "list_dir",
			Description: "List files in a directory.",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"path": map[string]interface{}{"type": "string", "description": "Directory path, default ." },
				},
			},
		},
		{
			Name: "run_command",
			Description: "Run a shell command in the workspace directory and return stdout/stderr. On Windows uses cmd /c.",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"command": map[string]interface{}{"type": "string"},
					"timeout_ms": map[string]interface{}{"type": "integer", "description": "Timeout in ms, default 60000"},
				},
				"required": []string{"command"},
			},
		},
	}
}

// Execute 实现 agent.ToolExecutor
func (b *Builtin) Execute(ctx context.Context, name, input string) (string, error) {
	var args map[string]interface{}
	if input != "" {
		if err := json.Unmarshal([]byte(input), &args); err != nil {
			return "", fmt.Errorf("bad tool input: %w", err)
		}
	}
	str := func(k string) string {
		if v, ok := args[k].(string); ok {
			return v
		}
		return ""
	}
	switch name {
	case "read_file":
		return b.readFile(str("path"))
	case "write_file":
		return b.writeFile(str("path"), str("content"))
	case "list_dir":
		return b.listDir(str("path"))
	case "run_command":
		timeoutMs := 60000
		if v, ok := args["timeout_ms"].(float64); ok && v > 0 {
			timeoutMs = int(v)
		}
		return b.runCommand(ctx, str("command"), time.Duration(timeoutMs)*time.Millisecond)
	default:
		return "", fmt.Errorf("unknown tool: %s", name)
	}
}

func (b *Builtin) resolve(p string) string {
	if p == "" {
		return b.WorkDir
	}
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(b.WorkDir, p)
}

func (b *Builtin) readFile(p string) (string, error) {
	fp := b.resolve(p)
	d, err := os.ReadFile(fp)
	if err != nil {
		return "", err
	}
	if len(d) > 1<<20 {
		return string(d[:1<<20]) + "\n... (truncated at 1MB)", nil
	}
	return string(d), nil
}

func (b *Builtin) writeFile(p, content string) (string, error) {
	fp := b.resolve(p)
	if err := os.MkdirAll(filepath.Dir(fp), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(fp, []byte(content), 0o644); err != nil {
		return "", err
	}
	return fmt.Sprintf("written %s (%d bytes)", fp, len(content)), nil
}

func (b *Builtin) listDir(p string) (string, error) {
	fp := b.resolve(p)
	entries, err := os.ReadDir(fp)
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	for _, e := range entries {
		kind := "f"
		if e.IsDir() {
			kind = "d"
		}
		sb.WriteString(kind + " " + e.Name() + "\n")
	}
	return sb.String(), nil
}

func (b *Builtin) runCommand(ctx context.Context, command string, timeout time.Duration) (string, error) {
	if strings.TrimSpace(command) == "" {
		return "", fmt.Errorf("empty command")
	}
	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(cctx, "cmd", "/c", command)
	} else {
		cmd = exec.CommandContext(cctx, "sh", "-c", command)
	}
	cmd.Dir = b.WorkDir
	var out strings.Builder
	var errb strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &errb
	runErr := cmd.Run()
	result := out.String()
	if errb.Len() > 0 {
		result += "\n[stderr]\n" + errb.String()
	}
	if runErr != nil {
		return result, runErr
	}
	return result, nil
}