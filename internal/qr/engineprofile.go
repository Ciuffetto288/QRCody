package qr

import (
	"runtime"
	"time"

	"github.com/Ciuffetto288/QRCody/engine"
)

// EngineStage descrive il tempo di uno stage del motore.
type EngineStage struct {
	Name   string  `json:"name"`
	Millis float64 `json:"millis"`
}

// EngineProfile è il report on-demand del motore grafico per uno stile.
// Serve alla sezione "Motore" dell'app e alla CLI: mostra dove va il tempo,
// quanto lavoro è stato parallelizzato e quante risorse ha consumato.
type EngineProfile struct {
	Width       int           `json:"width"`
	Height      int           `json:"height"`
	Supersample int           `json:"supersample"`
	Workers     int           `json:"workers"`
	Tiles       int           `json:"tiles"`
	Modules     int           `json:"modules"`
	TotalMillis float64       `json:"totalMillis"`
	AllocBytes  uint64        `json:"allocBytes"`
	Allocations uint64        `json:"allocations"`
	CacheHits   int64         `json:"cacheHits"`
	CacheMisses int64         `json:"cacheMisses"`
	Warnings    []string      `json:"warnings,omitempty"`
	Stages      []EngineStage `json:"stages"`
}

// AnalyzeEngine renderizza lo stile e restituisce i tempi degli stage.
func AnalyzeEngine(payload string, style Style, px int) (*EngineProfile, error) {
	style.Normalize()
	if px < 64 {
		px = 64
	}
	if px > 6000 {
		px = 6000
	}
	mh0, mm0 := matrices.stats()
	ih0, im0 := images.stats()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)

	canvas, m, report, err := RenderCanvasReport(payload, style, px)
	if err != nil {
		return nil, err
	}
	runtime.ReadMemStats(&after)
	mh1, mm1 := matrices.stats()
	ih1, im1 := images.stats()

	profile := &EngineProfile{
		Width:       canvas.W,
		Height:      canvas.H,
		Supersample: report.Supersample,
		Workers:     report.Workers,
		Tiles:       report.Tiles,
		Modules:     m.Size,
		TotalMillis: durationMillis(report.Total),
		AllocBytes:  after.TotalAlloc - before.TotalAlloc,
		Allocations: after.Mallocs - before.Mallocs,
		CacheHits:   (mh1 - mh0) + (ih1 - ih0),
		CacheMisses: (mm1 - mm0) + (im1 - im0),
		Warnings:    report.Warnings,
		Stages:      make([]EngineStage, 0, len(report.Stages)),
	}
	for _, stage := range report.Stages {
		profile.Stages = append(profile.Stages, EngineStage{
			Name:   stage.Name,
			Millis: durationMillis(stage.Duration),
		})
	}
	return profile, nil
}

func durationMillis(d time.Duration) float64 {
	return float64(d.Microseconds()) / 1000
}

// EngineStageNames è l'ordine stabile della pipeline QR.
var EngineStageNames = []string{
	"background", "pattern", "modules", "mask", "eyes", "logo", "frame", "finish",
}

// EnginePipelineSpec esporta la pipeline QR in forma serializzabile.
func EnginePipelineSpec() engine.PipelineSpec {
	spec := engine.PipelineSpec{Version: 1}
	for _, name := range EngineStageNames {
		spec.Stages = append(spec.Stages, engine.StageSpec{Name: name, Kind: "qr"})
	}
	return spec
}
