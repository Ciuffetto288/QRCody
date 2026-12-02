package mcpserver

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func connect(t *testing.T) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()

	server := New("test")
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1"}, nil)

	ct, st := mcp.NewInMemoryTransports()
	ss, err := server.Connect(ctx, st, nil)
	if err != nil {
		t.Fatalf("server connect: %v", err)
	}
	t.Cleanup(func() { ss.Close() })

	cs, err := client.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs
}

func TestToolsListed(t *testing.T) {
	cs := connect(t)
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{
		"generate_qr": false, "check_qr": false, "fix_qr": false, "scan_qr": false, "generate_batch": false,
	}
	for _, tool := range res.Tools {
		if _, ok := want[tool.Name]; ok {
			want[tool.Name] = true
		}
	}
	for name, found := range want {
		if !found {
			t.Errorf("tool %q is not registered", name)
		}
	}
}

func TestGenerateCheckScan(t *testing.T) {
	cs := connect(t)
	ctx := context.Background()
	outputPath := filepath.Join(t.TempDir(), "qr.png")

	res, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Name: "generate_qr",
		Arguments: map[string]any{
			"content": "https://esempio.it/menu",
			"preset":  "ocean",
			"style":   map[string]any{"moduleShape": "dot"},
			"output":  outputPath,
		},
	})
	if err != nil {
		t.Fatalf("generate_qr: %v", err)
	}
	if res.IsError {
		t.Fatalf("generate_qr returned an error: %v", res.Content)
	}

	data, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("output file: %v", err)
	}
	if len(data) < 8 || string(data[1:4]) != "PNG" {
		t.Fatalf("output is not a PNG: %q", data[:min(8, len(data))])
	}

	generated := decodeOutput(t, res)
	if generated["path"] != outputPath {
		t.Errorf("expected path %q, got %v", outputPath, generated["path"])
	}
	if asFloat(generated["score"]) <= 0 {
		t.Errorf("expected a positive score, got %v", generated["score"])
	}
	if _, ok := generated["payload"]; !ok {
		t.Errorf("structured output has no payload: %v", generated)
	}

	// Scan the generated file back.
	scan, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "scan_qr",
		Arguments: map[string]any{"image": outputPath},
	})
	if err != nil {
		t.Fatalf("scan_qr: %v", err)
	}
	if scan.IsError {
		t.Fatalf("scan_qr returned an error: %v", scan.Content)
	}
	text := textOf(scan)
	if text == "" {
		t.Error("scan_qr returned no text")
	}
}

func TestCheckAndFix(t *testing.T) {
	cs := connect(t)
	ctx := context.Background()

	args := map[string]any{
		"content": "https://esempio.it",
		"style": map[string]any{
			"fg":        "#EEEEEE",
			"bg":        "#FFFFFF",
			"ecc":       "L",
			"quietZone": 1,
		},
	}

	check, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "check_qr", Arguments: args})
	if err != nil {
		t.Fatalf("check_qr: %v", err)
	}
	if check.IsError {
		t.Fatalf("check_qr returned an error: %v", check.Content)
	}
	checkOut := decodeOutput(t, check)
	if _, ok := checkOut["camera"]; !ok {
		t.Errorf("check_qr has no camera report: %v", checkOut)
	}

	fix, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "fix_qr", Arguments: args})
	if err != nil {
		t.Fatalf("fix_qr: %v", err)
	}
	if fix.IsError {
		t.Fatalf("fix_qr returned an error: %v", fix.Content)
	}
	fixOut := decodeOutput(t, fix)
	if _, ok := fixOut["style"]; !ok {
		t.Errorf("fix_qr has no corrected style: %v", fixOut)
	}
}

func TestResources(t *testing.T) {
	cs := connect(t)
	ctx := context.Background()

	for _, uri := range []string{"qrcody://options", "qrcody://templates"} {
		res, err := cs.ReadResource(ctx, &mcp.ReadResourceParams{URI: uri})
		if err != nil {
			t.Fatalf("read %s: %v", uri, err)
		}
		if len(res.Contents) != 1 || res.Contents[0].Text == "" {
			t.Fatalf("read %s: empty contents", uri)
		}
		var payload any
		if err := json.Unmarshal([]byte(res.Contents[0].Text), &payload); err != nil {
			t.Fatalf("read %s: invalid JSON: %v", uri, err)
		}
	}
}

func TestBatchInlineCSV(t *testing.T) {
	cs := connect(t)
	ctx := context.Background()
	out := filepath.Join(t.TempDir(), "batch.zip")

	res, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Name: "generate_batch",
		Arguments: map[string]any{
			"csv":              "content,name\nhttps://a.it,uno\nhttps://b.it,due\n",
			"output":           out,
			"format":           "png",
			"filename_pattern": "qr-{{name}}",
		},
	})
	if err != nil {
		t.Fatalf("generate_batch: %v", err)
	}
	if res.IsError {
		t.Fatalf("generate_batch returned an error: %s", textOf(res))
	}
	if _, err := os.Stat(out); err != nil {
		t.Fatalf("batch output: %v", err)
	}
	got := decodeOutput(t, res)
	if asFloat(got["succeeded"]) != 2 {
		t.Errorf("expected 2 rows, got %v", got["succeeded"])
	}
}

func decodeOutput(t *testing.T, res *mcp.CallToolResult) map[string]any {
	t.Helper()
	if res.StructuredContent == nil {
		t.Fatalf("missing structured content: %v", res.Content)
	}
	switch v := res.StructuredContent.(type) {
	case map[string]any:
		return v
	default:
		buf, err := json.Marshal(v)
		if err != nil {
			t.Fatalf("structured content: %v", err)
		}
		var out map[string]any
		if err := json.Unmarshal(buf, &out); err != nil {
			t.Fatalf("structured content: %v", err)
		}
		return out
	}
}

func asFloat(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case float32:
		return float64(n)
	case int:
		return float64(n)
	case int64:
		return float64(n)
	case json.Number:
		f, _ := n.Float64()
		return f
	}
	return 0
}

func textOf(res *mcp.CallToolResult) string {
	for _, content := range res.Content {
		if text, ok := content.(*mcp.TextContent); ok {
			return text.Text
		}
	}
	return ""
}
