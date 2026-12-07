package projectscan

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"skillhub/apps/desktop/internal/llm"
	"skillhub/contract"
)

const MaxToolCalls = 12
const MaxToolBytes = 24 << 10
const MaxToolReply = 4 << 10
const MaxModelRounds = 5

// Retrieval hosts an actual MCP server/client over in-memory JSON-RPC transport.
// Tools can access only the reviewed, sanitized scan snapshot, never the disk.
type Retrieval struct {
	Client       *mcp.ClientSession
	server       *mcp.ServerSession
	mu           sync.Mutex
	files        map[string]contract.ProjectEvidence
	paths        []string
	sources      map[string]bool
	calls, bytes int
	trace        []contract.ProjectToolTrace
}

type listArgs struct {
	Path string `json:"path" jsonschema:"Relative directory, dot for root"`
}
type searchArgs struct {
	Query string `json:"query" jsonschema:"Literal text to find in reviewed paths and content, at most 120 characters"`
}
type readArgs struct {
	Path      string `json:"path" jsonschema:"Exact reviewed relative file path"`
	StartLine int    `json:"startLine" jsonschema:"First line, one based"`
	LineCount int    `json:"lineCount" jsonschema:"Number of lines to return, at most 60"`
}

func NewRetrieval(ctx context.Context, files []contract.ProjectEvidence) (*Retrieval, error) {
	r := &Retrieval{files: map[string]contract.ProjectEvidence{}, sources: map[string]bool{}, trace: []contract.ProjectToolTrace{}}
	for _, f := range files {
		r.files[f.Path] = f
		r.paths = append(r.paths, f.Path)
	}
	sort.Strings(r.paths)
	server := mcp.NewServer(&mcp.Implementation{Name: "skillhub-project-readonly", Version: "1.0.0"}, nil)
	annotations := &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: new(bool), DestructiveHint: new(bool)}
	mcp.AddTool(server, &mcp.Tool{Name: "list_project_directory", Description: "List reviewed project directories/files without contents. Up to 40 children. Cannot access unselected files.", Annotations: annotations}, func(ctx context.Context, _ *mcp.CallToolRequest, args listArgs) (*mcp.CallToolResult, any, error) {
		return r.execute(ctx, "list_project_directory", args, func() (any, []string, error) {
			p := path.Clean(args.Path)
			if !validRelative(p, true) {
				return nil, nil, errors.New("只允许相对项目路径")
			}
			prefix := ""
			if p != "." {
				prefix = p + "/"
			}
			items := []string{}
			seen := map[string]bool{}
			more := false
			for _, name := range r.paths {
				if !strings.HasPrefix(name, prefix) {
					continue
				}
				rel := strings.TrimPrefix(name, prefix)
				first, _, nested := strings.Cut(rel, "/")
				if nested {
					first += "/"
				}
				if !seen[first] {
					seen[first] = true
					if len(items) < 40 {
						items = append(items, first)
					} else {
						more = true
					}
				}
			}
			return map[string]any{"path": p, "entries": items, "more": more}, nil, nil
		})
	})
	mcp.AddTool(server, &mcp.Tool{Name: "search_project", Description: "Literal search of reviewed project file names and sanitized snippets. Returns at most 12 short matching lines, not full files.", Annotations: annotations}, func(ctx context.Context, _ *mcp.CallToolRequest, args searchArgs) (*mcp.CallToolResult, any, error) {
		return r.execute(ctx, "search_project", args, func() (any, []string, error) {
			q := strings.ToLower(strings.TrimSpace(args.Query))
			if q == "" || len(q) > 360 {
				return nil, nil, errors.New("搜索词需为 1–120 个字符")
			}
			matches := []map[string]any{}
			used := []string{}
			more := false
			for _, p := range r.paths {
				f := r.files[p]
				if strings.Contains(strings.ToLower(p), q) && len(matches) < 12 {
					matches = append(matches, map[string]any{"path": p, "kind": f.Kind})
				}
				for line, text := range strings.Split(f.Content, "\n") {
					if !strings.Contains(strings.ToLower(text), q) {
						continue
					}
					if len(matches) >= 12 {
						more = true
						break
					}
					matches = append(matches, map[string]any{"path": p, "line": line + 1, "text": shortText(text, 240)})
					used = append(used, p)
				}
			}
			return map[string]any{"matches": matches, "more": more}, used, nil
		})
	})
	mcp.AddTool(server, &mcp.Tool{Name: "read_project_file", Description: "Read a small line range from an exact reviewed project file snapshot. Never reads unselected files or the current filesystem. Returns at most 60 lines / 4KB, with truncation metadata.", Annotations: annotations}, func(ctx context.Context, _ *mcp.CallToolRequest, args readArgs) (*mcp.CallToolResult, any, error) {
		return r.execute(ctx, "read_project_file", args, func() (any, []string, error) {
			if !validRelative(args.Path, false) {
				return nil, nil, errors.New("只允许已选文件的相对路径")
			}
			f, ok := r.files[args.Path]
			if !ok {
				return nil, nil, errors.New("文件未授权或不在扫描快照中")
			}
			if args.StartLine < 1 || args.LineCount < 1 || args.LineCount > 60 {
				return nil, nil, errors.New("startLine 至少为 1，lineCount 为 1–60")
			}
			lines := strings.Split(f.Content, "\n")
			if args.StartLine > len(lines) {
				return nil, nil, errors.New("起始行超出快照范围")
			}
			end := min(len(lines), args.StartLine-1+args.LineCount)
			text := strings.Join(lines[args.StartLine-1:end], "\n")
			bounded := shortText(text, 2400)
			return map[string]any{"path": f.Path, "startLine": args.StartLine, "endLine": end, "content": bounded, "more": end < len(lines) || bounded != text, "snapshotTruncated": f.Truncated, "redacted": f.Redacted}, []string{f.Path}, nil
		})
	})
	st, ct := mcp.NewInMemoryTransports()
	ss, err := server.Connect(ctx, st, nil)
	if err != nil {
		return nil, err
	}
	r.server = ss
	client := mcp.NewClient(&mcp.Implementation{Name: "skillhub-project-host", Version: "1.0.0"}, nil)
	cs, err := client.Connect(ctx, ct, nil)
	if err != nil {
		_ = ss.Close()
		return nil, err
	}
	r.Client = cs
	return r, nil
}

func validRelative(p string, root bool) bool {
	return p != "" && (p != "." || root) && p != ".." && !strings.HasPrefix(p, "../") && !strings.HasPrefix(p, "/") && !strings.ContainsAny(p, "\\:\x00") && path.Clean(p) == p
}
func shortText(s string, n int) string {
	if len(s) <= n {
		return s
	}
	b := []byte(s)[:n]
	for !utf8.Valid(b) {
		b = b[:len(b)-1]
	}
	return string(b)
}

func (r *Retrieval) execute(ctx context.Context, name string, args any, fn func() (any, []string, error)) (*mcp.CallToolResult, any, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if ctx.Err() != nil {
		return nil, nil, ctx.Err()
	}
	if r.calls >= MaxToolCalls || r.bytes >= MaxToolBytes {
		return nil, nil, errors.New("检索预算已用尽，请根据已获得证据生成并标记未知项")
	}
	r.calls++
	value, sources, err := fn()
	if err != nil {
		value = map[string]string{"error": err.Error()}
	}
	b, _ := json.Marshal(value)
	if len(b) > MaxToolReply || len(b) > MaxToolBytes-r.bytes {
		b = []byte(`{"error":"本次结果超过剩余检索预算，请缩小行范围或目录"}`)
		sources = nil
		err = errors.New("tool reply budget exceeded")
	}
	if len(b) > MaxToolBytes-r.bytes {
		return nil, nil, errors.New("检索预算已用尽")
	}
	r.bytes += len(b)
	for _, p := range sources {
		r.sources[p] = true
	}
	encoded, _ := json.Marshal(args)
	r.trace = append(r.trace, contract.ProjectToolTrace{Tool: name, Arguments: string(encoded), Bytes: len(b), Error: err != nil})
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(b)}}, IsError: err != nil}, nil, nil
}
func (r *Retrieval) Close() { _ = r.Client.Close(); _ = r.server.Close() }
func (r *Retrieval) Stats() ([]string, int, []contract.ProjectToolTrace) {
	r.mu.Lock()
	defer r.mu.Unlock()
	sources := []string{}
	for p := range r.sources {
		sources = append(sources, p)
	}
	sort.Strings(sources)
	return sources, r.bytes, append([]contract.ProjectToolTrace{}, r.trace...)
}
func (r *Retrieval) Tools(ctx context.Context) ([]llm.ToolDefinition, error) {
	listed, err := r.Client.ListTools(ctx, nil)
	if err != nil {
		return nil, err
	}
	out := []llm.ToolDefinition{}
	for _, t := range listed.Tools {
		out = append(out, llm.ToolDefinition{Type: "function", Function: llm.FunctionDefinition{Name: t.Name, Description: t.Description, Parameters: t.InputSchema}})
	}
	return out, nil
}
func (r *Retrieval) Call(ctx context.Context, name, args string) (string, error) {
	if len(args) > 4096 || !json.Valid([]byte(args)) {
		return `{"error":"invalid tool arguments"}`, nil
	}
	result, err := r.Client.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: json.RawMessage(args)})
	if err != nil {
		return `{"error":"MCP 工具调用失败，请检查工具名和参数"}`, nil
	}
	parts := []string{}
	for _, c := range result.Content {
		if t, ok := c.(*mcp.TextContent); ok {
			parts = append(parts, t.Text)
		}
	}
	return strings.Join(parts, "\n"), nil
}

// Summary omits all source bodies and provides only a small discovery entry point.
func Summary(scan contract.ProjectScan, files []contract.ProjectEvidence) string {
	paths := []string{}
	dirs := map[string]bool{}
	for _, f := range files {
		paths = append(paths, f.Path)
		dirs[strings.Split(f.Path, "/")[0]] = true
	}
	sort.Strings(paths)
	root := []string{}
	for d := range dirs {
		root = append(root, d)
	}
	sort.Strings(root)
	value := map[string]any{"project": scan.ProjectName, "languages": scan.Languages, "reviewedFiles": len(files), "rootEntries": root[:min(len(root), 20)], "discoveryPaths": paths[:min(len(paths), 12)], "scanLimited": scan.Limited, "budget": fmt.Sprintf("最多 %d 次模型请求 / %d 次工具调用 / %dKB 工具返回，单次最多 4KB", MaxModelRounds, MaxToolCalls, MaxToolBytes/1024)}
	b, _ := json.Marshal(value)
	return string(b)
}
