package qr

import (
	"testing"
)

func TestGradientTypesSample(t *testing.T) {
	base := Gradient{
		Enabled: true,
		Angle:   0,
		Stops: []GradientStop{
			{Offset: 0, Color: "#000000"},
			{Offset: 1, Color: "#FFFFFF"},
		},
	}
	cases := []struct {
		typ string
		rep float64
	}{
		{"linear", 1},
		{"radial", 1},
		{"conic", 1},
		{"repeating-linear", 3},
		{"repeating-radial", 3},
	}
	seen := map[[3]uint8]bool{}
	for _, tc := range cases {
		g := base
		g.Type = tc.typ
		g.Repeat = tc.rep
		s := newGradientSampler(g)
		if len(s.lut) == 0 {
			t.Fatalf("%s: LUT non costruita", tc.typ)
		}
		// I campioni ai due estremi devono restare neri e bianchi per i
		// gradienti non ripetuti.
		r0, _, _ := s.at(0.02, 0.5)
		r1, _, _ := s.at(0.98, 0.5)
		if tc.typ == "linear" && !(r0 < 30 && r1 > 225) {
			t.Fatalf("lineare inatteso: %d -> %d", r0, r1)
		}
		seen[[3]uint8{r0, r1, 0}] = true
	}
	if len(seen) < 3 {
		t.Fatalf("i tipi di gradiente producono lo stesso campione: %v", seen)
	}
}

func TestGradientSamplerDeterministic(t *testing.T) {
	g := Gradient{Enabled: true, Type: "conic", Angle: 35, Stops: []GradientStop{
		{Offset: 0, Color: "#123456"},
		{Offset: 0.5, Color: "#ABCDEF"},
		{Offset: 1, Color: "#654321"},
	}}
	a := newGradientSampler(g)
	b := newGradientSampler(g)
	for i := 0; i < 100; i++ {
		u := float64(i%10) / 10
		v := float64(i/10) / 10
		r1, g1, b1 := a.at(u, v)
		r2, g2, b2 := b.at(u, v)
		if r1 != r2 || g1 != g2 || b1 != b2 {
			t.Fatalf("campione %d non deterministico", i)
		}
	}
}

func TestGradientNormalizeTypes(t *testing.T) {
	st := DefaultStyle()
	st.Gradient.Type = "conic"
	st.Gradient.Repeat = 4
	st.Normalize()
	if st.Gradient.Type != "conic" || st.Gradient.Repeat != 4 {
		t.Fatalf("tipo/ripetizioni persi: %+v", st.Gradient)
	}
	st.Gradient.Type = "boh"
	st.Normalize()
	if st.Gradient.Type != "linear" {
		t.Fatalf("tipo sconosciuto non normalizzato: %s", st.Gradient.Type)
	}
}
