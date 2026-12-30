package server

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/mark3labs/mcp-go/mcp"
)

// InputSchemaValidator validates tool call arguments against a tool's
// declared input schema. Enable it with [WithInputSchemaValidation].
//
// Package server ships no implementation so that it does not depend on a
// JSON Schema library; the schemavalidation subpackage provides one.
// Implementations must be safe for concurrent use.
type InputSchemaValidator interface {
	// ValidateToolInput checks arguments, the raw "arguments" value of a
	// tools/call request, against tool's input schema. A non-nil error is
	// returned to the client as a tool execution error carrying the error's
	// message.
	ValidateToolInput(ctx context.Context, tool mcp.Tool, arguments any) error
	// InvalidateTools drops any state cached for the named tools. The server
	// calls it when tools are removed.
	InvalidateTools(names ...string)
	// InvalidateAllTools drops all cached state. The server calls it when the
	// whole tool set is replaced.
	InvalidateAllTools()
}

// OutputSchemaValidator validates a tool's structured content against the
// tool's declared output schema. Enable it with [WithOutputSchemaValidation].
//
// Package server ships no implementation so that it does not depend on a
// JSON Schema library; the schemavalidation subpackage provides one.
// Implementations must be safe for concurrent use.
type OutputSchemaValidator interface {
	// ValidateToolOutput checks structuredContent against tool's output
	// schema. The server calls it only for results that are not errors and
	// carry structured content; RawStructuredContent is passed as a
	// json.RawMessage when set. A non-nil error replaces the result with a
	// tool execution error carrying the error's message.
	ValidateToolOutput(ctx context.Context, tool mcp.Tool, structuredContent any) error
	// InvalidateTools drops any state cached for the named tools. The server
	// calls it when tools are removed.
	InvalidateTools(names ...string)
	// InvalidateAllTools drops all cached state. The server calls it when the
	// whole tool set is replaced.
	InvalidateAllTools()
}

// validateToolInput runs the configured input validator, if any.
func (s *MCPServer) validateToolInput(ctx context.Context, tool mcp.Tool, arguments any) error {
	if s.inputValidator == nil {
		return nil
	}
	return s.inputValidator.ValidateToolInput(ctx, tool, arguments)
}

// validateToolOutput runs the configured output validator, if any, against a
// tool result's structured content. Error results and results without
// structured content are not validated.
func (s *MCPServer) validateToolOutput(ctx context.Context, tool mcp.Tool, structured any, rawStructured []byte, isError bool) error {
	if s.outputValidator == nil || isError {
		return nil
	}
	if trimmed := bytes.TrimSpace(rawStructured); len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null")) {
		structured = json.RawMessage(rawStructured)
	}
	if structured == nil {
		return nil
	}
	return s.outputValidator.ValidateToolOutput(ctx, tool, structured)
}

// invalidateSchemaValidators drops cached validator state for the named
// tools, or for every tool when all is true.
func (s *MCPServer) invalidateSchemaValidators(all bool, names ...string) {
	for _, v := range []interface {
		InvalidateTools(names ...string)
		InvalidateAllTools()
	}{s.inputValidator, s.outputValidator} {
		if v == nil {
			continue
		}
		if all {
			v.InvalidateAllTools()
		} else {
			v.InvalidateTools(names...)
		}
	}
}

// validationToolResult builds the SEP-1303 compliant tool execution error
// surfaced when schema validation fails. It uses the standard
// NewToolResultError helper so validation failures are shaped identically
// to errors produced by tool handlers themselves.
func validationToolResult(err error) *mcp.CallToolResult {
	return mcp.NewToolResultError(err.Error())
}
