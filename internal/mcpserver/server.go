// Package mcpserver espone il motore di QRcody agli agenti AI tramite il
// Model Context Protocol, su trasporto stdio.
package mcpserver

import (
	"context"
	"encoding/json"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Ciuffetto288/QRCody/internal/qr"
)

const instructions = `QRcody generates QR codes locally. No network, no account, no API key.

Workflow:
1. Call generate_qr with a URL/text or a typed data object.
2. Read the returned score and readable fields. verify defaults to "warn": the file is always written, but low scores are reported.
3. If the score is low or readable is false, call check_qr for the full report, then fix_qr to get a corrected style, then generate_qr again.
4. Use generate_batch for CSV input (ZIP or PDF output).

Style tips:
- Prefer a preset (classic, minimal, soft, ocean, violet, gold, mint, neon, rings) and only override a few fields.
- Read qrcody://options for valid shapes, textures, effects and content types.
- Read qrcody://templates for industry templates (id, name, hint).
- Keep error correction at Q or H for styled codes, and leave the quiet zone at 4 modules.`

// New costruisce il server MCP con tool e risorse già registrati.
func New(version string) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{
		Name:        "qrcody",
		Title:       "QRcody",
		Description: "Offline QR generator with readability verification",
		Version:     version,
	}, &mcp.ServerOptions{Instructions: instructions})

	registerTools(server)
	registerResources(server)
	return server
}

// Run avvia il server sul trasporto stdio finché il client non si disconnette.
func Run(ctx context.Context, version string) error {
	return New(version).Run(ctx, &mcp.StdioTransport{})
}

func registerResources(server *mcp.Server) {
	server.AddResource(&mcp.Resource{
		URI:         "qrcody://options",
		Name:        "options",
		Title:       "QRcody options",
		MIMEType:    "application/json",
		Description: "Content types, style presets, valid shapes, textures, effects, formats and verification modes.",
	}, func(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		data, err := json.MarshalIndent(optionsPayload(), "", "  ")
		if err != nil {
			return nil, err
		}
		return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{
			URI:      req.Params.URI,
			MIMEType: "application/json",
			Text:     string(data),
		}}}, nil
	})

	server.AddResource(&mcp.Resource{
		URI:         "qrcody://templates",
		Name:        "templates",
		Title:       "QRcody industry templates",
		MIMEType:    "application/json",
		Description: "Industry templates with id, name, hint and example content. Pass the id to generate_qr as template.",
	}, func(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		templates := qr.IndustryTemplates()
		compact := make([]map[string]any, 0, len(templates))
		for _, t := range templates {
			compact = append(compact, map[string]any{
				"id":       t.ID,
				"name":     t.Name,
				"category": t.Category,
				"hint":     t.Hint,
				"swatch":   t.Swatch,
				"content":  t.Content,
			})
		}
		data, err := json.MarshalIndent(compact, "", "  ")
		if err != nil {
			return nil, err
		}
		return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{
			URI:      req.Params.URI,
			MIMEType: "application/json",
			Text:     string(data),
		}}}, nil
	})
}

func optionsPayload() map[string]any {
	presets := make([]map[string]string, 0)
	for _, p := range presetsList() {
		presets = append(presets, map[string]string{"name": p.Name, "label": p.Label})
	}
	return map[string]any{
		"contentTypes": qr.Types,
		"presets":      presets,
		"style":        styleNames(),
		"formats":      []string{"png", "svg", "pdf", "jpg", "tiff"},
		"verifyModes":  []string{"off", "warn", "strict"},
		"verifyLevels": []string{"relaxed", "normal", "strict"},
		"pdfPageSizes": []string{"A4", "A3", "A5", "Letter", "Legal"},
		"pdfPerPage":   []int{1, 2, 4, 6, 9, 12, 16, 24},
		"styleExample": map[string]any{
			"moduleShape": "rounded",
			"fg":          "#111111",
			"bg":          "#FFFFFF",
			"ecc":         "Q",
			"quietZone":   4,
			"gradient": map[string]any{
				"enabled": true,
				"type":    "linear",
				"angle":   45,
				"stops": []map[string]any{
					{"offset": 0, "color": "#0EA5E9"},
					{"offset": 1, "color": "#1D4ED8"},
				},
			},
		},
		"dataExample": map[string]any{
			"type": "wifi",
			"wifi": map[string]any{"ssid": "Studio", "password": "segreta", "security": "WPA"},
		},
	}
}
