package engine

import (
	"errors"
	"fmt"
)

// PipelineSpec è la descrizione serializzabile di una pipeline. I nomi e
// l'ordine sono stabili; i parametri specifici restano nello StageSpec e
// vengono risolti dall'applicazione tramite una StageResolver.
type PipelineSpec struct {
	Version int         `json:"version"`
	Stages  []StageSpec `json:"stages"`
}

// StageSpec descrive un singolo stage.
type StageSpec struct {
	Name string         `json:"name"`
	Kind string         `json:"kind,omitempty"`
	Args map[string]any `json:"args,omitempty"`
}

// StageResolver costruisce uno Stage da una specifica. Permette di
// ricostruire una pipeline salvata senza che il motore conosca il dominio QR.
type StageResolver func(spec StageSpec) (Stage, error)

// Spec esporta la pipeline corrente.
func (p *Pipeline) Spec() PipelineSpec {
	spec := PipelineSpec{Version: 1}
	if p == nil {
		return spec
	}
	for _, s := range p.stages {
		spec.Stages = append(spec.Stages, StageSpec{Name: s.Name()})
	}
	return spec
}

// Validate controlla che la specifica sia eseguibile e senza duplicati.
func (s PipelineSpec) Validate() error {
	if s.Version != 0 && s.Version != 1 {
		return fmt.Errorf("engine: versione pipeline non supportata: %d", s.Version)
	}
	if len(s.Stages) == 0 {
		return errors.New("engine: pipeline senza stage")
	}
	seen := make(map[string]bool, len(s.Stages))
	for i, st := range s.Stages {
		if st.Name == "" {
			return fmt.Errorf("engine: stage %d senza nome", i)
		}
		if seen[st.Name] {
			return fmt.Errorf("engine: stage duplicato %q", st.Name)
		}
		seen[st.Name] = true
	}
	return nil
}

// BuildPipeline ricostruisce una pipeline usando il resolver fornito.
func BuildPipeline(spec PipelineSpec, resolve StageResolver) (*Pipeline, error) {
	if err := spec.Validate(); err != nil {
		return nil, err
	}
	if resolve == nil {
		return nil, errors.New("engine: resolver nil")
	}
	p := &Pipeline{}
	for _, st := range spec.Stages {
		stage, err := resolve(st)
		if err != nil {
			return nil, fmt.Errorf("engine: stage %q: %w", st.Name, err)
		}
		if stage == nil {
			return nil, fmt.Errorf("engine: stage %q non risolto", st.Name)
		}
		if stage.Name() != st.Name {
			return nil, fmt.Errorf("engine: stage %q risolto come %q", st.Name, stage.Name())
		}
		p.Add(stage)
	}
	return p, nil
}
