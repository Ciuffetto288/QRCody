package engine

import "sync"

// BlendFunc fonde un canale di base e uno sovrapposto, entrambi in 0..1.
type BlendFunc func(base, top float32) float32

var (
	blendMu      sync.RWMutex
	customBlends = map[string]BlendFunc{}
)

// RegisterBlend aggiunge o sostituisce una modalità di fusione. Il nome è
// usato da texture, effetti e futuri layer; i nomi sconosciuti continuano a
// comportarsi come "over".
func RegisterBlend(name string, fn BlendFunc) {
	if name == "" || fn == nil {
		return
	}
	blendMu.Lock()
	customBlends[name] = fn
	blendMu.Unlock()
}

// BlendNames restituisce le modalità personalizzate registrate.
func BlendNames() []string {
	blendMu.RLock()
	defer blendMu.RUnlock()
	out := make([]string, 0, len(customBlends))
	for name := range customBlends {
		out = append(out, name)
	}
	return out
}

func lookupBlend(name string) BlendFunc {
	blendMu.RLock()
	defer blendMu.RUnlock()
	return customBlends[name]
}

// BlendRegistered indica se una modalità personalizzata è disponibile.
func BlendRegistered(name string) bool {
	return lookupBlend(name) != nil
}
