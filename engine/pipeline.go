package engine

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// Context accompagna l'esecuzione di una pipeline. Gli stage possono
// scambiarsi dati tramite Values senza conoscersi tra loro.
type Context struct {
	Width       int
	Height      int
	Supersample int
	Values      map[string]any

	// Services contiene dipendenze condivise (cache, decoder, font). È
	// separato da Values perché sopravvive tra rendering diversi e non
	// viene serializzato nei report.
	Services map[string]any

	// Ctx permette di annullare un rendering di anteprima. Gli stage
	// controllano Err() nei cicli lunghi.
	Ctx context.Context

	mu       sync.Mutex
	warnings []string
}

func (c *Context) Set(key string, value any) {
	if c.Values == nil {
		c.Values = make(map[string]any)
	}
	c.Values[key] = value
}

func (c *Context) Value(key string) (any, bool) {
	if c == nil || c.Values == nil {
		return nil, false
	}
	v, ok := c.Values[key]
	return v, ok
}

// Provide registra un servizio condiviso, sostituendo quello esistente.
func (c *Context) Provide(name string, service any) {
	if c == nil || name == "" {
		return
	}
	c.mu.Lock()
	if c.Services == nil {
		c.Services = make(map[string]any)
	}
	c.Services[name] = service
	c.mu.Unlock()
}

// Service restituisce un servizio registrato con Provide.
func (c *Context) Service(name string) (any, bool) {
	if c == nil {
		return nil, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.Services[name]
	return v, ok
}

// Err restituisce l'errore di annullamento, se presente.
func (c *Context) Err() error {
	if c == nil || c.Ctx == nil {
		return nil
	}
	return c.Ctx.Err()
}

// Canceled indica se il rendering è stato annullato.
func (c *Context) Canceled() bool {
	return c != nil && c.Err() != nil
}

// Warn registra un problema non fatale (logo illeggibile, maschera
// ignorata, risorsa limitata). È sicuro chiamarlo da più worker.
func (c *Context) Warn(format string, args ...any) {
	if c == nil {
		return
	}
	c.mu.Lock()
	c.warnings = append(c.warnings, fmt.Sprintf(format, args...))
	c.mu.Unlock()
}

// Warnings restituisce una copia dei warning raccolti.
func (c *Context) Warnings() []string {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.warnings))
	copy(out, c.warnings)
	return out
}

// Stage è un passo della pipeline. Name viene usato nei report e nei test.
type Stage interface {
	Name() string
	Draw(*Canvas, *Context) error
}

// StageFunc adatta una funzione a uno Stage.
type StageFunc struct {
	StageName string
	Fn        func(*Canvas, *Context) error
}

func (s StageFunc) Name() string { return s.StageName }

func (s StageFunc) Draw(c *Canvas, ctx *Context) error {
	if s.Fn == nil {
		return nil
	}
	return s.Fn(c, ctx)
}

// StageReport contiene il tempo di esecuzione di un singolo stage.
type StageReport struct {
	Name     string
	Duration time.Duration
}

// Report descrive un rendering: dimensioni richieste, supersampling,
// tempi per stage, warning non fatali e tempo totale.
type Report struct {
	Width       int
	Height      int
	Supersample int
	Tiles       int
	Workers     int
	Stages      []StageReport
	Warnings    []string
	Total       time.Duration
}

// Stage restituisce la durata dello stage con il nome indicato.
func (r Report) Stage(name string) (time.Duration, bool) {
	for _, s := range r.Stages {
		if s.Name == name {
			return s.Duration, true
		}
	}
	return 0, false
}

// Pipeline è una sequenza ordinata e riutilizzabile di stage. Una pipeline
// non possiede il canvas: può essere eseguita su canvas di dimensioni diverse.
type Pipeline struct {
	stages []Stage
}

func NewPipeline(stages ...Stage) *Pipeline {
	p := &Pipeline{}
	for _, s := range stages {
		p.Add(s)
	}
	return p
}

func (p *Pipeline) Add(s Stage) {
	if s != nil {
		p.stages = append(p.stages, s)
	}
}

func (p *Pipeline) Stages() []Stage {
	out := make([]Stage, len(p.stages))
	copy(out, p.stages)
	return out
}

// Render esegue gli stage in ordine sul canvas fornito.
func (p *Pipeline) Render(c *Canvas, ctx *Context) (Report, error) {
	if p == nil {
		return Report{}, errors.New("engine: pipeline nil")
	}
	if c == nil {
		return Report{}, errors.New("engine: canvas nil")
	}
	if ctx == nil {
		ctx = &Context{}
	}
	if ctx.Width == 0 {
		ctx.Width = c.W
	}
	if ctx.Height == 0 {
		ctx.Height = c.H
	}

	rep := Report{Width: ctx.Width, Height: ctx.Height, Supersample: ctx.Supersample}
	startAll := time.Now()
	for _, s := range p.stages {
		if err := ctx.Err(); err != nil {
			rep.Total = time.Since(startAll)
			rep.Warnings = ctx.Warnings()
			return rep, err
		}
		start := time.Now()
		err := runStage(s, c, ctx)
		dur := time.Since(start)
		rep.Stages = append(rep.Stages, StageReport{Name: s.Name(), Duration: dur})
		if err != nil {
			rep.Total = time.Since(startAll)
			rep.Warnings = ctx.Warnings()
			return rep, fmt.Errorf("engine: stage %q: %w", s.Name(), err)
		}
	}
	rep.Total = time.Since(startAll)
	rep.Warnings = ctx.Warnings()
	return rep, nil
}

// runStage isola un panic in uno stage: l'app non deve chiudersi per un
// errore di rendering.
func runStage(s Stage, c *Canvas, ctx *Context) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return s.Draw(c, ctx)
}

// Renderer gestisce il ciclo di vita di un rendering: alloca il canvas
// supersampled, esegue la pipeline e riduce il risultato alla dimensione
// richiesta. La pipeline resta indipendente dalla risoluzione.
type Renderer struct {
	Width       int
	Height      int
	Supersample int
	Pipeline    *Pipeline
}

func NewRenderer(width, height int, p *Pipeline) *Renderer {
	return &Renderer{Width: width, Height: height, Supersample: 1, Pipeline: p}
}

func (r *Renderer) Render(ctx *Context) (*Canvas, Report, error) {
	if r == nil || r.Pipeline == nil {
		return nil, Report{}, errors.New("engine: renderer senza pipeline")
	}
	if r.Width < 1 || r.Height < 1 {
		return nil, Report{}, errors.New("engine: dimensioni non valide")
	}
	startAll := time.Now()
	ss := r.Supersample
	if ss < 1 {
		ss = 1
	}
	w, h := r.Width, r.Height
	if err := ValidateSize(w*ss, h*ss); err != nil {
		return nil, Report{}, err
	}
	c := NewCanvas(w*ss, h*ss)
	if ctx == nil {
		ctx = &Context{}
	}
	if ctx.Ctx == nil {
		ctx.Ctx = context.Background()
	}
	ctx.Width, ctx.Height = w*ss, h*ss
	ctx.Supersample = ss

	rep, err := r.Pipeline.Render(c, ctx)
	rep.Width, rep.Height, rep.Supersample = w, h, ss
	if err != nil {
		rep.Total = time.Since(startAll)
		return nil, rep, err
	}
	if ss > 1 {
		c = c.Resize(w, h)
	}
	rep.Total = time.Since(startAll)
	return c, rep, nil
}
