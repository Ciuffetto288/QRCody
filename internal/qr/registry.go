package qr

import (
	"image"
	"sync"

	"github.com/Ciuffetto288/QRCody/engine"
)

// Le registrazioni permettono di estendere il motore senza modificare gli
// switch del renderer. I nomi sconosciuti continuano a usare i default.

// ShapeFactory costruisce una SDF normalizzata per un modulo.
type ShapeFactory func(gap, radius float64) func(u, v float64) float64

// TextureFactory produce colore e alpha di una texture in un punto.
type TextureFactory func(t Texture, img image.Image, gx, gy float64, base [3]float32) (r, g, b, a float32)

// EffectShader modifica il colore di un modulo dopo la sua SDF. Riceve la
// distanza normalizzata, le coordinate locali e i parametri dell'effetto.
type EffectShader func(e *creativeEngine, col [3]float32, dist, u, v float64, eff Effect) [3]float32

var (
	registryMu       sync.RWMutex
	customShapes     = map[string]ShapeFactory{}
	customTextures   = map[string]TextureFactory{}
	customEffectHook = map[string]EffectShader{}
)

// RegisterShape aggiunge o sostituisce una forma modulo.
func RegisterShape(name string, fn ShapeFactory) {
	if name == "" || fn == nil {
		return
	}
	registryMu.Lock()
	customShapes[name] = fn
	registryMu.Unlock()
}

// RegisterTexture aggiunge o sostituisce una texture.
func RegisterTexture(name string, fn TextureFactory) {
	if name == "" || fn == nil {
		return
	}
	registryMu.Lock()
	customTextures[name] = fn
	registryMu.Unlock()
}

// RegisterEffect aggiunge uno shader per un effetto personalizzato. Gli
// effetti che richiedono passate extra (bagliore, ombra) restano nel renderer.
func RegisterEffect(name string, fn EffectShader) {
	if name == "" || fn == nil {
		return
	}
	registryMu.Lock()
	customEffectHook[name] = fn
	registryMu.Unlock()
}

// RegisterBlend espone il registry delle modalità di fusione del motore, così
// una texture personalizzata può usare un blend nuovo senza modificare lo
// switch di default.
func RegisterBlend(name string, fn engine.BlendFunc) {
	engine.RegisterBlend(name, fn)
}

func lookupShape(name string) ShapeFactory {
	registryMu.RLock()
	defer registryMu.RUnlock()
	return customShapes[name]
}

func lookupTexture(name string) TextureFactory {
	registryMu.RLock()
	defer registryMu.RUnlock()
	return customTextures[name]
}

func lookupEffect(name string) EffectShader {
	registryMu.RLock()
	defer registryMu.RUnlock()
	return customEffectHook[name]
}
