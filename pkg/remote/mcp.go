package remote

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
)

// mcpOutcome is the transport-neutral result of dispatching one JSON-RPC 2.0
// MCP message. HTTP (/mcp) and stdio (ServeStdio) share this exact handler.
type mcpOutcome struct {
	response       *rpcResponse
	notification   bool
	badNoID        bool
	toolName       string
	toolCode       string
	toolStart      time.Time
	hasToolMetrics bool
}

// handleMCP dispatches one raw JSON-RPC 2.0 MCP message against s using the
// provided execute callback (so HTTP adds admission/rate-limiting while stdio
// executes directly).
func handleMCP(ctx context.Context, s *Service, exec func(ctx context.Context, name string, input []byte) (*Result, error), raw []byte) mcpOutcome {
	fail := func(id json.RawMessage, code int, msg string) mcpOutcome {
		if !validRPCID(id) {
			id = json.RawMessage("null")
		}
		return mcpOutcome{response: &rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{code, msg}}}
	}
	var env rpcEnvelope
	if err := Decode(raw, &env); err != nil {
		code := -32600
		if !json.Valid(raw) {
			code = -32700
		}
		return fail(nil, code, "Invalid JSON-RPC message")
	}
	if env.JSONRPC != "2.0" || len(env.ID) > 0 && !validRPCID(env.ID) || env.Method == "" {
		return fail(nil, -32600, "Invalid JSON-RPC envelope")
	}
	if len(env.Result) > 0 || len(env.Error) > 0 {
		return fail(env.ID, -32600, "Unexpected response message")
	}
	if len(env.ID) == 0 {
		if !strings.HasPrefix(env.Method, "notifications/") {
			return mcpOutcome{badNoID: true}
		}
		return mcpOutcome{notification: true}
	}
	ok := func(value any) mcpOutcome {
		return mcpOutcome{response: &rpcResponse{JSONRPC: "2.0", ID: env.ID, Result: value}}
	}
	params := env.Params
	if len(params) == 0 {
		params = []byte("{}")
	}
	switch env.Method {
	case "initialize":
		var p struct {
			ProtocolVersion string                     `json:"protocolVersion"`
			Capabilities    map[string]json.RawMessage `json:"capabilities"`
			ClientInfo      map[string]json.RawMessage `json:"clientInfo"`
			Meta            map[string]json.RawMessage `json:"_meta,omitempty"`
		}
		var clientName, clientVersion string
		decodeErr := Decode(params, &p)
		nameErr := json.Unmarshal(p.ClientInfo["name"], &clientName)
		versionErr := json.Unmarshal(p.ClientInfo["version"], &clientVersion)
		if decodeErr != nil || p.ProtocolVersion == "" || p.Capabilities == nil || nameErr != nil || versionErr != nil || clientName == "" || clientVersion == "" {
			return fail(env.ID, -32602, "Invalid initialize parameters")
		}
		return ok(map[string]any{
			"protocolVersion": ProtocolVersion,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]string{"name": "pofo", "version": s.Version},
			"instructions":    Instructions,
		})
	case "ping":
		var p struct {
			Meta map[string]json.RawMessage `json:"_meta,omitempty"`
		}
		if Decode(params, &p) != nil {
			return fail(env.ID, -32602, "Invalid ping parameters")
		}
		return ok(map[string]any{})
	case "tools/list":
		var p struct {
			Cursor string                     `json:"cursor,omitempty"`
			Meta   map[string]json.RawMessage `json:"_meta,omitempty"`
		}
		if Decode(params, &p) != nil || p.Cursor != "" {
			return fail(env.ID, -32602, "This tool list has no cursor")
		}
		return ok(map[string]any{"tools": Tools()})
	case "tools/call":
		var p struct {
			Name      string                     `json:"name"`
			Arguments json.RawMessage            `json:"arguments,omitempty"`
			Meta      map[string]json.RawMessage `json:"_meta,omitempty"`
		}
		if Decode(params, &p) != nil || p.Name == "" {
			return fail(env.ID, -32602, "Invalid tool call")
		}
		known := false
		for _, op := range operations {
			if op.name == p.Name {
				known = true
			}
		}
		if !known {
			return fail(env.ID, -32602, "Unknown tool")
		}
		if len(p.Arguments) == 0 {
			p.Arguments = []byte("{}")
		}
		start := time.Now()
		result, err := exec(ctx, p.Name, p.Arguments)
		var domain any = result
		code := ""
		if err != nil {
			pe := publicError(err)
			domain = ErrorResult{pe}
			code = pe.Code
		}
		text, marshalErr := json.Marshal(domain)
		if marshalErr != nil {
			text, _ = json.Marshal(ErrorResult{&Error{Code: "internal_error", Message: "Result could not be encoded."}})
			err = marshalErr
			code = "internal_error"
		}
		response := rpcResponse{JSONRPC: "2.0", ID: env.ID, Result: toolResult{[]content{{"text", string(text)}}, err != nil}}
		encoded, _ := json.Marshal(response)
		if len(encoded) > MaxResponseBytes {
			code = "response_too_large"
			text, _ = json.Marshal(ErrorResult{&Error{Code: code, Message: "Remove sections or split the request; response exceeds 1 MiB."}})
			response.Result = toolResult{[]content{{"text", string(text)}}, true}
		}
		return mcpOutcome{
			response:       &response,
			toolName:       p.Name,
			toolCode:       code,
			toolStart:      start,
			hasToolMetrics: true,
		}
	default:
		return fail(env.ID, -32601, fmt.Sprintf("Unknown method %q", env.Method))
	}
}

// ServeStdio runs the MCP JSON-RPC 2.0 server over newline-delimited JSON on
// r and w, sharing the exact same protocol handler and tools as the HTTP /mcp
// endpoint. Notifications produce no response; EOF or context cancellation
// terminates the loop cleanly. Each request is bounded by MaxRequestBytes and
// a 60-second execution deadline.
func ServeStdio(ctx context.Context, s *Service, r io.Reader, w io.Writer) error {
	if s == nil {
		return fmt.Errorf("remote: nil service")
	}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 4096), MaxRequestBytes+1024)
	for sc.Scan() {
		if err := ctx.Err(); err != nil {
			return err
		}
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		reqCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
		out := handleMCP(reqCtx, s, func(c context.Context, name string, input []byte) (*Result, error) {
			return s.Execute(c, name, input)
		}, line)
		cancel()
		if out.notification {
			continue
		}
		if out.badNoID {
			out.response = &rpcResponse{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{-32600, "Invalid JSON-RPC request"}}
		}
		if out.response == nil {
			continue
		}
		b, err := json.Marshal(out.response)
		if err != nil {
			return err
		}
		b = append(b, '\n')
		if _, err := w.Write(b); err != nil {
			return err
		}
	}
	if err := sc.Err(); err != nil {
		return err
	}
	return ctx.Err()
}
