// Copyright 2025 The Go MCP SDK Authors. All rights reserved.
// Use of this source code is governed by an MIT-style
// license that can be found in the LICENSE file.

package main

import (
	"context"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type SayHiParams struct {
	Name string `json:"name"`
}

func SayHi(ctx context.Context, req *mcp.CallToolRequest, args SayHiParams) (*mcp.CallToolResult, any, error) {
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: "hola " + args.Name},
		},
	}, nil, nil
}

func main() {
	// Create a server implementation
	impl := &mcp.Implementation{
		Name:    "myserver",
		Version: "v1.0.0",
	}

	// Create a new server
	server := mcp.NewServer(impl, nil)

	// Add the 'greet' tool
	mcp.AddTool(server, &mcp.Tool{
		Name:        "greet",
		Description: "A simple tool that returns a greeting.",
	}, SayHi)

	// Run the server over a stdio transport. This will block and wait for a client.
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
