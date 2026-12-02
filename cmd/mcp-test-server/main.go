// mcp-test-server 测试辅助：一个最小 stdio MCP 服务器，暴露 echo 工具
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	s := server.NewMCPServer("nex-a-test-server", "1.0.0")
	echo := mcp.NewTool("echo",
		mcp.WithDescription("echo back the input text"),
		mcp.WithString("text", mcp.Required(), mcp.Description("text to echo")),
	)
	s.AddTool(echo, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		text, _ := req.RequireString("text")
		return mcp.NewToolResultText("echo: " + text), nil
	})
	fail := mcp.NewTool("fail", mcp.WithDescription("always returns a tool error"))
	s.AddTool(fail, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return mcp.NewToolResultError("intentional failure for testing"), nil
	})
	if err := server.ServeStdio(s); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
