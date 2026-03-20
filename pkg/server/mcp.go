package server

import (
	"ai-mcp-app/mcp"
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/dodit-widihantoro/go-chatbot/pkg/common"
)

type Request struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      int         `json:"id"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

type Response struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      int         `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   *RPCError   `json:"error,omitempty"`
}

type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type Tool struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	InputSchema InputSchema `json:"inputSchema"`
}

type InputSchema struct {
	Type       string              `json:"type"`
	Properties map[string]Property `json:"properties"`
	Required   []string            `json:"required"`
}

type Property struct {
	Type        string `json:"type"`
	Description string `json:"description,omitempty"`
}

type ToolCallParams struct {
	Name      string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments"`
}

type ToolResult struct {
	Content []ContentBlock `json:"content"`
}

type ContentBlock struct {
	Type string `json:"text"`
	Text string `json:"text"`
}

type MCPService struct {
	common *common.SystemService
}

func NewMCPService(common_ *common.SystemService) (*MCPService, error) {

	return &MCPService{
		common: common_,
	}, nil
}

func (ms *MCPService) Start() error {

	scanner := bufio.NewScanner(os.Stdin)
	encoder := json.NewEncoder(os.Stdout)

	for scanner.Scan() {
		var req mcp.Request
		if err := json.Unmarshal(scanner.Bytes(), &req); err != nil {
			continue
		}

		var result interface{}

		switch req.Method {
		case "tools/list":
			result = map[string]interface{}{
				"tools": []mcp.Tool{
					{
						Name:        "read_file",
						Description: "Read a file from disk",
						InputSchema: mcp.InputSchema{
							Type: "object",
							Properties: map[string]mcp.Property{
								"path": {Type: "string", Description: "File path to read"},
							},
							Required: []string{"path"},
						},
					},
					{
						Name:        "write_file",
						Description: "Write content to a file",
						InputSchema: mcp.InputSchema{
							Type: "object",
							Properties: map[string]mcp.Property{
								"path":    {Type: "string"},
								"content": {Type: "string"},
							},
							Required: []string{"path", "content"},
						},
					},
					{
						Name:        "list_files",
						Description: "List files in a directory",
						InputSchema: mcp.InputSchema{
							Type: "object",
							Properties: map[string]mcp.Property{
								"directory": {Type: "string"},
							},
							Required: []string{"directory"},
						},
					},
				},
			}

		case "tools/call":
			params, _ := json.Marshal(req.Params)
			var call mcp.ToolCallParams
			json.Unmarshal(params, &call)
			result = ms.handleTool(call)
		}

		encoder.Encode(mcp.Response{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  result,
		})
	}

	return nil
}

func (ms *MCPService) handleTool(call mcp.ToolCallParams) mcp.ToolResult {
	switch call.Name {
	case "read_file":
		path := call.Arguments["path"].(string)
		data, err := os.ReadFile(path)
		if err != nil {
			return ms.textResult("Error: " + err.Error())
		}
		return ms.textResult(string(data))

	case "write_file":
		path := call.Arguments["path"].(string)
		content := call.Arguments["content"].(string)
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			return ms.textResult("Error: " + err.Error())
		}
		return ms.textResult("Written to " + path)

	case "list_files":
		dir := call.Arguments["directory"].(string)
		entries, err := os.ReadDir(dir)
		if err != nil {
			return ms.textResult("Error: " + err.Error())
		}
		var names []string
		for _, e := range entries {
			names = append(names, filepath.Join(dir, e.Name()))
		}
		result := ""
		for _, n := range names {
			result += n + "\n"
		}
		return ms.textResult(result)
	}
	return ms.textResult("Unknown tool: " + call.Name)
}

func (ms *MCPService) textResult(text string) mcp.ToolResult {
	return mcp.ToolResult{
		Content: []mcp.ContentBlock{{Type: "text", Text: text}},
	}
}
