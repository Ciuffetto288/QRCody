package engine

import (
	"errors"
	"math"
	"testing"
)

func TestPipelineSpecRoundTrip(t *testing.T) {
	var order []string
	stage := func(name string) Stage {
		return StageFunc{StageName: name, Fn: func(*Canvas, *Context) error {
			order = append(order, name)
			return nil
		}}
	}
	p := NewPipeline(stage("a"), stage("b"), stage("c"))
	spec := p.Spec()
	if err := spec.Validate(); err != nil {
		t.Fatal(err)
	}
	if len(spec.Stages) != 3 || spec.Stages[1].Name != "b" {
		t.Fatalf("spec inattesa: %+v", spec)
	}

	known := map[string]Stage{"a": stage("a"), "b": stage("b"), "c": stage("c")}
	rebuilt, err := BuildPipeline(spec, func(s StageSpec) (Stage, error) {
		st, ok := known[s.Name]
		if !ok {
			return nil, errors.New("sconosciuto")
		}
		return st, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rebuilt.Render(NewCanvas(2, 2), &Context{}); err != nil {
		t.Fatal(err)
	}
	if len(order) != 3 || order[0] != "a" || order[2] != "c" {
		t.Fatalf("ordine ricostruito: %v", order)
	}
}

func TestPipelineSpecValidation(t *testing.T) {
	cases := []PipelineSpec{
		{},
		{Version: 9, Stages: []StageSpec{{Name: "a"}}},
		{Version: 1, Stages: []StageSpec{{Name: ""}}},
		{Version: 1, Stages: []StageSpec{{Name: "a"}, {Name: "a"}}},
	}
	for i, c := range cases {
		if err := c.Validate(); err == nil {
			t.Fatalf("caso %d doveva essere invalido: %+v", i, c)
		}
	}
	if _, err := BuildPipeline(PipelineSpec{Version: 1, Stages: []StageSpec{{Name: "a"}}}, nil); err == nil {
		t.Fatal("resolver nil doveva fallire")
	}
	if _, err := BuildPipeline(PipelineSpec{Version: 1, Stages: []StageSpec{{Name: "a"}}}, func(StageSpec) (Stage, error) {
		return nil, nil
	}); err == nil {
		t.Fatal("resolver che restituisce nil doveva fallire")
	}
	if _, err := BuildPipeline(PipelineSpec{Version: 1, Stages: []StageSpec{{Name: "a"}}}, func(StageSpec) (Stage, error) {
		return StageFunc{StageName: "b"}, nil
	}); err == nil {
		t.Fatal("nome diverso doveva fallire")
	}
}

func TestContextServices(t *testing.T) {
	ctx := &Context{}
	if _, ok := ctx.Service("decoder"); ok {
		t.Fatal("servizio non registrato")
	}
	ctx.Provide("decoder", 42)
	ctx.Provide("", 1)
	v, ok := ctx.Service("decoder")
	if !ok || v.(int) != 42 {
		t.Fatalf("servizio mancante: %v %v", v, ok)
	}
	ctx.Provide("decoder", 43)
	if v, _ := ctx.Service("decoder"); v.(int) != 43 {
		t.Fatalf("sostituzione fallita: %v", v)
	}
}

func TestTypedStage(t *testing.T) {
	type payload struct{ Name string }
	var got string
	stage := TypedStage[payload]{
		StageName: "typed",
		Key:       "payload",
		Fn: func(p payload, c *Canvas, ctx *Context) error {
			got = p.Name
			return nil
		},
	}
	ctx := &Context{}
	ctx.Set("payload", payload{Name: "ok"})
	if err := stage.Draw(NewCanvas(1, 1), ctx); err != nil {
		t.Fatal(err)
	}
	if got != "ok" {
		t.Fatalf("valore non passato: %q", got)
	}
	ctx.Set("payload", 123)
	if err := stage.Draw(NewCanvas(1, 1), ctx); err == nil {
		t.Fatal("tipo errato doveva fallire")
	}
	// Chiave assente: lo stage riceve il valore zero e può decidere.
	got = ""
	if err := stage.Draw(NewCanvas(1, 1), &Context{}); err != nil {
		t.Fatal(err)
	}
	if got != "" {
		t.Fatalf("valore zero atteso, ottenuto %q", got)
	}
}

func TestBlendRegistry(t *testing.T) {
	if BlendRegistered("custom-test") {
		t.Fatal("blend già registrato")
	}
	RegisterBlend("custom-test", func(base, top float32) float32 {
		return (base + top) / 2
	})
	if !BlendRegistered("custom-test") {
		t.Fatal("blend non registrato")
	}
	if got := BlendChannel("custom-test", 0.2, 0.8); math.Abs(float64(got)-0.5) > 0.001 {
		t.Fatalf("blend personalizzato: %v", got)
	}
	// Un nome sconosciuto resta "over".
	if got := BlendChannel("sconosciuto", 0.2, 0.8); got != 0.8 {
		t.Fatalf("fallback inatteso: %v", got)
	}
}
