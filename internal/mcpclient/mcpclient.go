// Package mcpclient 封装 MCP (Model Context Protocol) 客户端：stdio 服务器生命周期管理 +
// 工具发现（转 provider.ToolDef 注入 agent loop）+ 工具调用。
package mcpclient

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"

	"github.com/hj/nex-a-promax/internal/provider"
)

// Config MCP 服务器配置（mcp.json 声明式）
type Config struct {
	Name    string            `json:"name"`
	Command string            `json:"command"`
	Args    []string          `json:"args,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
	Timeout time.Duration     `json:"-"` // CallTool 超时，默认 60s
}

// Server 一个已连接的 MCP 服务器
type Server struct {
	Name   string
	client *client.Client
	tools  []provider.ToolDef
}

// Manager 管理多个 MCP 服务器连接
type Manager struct {
	mu      sync.Mutex
	servers map[string]*Server
}

func NewManager() *Manager {
	return &Manager{servers: map[string]*Server{}}
}

// Start 启动 stdio MCP 服务器并完成握手 + 工具发现
func (m *Manager) Start(ctx context.Context, cfg Config) (*Server, error) {
	if cfg.Name == "" || cfg.Command == "" {
		return nil, fmt.Errorf("mcp server config needs name and command")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if old, ok := m.servers[cfg.Name]; ok {
		_ = old.client.Close()
		delete(m.servers, cfg.Name)
	}
	env := make([]string, 0, len(cfg.Env))
	for k, v := range cfg.Env {
		env = append(env, k+"="+v)
	}
	cl, err := client.NewStdioMCPClient(cfg.Command, env, cfg.Args...)
	if err != nil {
		return nil, fmt.Errorf("start mcp %s: %w", cfg.Name, err)
	}
	s := &Server{Name: cfg.Name, client: cl}
	initReq := mcp.InitializeRequest{Params: mcp.InitializeParams{
		ProtocolVersion: mcp.LATEST_PROTOCOL_VERSION,
		ClientInfo:      mcp.Implementation{Name: "nex-a-promax", Version: "0.2.0"},
	}}
	ctx2, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if _, err := cl.Initialize(ctx2, initReq); err != nil {
		_ = cl.Close()
		return nil, fmt.Errorf("initialize mcp %s: %w", cfg.Name, err)
	}
	if err := s.discoverTools(ctx); err != nil {
		_ = cl.Close()
		return nil, err
	}
	m.servers[cfg.Name] = s
	return s, nil
}

// discoverTools ListTools 并转 provider.ToolDef（前缀 mcp_<server>_）
func (s *Server) discoverTools(ctx context.Context) error {
	ctx2, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	res, err := s.client.ListTools(ctx2, mcp.ListToolsRequest{})
	if err != nil {
		return fmt.Errorf("list tools: %w", err)
	}
	out := make([]provider.ToolDef, 0, len(res.Tools))
	for _, t := range res.Tools {
		schema := json.RawMessage("{}")
		if b, err := json.Marshal(t.InputSchema); err == nil && len(b) > 2 {
			schema = b
		}
		name := "mcp_" + s.Name + "_" + t.Name
		if len(name) > 64 {
			name = name[:64]
		}
		out = append(out, provider.ToolDef{
			Name:        name,
			Description: t.Description,
			Parameters:  json.RawMessage(schema),
		})
	}
	s.tools = out
	return nil
}

// Tools 返回该服务器已发现的工具
func (s *Server) Tools() []provider.ToolDef { return s.tools }

// CallTool 调用远端工具；isError 结果以 [error] 前缀返回内容（不返回 error，交给模型自纠）
func (s *Server) CallTool(ctx context.Context, tool string, args map[string]any) (string, error) {
	ctx2, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	req := mcp.CallToolRequest{}
	req.Params.Name = tool
	req.Params.Arguments = args
	res, err := s.client.CallTool(ctx2, req)
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	for _, c := range res.Content {
		switch cv := c.(type) {
		case mcp.TextContent:
			sb.WriteString(cv.Text)
		default:
			sb.WriteString("[non-text content]\n")
		}
	}
	out := sb.String()
	if res.IsError {
		return "[error] " + out, nil
	}
	return out, nil
}

// Stop 停止服务器
func (s *Server) Stop() error {
	if s.client == nil {
		return nil
	}
	return s.client.Close()
}

// StopAll 关闭全部连接（App 退出时）
func (m *Manager) StopAll() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range m.servers {
		_ = s.Stop()
	}
	m.servers = map[string]*Server{}
}

// GetServer 按名取
func (m *Manager) GetServer(name string) (*Server, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.servers[name]
	return s, ok
}

// ListServers 已连接服务器名
func (m *Manager) ListServers() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	names := make([]string, 0, len(m.servers))
	for k := range m.servers {
		names = append(names, k)
	}
	return names
}