package engine

import "fmt"

// TypedStage adatta uno stage che lavora su un valore tipizzato salvato nel
// Context. Evita type assertion sparse nel renderer e rende esplicito il
// contratto tra stage che condividono dati (matrice, layout, servizi).
type TypedStage[T any] struct {
	StageName string
	Key       string
	Fn        func(T, *Canvas, *Context) error
}

func (s TypedStage[T]) Name() string { return s.StageName }

func (s TypedStage[T]) Draw(c *Canvas, ctx *Context) error {
	if s.Fn == nil {
		return nil
	}
	var zero T
	if ctx == nil || s.Key == "" {
		return s.Fn(zero, c, ctx)
	}
	raw, ok := ctx.Value(s.Key)
	if !ok {
		return s.Fn(zero, c, ctx)
	}
	value, ok := raw.(T)
	if !ok {
		return fmt.Errorf("engine: valore %q di tipo %T, atteso %T", s.Key, raw, zero)
	}
	return s.Fn(value, c, ctx)
}
