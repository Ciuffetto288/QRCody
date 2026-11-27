package qr

import (
	"encoding/json"
	"testing"
)

// FuzzDecodeImageData verifica che dati arbitrari (logo, maschera, texture)
// non facciano panicare il decoder: devono produrre un errore controllato.
func FuzzDecodeImageData(f *testing.F) {
	f.Add("")
	f.Add("data:image/png;base64,AAAA")
	f.Add("not-an-image")
	f.Add("data:image/jpeg;base64,/9j/4AAQSkZJRg==")
	f.Fuzz(func(t *testing.T, data string) {
		img, err := decodeImageData(data)
		if err == nil && img == nil {
			t.Fatal("decodifica senza errore e senza immagine")
		}
	})
}

// FuzzStyleJSON verifica che uno stile arbitrario venga normalizzato senza
// panic e che i campi restino nei limiti previsti.
func FuzzStyleJSON(f *testing.F) {
	f.Add([]byte(`{}`))
	f.Add([]byte(`{"moduleShape":"dot","gradient":{"enabled":true,"type":"conic"}}`))
	f.Add([]byte(`{"pixel":{"enabled":true,"overrides":[{"x":1,"y":2,"shape":"dot"}]}}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		var st Style
		if err := json.Unmarshal(data, &st); err != nil {
			return
		}
		st.Normalize()
		if st.QuietZone < 0 || st.QuietZone > 12 {
			t.Fatalf("quiet zone fuori scala: %d", st.QuietZone)
		}
		if st.Gradient.Repeat < 1 || st.Gradient.Repeat > 16 {
			t.Fatalf("ripetizioni gradiente fuori scala: %v", st.Gradient.Repeat)
		}
		if st.Logo.Scale < 0.05 || st.Logo.Scale > 0.35 {
			t.Fatalf("scala logo fuori scala: %v", st.Logo.Scale)
		}
	})
}
