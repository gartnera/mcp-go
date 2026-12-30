package schemavalidation

import (
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// TestStrictInputSchemaDefault_RejectsUnknownPropertyWithValidation is the
// integration check: combined with WithInputSchemaValidation, the server
// rejects an unknown property without per-tool WithSchemaAdditionalProperties
// calls. This is the boilerplate-removal use case.
func TestStrictInputSchemaDefault_RejectsUnknownPropertyWithValidation(t *testing.T) {
	srv := server.NewMCPServer("test", "1.0.0",
		server.WithStrictInputSchemaDefault(),
		WithInputSchemaValidation(),
	)
	tool := mcp.NewTool("kubernetes_list",
		mcp.WithString("resourceType", mcp.Required()),
		mcp.WithString("continue"),
	)
	srv.AddTool(tool, okHandler)

	resp := callTool(t, srv, "kubernetes_list", map[string]any{
		"resourceType": "pods",
		"cursor":       "abc",
	})
	requireToolErrorContaining(t, resp, "cursor")
}
