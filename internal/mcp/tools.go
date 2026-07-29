package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/NathanFirmo/send-to-kindle-mcp/internal/config"
	"github.com/NathanFirmo/send-to-kindle-mcp/internal/epub"
	"github.com/NathanFirmo/send-to-kindle-mcp/internal/kindle"
)

var ToolNames = []string{
	"send_to_kindle_markdown",
	"send_to_kindle_file",
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id,omitempty"`
	Result  any       `json:"result,omitempty"`
	Error   *rpcError `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func Serve(ctx context.Context, cfg config.Config, out io.Writer, in io.Reader) error {
	if in == nil {
		in = os.Stdin
	}
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)
	encoder := json.NewEncoder(out)
	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		var req rpcRequest
		if err := json.Unmarshal(scanner.Bytes(), &req); err != nil {
			_ = encoder.Encode(errorResponse(nil, -32700, err.Error()))
			continue
		}
		resp := handle(ctx, cfg, req)
		if req.ID != nil {
			if err := encoder.Encode(resp); err != nil {
				return err
			}
		}
	}
	return scanner.Err()
}

func handle(ctx context.Context, cfg config.Config, req rpcRequest) rpcResponse {
	switch req.Method {
	case "initialize":
		return ok(req.ID, map[string]any{
			"protocolVersion": "2024-11-05",
			"serverInfo":      map[string]any{"name": "send-to-kindle-mcp", "version": "0.1.0"},
			"capabilities":    map[string]any{"tools": map[string]any{}},
		})
	case "tools/list":
		return ok(req.ID, map[string]any{"tools": toolDefinitions()})
	case "tools/call":
		result, err := callTool(ctx, cfg, req.Params)
		if err != nil {
			return errorResponse(req.ID, -32000, err.Error())
		}
		return ok(req.ID, result)
	case "notifications/initialized":
		return ok(req.ID, map[string]any{})
	default:
		return errorResponse(req.ID, -32601, "method not found")
	}
}

func callTool(ctx context.Context, cfg config.Config, raw json.RawMessage) (any, error) {
	var req struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(raw, &req); err != nil {
		return nil, err
	}
	args := map[string]any{}
	if len(req.Arguments) > 0 {
		if err := json.Unmarshal(req.Arguments, &args); err != nil {
			return nil, err
		}
	}

	switch req.Name {
	case "send_to_kindle_markdown":
		return sendMarkdown(ctx, cfg, args)
	case "send_to_kindle_file":
		return sendFile(ctx, cfg, args)
	default:
		return nil, fmt.Errorf("unknown tool %q", req.Name)
	}
}

func sendMarkdown(ctx context.Context, cfg config.Config, args map[string]any) (any, error) {
	content := stringArg(args, "markdown", "")
	if content == "" {
		content = stringArg(args, "content", "")
	}
	if strings.TrimSpace(content) == "" {
		return nil, fmt.Errorf("markdown/content is required")
	}
	title := stringArg(args, "title", "Send to Kindle")
	subject := stringArg(args, "subject", title)
	format := stringArg(args, "format", "markdown")
	filename := stringArg(args, "filename", slugify(title)+".epub")
	keepFile := boolArg(args, "keep_file", false)

	tmpDir, err := os.MkdirTemp("", "send-to-kindle-mcp-*")
	if err != nil {
		return nil, err
	}
	if !keepFile {
		defer os.RemoveAll(tmpDir)
	}
	epubPath := filepath.Join(tmpDir, filename)
	if err := epub.Write(epubPath, epub.Document{
		Title:   title,
		Creator: cfg.From,
		Body:    content,
		Format:  format,
	}); err != nil {
		return nil, err
	}

	if err := sendWithTimeout(ctx, cfg, kindle.Message{
		Subject: subject,
		Body:    "Segue EPUB gerado por uma IA para leitura posterior no Kindle.",
		Attachment: kindle.Attachment{
			Path:        epubPath,
			Filename:    filename,
			ContentType: "application/epub+zip",
		},
	}); err != nil {
		return nil, err
	}
	return textResult(fmt.Sprintf("sent %s to %s", filename, cfg.KindleTo)), nil
}

func sendFile(ctx context.Context, cfg config.Config, args map[string]any) (any, error) {
	path := stringArg(args, "path", "")
	if path == "" {
		return nil, fmt.Errorf("path is required")
	}
	subject := stringArg(args, "subject", strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))
	filename := stringArg(args, "filename", filepath.Base(path))
	if err := sendWithTimeout(ctx, cfg, kindle.Message{
		Subject: subject,
		Body:    "Segue arquivo enviado por uma IA para leitura posterior no Kindle.",
		Attachment: kindle.Attachment{
			Path:     path,
			Filename: filename,
		},
	}); err != nil {
		return nil, err
	}
	return textResult(fmt.Sprintf("sent %s to %s", filename, cfg.KindleTo)), nil
}

func sendWithTimeout(ctx context.Context, cfg config.Config, msg kindle.Message) error {
	sendCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	errc := make(chan error, 1)
	go func() {
		errc <- kindle.Send(cfg, msg)
	}()
	select {
	case <-sendCtx.Done():
		return sendCtx.Err()
	case err := <-errc:
		return err
	}
}

func toolDefinitions() []map[string]any {
	return []map[string]any{
		{
			"name":        "send_to_kindle_markdown",
			"description": "Build an EPUB from Markdown or plain text generated by an AI and email it to the configured Kindle address.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"title":     map[string]any{"type": "string", "description": "Document title."},
					"markdown":  map[string]any{"type": "string", "description": "Markdown content to send."},
					"content":   map[string]any{"type": "string", "description": "Alias for markdown."},
					"format":    map[string]any{"type": "string", "enum": []string{"markdown", "text"}, "description": "Input format."},
					"subject":   map[string]any{"type": "string", "description": "Email subject. Defaults to title."},
					"filename":  map[string]any{"type": "string", "description": "Attachment filename. Defaults to a slugged title with .epub."},
					"keep_file": map[string]any{"type": "boolean", "description": "Keep the generated temporary EPUB on disk."},
				},
				"additionalProperties": false,
			},
		},
		{
			"name":        "send_to_kindle_file",
			"description": "Email an existing Kindle-compatible file such as EPUB, PDF, TXT, DOC, or DOCX to the configured Kindle address.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path":     map[string]any{"type": "string", "description": "Local file path to attach."},
					"subject":  map[string]any{"type": "string", "description": "Email subject."},
					"filename": map[string]any{"type": "string", "description": "Attachment filename override."},
				},
				"required":             []string{"path"},
				"additionalProperties": false,
			},
		},
	}
}

func textResult(text string) map[string]any {
	return map[string]any{"content": []map[string]any{{"type": "text", "text": text}}}
}

func ok(id any, result any) rpcResponse {
	return rpcResponse{JSONRPC: "2.0", ID: id, Result: result}
}

func errorResponse(id any, code int, message string) rpcResponse {
	return rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: code, Message: message}}
}

func stringArg(args map[string]any, key, fallback string) string {
	if value, ok := args[key].(string); ok {
		return value
	}
	return fallback
}

func boolArg(args map[string]any, key string, fallback bool) bool {
	if value, ok := args[key].(bool); ok {
		return value
	}
	return fallback
}

func slugify(value string) string {
	value = strings.ToLower(value)
	var out strings.Builder
	lastDash := false
	for _, r := range value {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			out.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash {
			out.WriteByte('-')
			lastDash = true
		}
	}
	result := strings.Trim(out.String(), "-")
	if result == "" {
		return "send-to-kindle"
	}
	return result
}
