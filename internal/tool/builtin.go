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
	"strconv"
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
		if timeoutMs > 600000 {
			timeoutMs = 600000 // 上限 10 分钟
		}
		return b.runCommand(ctx, str("command"), time.Duration(timeoutMs)*time.Millisecond)
	default:
		return "", fmt.Errorf("unknown tool: %s", name)
	}
}

// resolve 把工具路径收敛进工作目录，拒绝 .. 逃逸与绝对路径出界
func (b *Builtin) resolve(p string) (string, error) {
	if p == "" {
		return b.WorkDir, nil
	}
	var fp string
	if filepath.IsAbs(p) {
		// 绝对路径：仅允许位于工作目录之内
		fp = filepath.Clean(p)
	} else {
		fp = filepath.Clean(filepath.Join(b.WorkDir, p))
	}
	rel, err := filepath.Rel(b.WorkDir, fp)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path escapes workspace: %s", p)
	}
	return fp, nil
}

func (b *Builtin) readFile(p string) (string, error) {
	fp, err := b.resolve(p)
	if err != nil {
		return "", err
	}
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
	fp, err := b.resolve(p)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(fp), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(fp, []byte(content), 0o644); err != nil {
		return "", err
	}
	return fmt.Sprintf("written %s (%d bytes)", fp, len(content)), nil
}

func (b *Builtin) listDir(p string) (string, error) {
	fp, err := b.resolve(p)
	if err != nil {
		return "", err
	}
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

// maxToolOutput 工具输出上限（64KB），超出截断并标注
const maxToolOutput = 1 << 16

func truncateOutput(s string) string {
	if len(s) <= maxToolOutput {
		return s
	}
	return s[:maxToolOutput] + "\n... (output truncated at 64KB)"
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
	// 环境净化：白名单透传，防止 API key/代理变量泄漏进子进程
	cmd.Env = sanitizedEnv()
	// 超时杀进程树：Windows 上默认 Cancel 只杀直接子进程，孙进程持 pipe 会卡死 Wait
	if runtime.GOOS == "windows" {
		cmd.Cancel = func() error {
			if cmd.Process != nil {
				kill := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid))
				_ = kill.Run()
			}
			return nil
		}
		cmd.WaitDelay = 5 * time.Second
	}
	var out strings.Builder
	var errb strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &errb
	runErr := cmd.Run()
	result := truncateOutput(out.String())
	if errb.Len() > 0 {
		result += "\n[stderr]\n" + truncateOutput(errb.String())
	}
	if runErr != nil {
		return result, runErr
	}
	return result, nil
}

// sanitizedEnv 子进程环境白名单（系统 PATH/TEMP/USERPROFILE 等 + 语言运行时常规变量）
func sanitizedEnv() []string {
	allow := map[string]bool{
		"PATH": true, "PATHEXT": true, "SystemRoot": true, "SystemDrive": true,
		"TEMP": true, "TMP": true, "USERPROFILE": true, "HOMEDRIVE": true, "HOMEPATH": true,
		"APPDATA": true, "LOCALAPPDATA": true, "PROGRAMDATA": true, "PROGRAMFILES": true,
		"WINDIR": true, "COMSPEC": true, "COMPUTERNAME": true, "USERNAME": true,
		"OS": true, "PROCESSOR_ARCHITECTURE": true, "NUMBER_OF_PROCESSORS": true,
		// Go / Node 开发链路
		"GOPATH": true, "GOROOT": true, "GOCACHE": true, "GOMODCACHE": true, "GOPROXY": true,
		"HOME": true, "LANG": true, "TZ": true,
	}
	var out []string
	for _, kv := range os.Environ() {
		eq := strings.Index(kv, "=")
		if eq <= 0 {
			continue
		}
		k := kv[:eq]
		upper := strings.ToUpper(k)
		// 阻断一切密钥/代理类变量
		if strings.Contains(upper, "KEY") || strings.Contains(upper, "TOKEN") ||
			strings.Contains(upper, "SECRET") || strings.Contains(upper, "PROXY") ||
			strings.Contains(upper, "PASSWORD") || strings.Contains(upper, "CREDENTIAL") {
			continue
		}
		if allow[k] || allow[upper] {
			out = append(out, kv)
		}
	}
	return out
}