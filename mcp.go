package main

import (
	"bufio"
	"encoding/json"
	"os"
)

// Minimal MCP server over stdio (JSON-RPC 2.0), standard library only.
// Exposes the same operations as the CLI: subnet_info, subnet_contains,
// subnet_overlaps, subnet_split.

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

var toolDefs = []map[string]any{
	{
		"name":        "subnet_info",
		"description": "Describe a CIDR block: network, last/broadcast, netmask, wildcard, address count.",
		"inputSchema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"cidr": map[string]any{"type": "string", "description": "CIDR block, e.g. 192.168.1.0/24 or 2001:db8::/32."},
			},
			"required": []string{"cidr"},
		},
	},
	{
		"name":        "subnet_contains",
		"description": "Check whether an IP address is inside a CIDR block.",
		"inputSchema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"cidr": map[string]any{"type": "string", "description": "CIDR block."},
				"ip":   map[string]any{"type": "string", "description": "IP address to test."},
			},
			"required": []string{"cidr", "ip"},
		},
	},
	{
		"name":        "subnet_overlaps",
		"description": "Check whether two CIDR blocks share any address.",
		"inputSchema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"a": map[string]any{"type": "string", "description": "First CIDR block."},
				"b": map[string]any{"type": "string", "description": "Second CIDR block."},
			},
			"required": []string{"a", "b"},
		},
	},
	{
		"name":        "subnet_split",
		"description": "Split a CIDR block into all subnets of a new prefix length (cap 65536).",
		"inputSchema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"cidr":              map[string]any{"type": "string", "description": "CIDR block to split."},
				"new_prefix_length": map[string]any{"type": "integer", "description": "New prefix length, e.g. 26."},
			},
			"required": []string{"cidr", "new_prefix_length"},
		},
	},
}

func serveMCP() error {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	enc := json.NewEncoder(os.Stdout)
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		var req rpcRequest
		if err := json.Unmarshal(line, &req); err != nil {
			continue
		}
		resp := handleRPC(&req)
		if resp != nil {
			if err := enc.Encode(resp); err != nil {
				return err
			}
		}
	}
	return sc.Err()
}

func handleRPC(req *rpcRequest) *rpcResponse {
	switch req.Method {
	case "initialize":
		return &rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "subnetmath", "version": "0.1.0"},
		}}
	case "notifications/initialized", "notifications/cancelled":
		return nil
	case "ping":
		return &rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{}}
	case "tools/list":
		return &rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{"tools": toolDefs}}
	case "tools/call":
		return handleToolCall(req)
	default:
		if len(req.ID) == 0 {
			return nil
		}
		return &rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32601, Message: "method not found: " + req.Method}}
	}
}

func toolResult(id json.RawMessage, text string, isErr bool) *rpcResponse {
	return &rpcResponse{JSONRPC: "2.0", ID: id, Result: map[string]any{
		"content": []map[string]any{{"type": "text", "text": text}},
		"isError": isErr,
	}}
}

func handleToolCall(req *rpcRequest) *rpcResponse {
	var params struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(req.Params, &params); err != nil {
		return &rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32602, Message: "invalid params"}}
	}
	var args struct {
		CIDR            string `json:"cidr"`
		IP              string `json:"ip"`
		A               string `json:"a"`
		B               string `json:"b"`
		NewPrefixLength int    `json:"new_prefix_length"`
	}
	_ = json.Unmarshal(params.Arguments, &args)

	switch params.Name {
	case "subnet_info":
		p, err := ParsePrefix(args.CIDR)
		if err != nil {
			return toolResult(req.ID, err.Error(), true)
		}
		out, _ := json.Marshal(InfoOf(p))
		return toolResult(req.ID, string(out), false)
	case "subnet_contains":
		p, err := ParsePrefix(args.CIDR)
		if err != nil {
			return toolResult(req.ID, err.Error(), true)
		}
		ok, err := Contains(p, args.IP)
		if err != nil {
			return toolResult(req.ID, err.Error(), true)
		}
		return toolResult(req.ID, boolJSON(ok), false)
	case "subnet_overlaps":
		a, err := ParsePrefix(args.A)
		if err != nil {
			return toolResult(req.ID, err.Error(), true)
		}
		b, err := ParsePrefix(args.B)
		if err != nil {
			return toolResult(req.ID, err.Error(), true)
		}
		ok, err := Overlaps(a, b)
		if err != nil {
			return toolResult(req.ID, err.Error(), true)
		}
		return toolResult(req.ID, boolJSON(ok), false)
	case "subnet_split":
		p, err := ParsePrefix(args.CIDR)
		if err != nil {
			return toolResult(req.ID, err.Error(), true)
		}
		subs, err := Split(p, args.NewPrefixLength)
		if err != nil {
			return toolResult(req.ID, err.Error(), true)
		}
		strs := make([]string, len(subs))
		for i, s := range subs {
			strs[i] = s.String()
		}
		out, _ := json.Marshal(map[string]any{"subnets": strs})
		return toolResult(req.ID, string(out), false)
	default:
		return &rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32602, Message: "unknown tool: " + params.Name}}
	}
}

func boolJSON(b bool) string {
	if b {
		return `{"result":true}`
	}
	return `{"result":false}`
}
