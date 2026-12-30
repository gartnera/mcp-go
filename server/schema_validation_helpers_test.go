package server

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
)

func okHandler(_ context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return mcp.NewToolResultText("ok"), nil
}
