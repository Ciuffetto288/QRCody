// Package applang tiene la lingua scelta dall'interfaccia per i testi nativi
// che non passano dal DOM (dialoghi di sistema, filtri dei file).
package applang

import (
	"os"
	"strings"
	"sync"
)

var (
	mu      sync.RWMutex
	current = detect()
)

func detect() string {
	value := strings.ToLower(strings.TrimSpace(os.Getenv("QRCODY_LANG")))
	if strings.HasPrefix(value, "it") {
		return "it"
	}
	return "en"
}

// Set imposta la lingua corrente. Qualsiasi valore diverso da "it" usa l'inglese.
func Set(code string) {
	mu.Lock()
	defer mu.Unlock()
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(code)), "it") {
		current = "it"
		return
	}
	current = "en"
}

// Current restituisce la lingua corrente.
func Current() string {
	mu.RLock()
	defer mu.RUnlock()
	return current
}

// T sceglie il testo italiano o inglese in base alla lingua corrente.
func T(it, en string) string {
	if Current() == "it" {
		return it
	}
	return en
}
