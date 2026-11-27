package qr

import (
	"testing"
	"time"
)

// TestEngineBudget blocca regressioni evidenti di prestazioni e memoria.
// Le soglie sono volutamente larghe: servono a intercettare un ritorno al
// percorso sequenziale o un'allocazione fuori scala, non a misurare il
// singolo millisecondo (per quello ci sono i benchmark).
func TestEngineBudget(t *testing.T) {
	if testing.Short() {
		t.Skip("budget disattivato in -short")
	}
	st := creativeTestStyle()
	start := time.Now()
	profile, err := AnalyzeEngine("https://qrcody.ciuffetto.dev/budget", st, 1024)
	if err != nil {
		t.Fatal(err)
	}
	elapsed := time.Since(start)
	if profile.TotalMillis <= 0 {
		t.Fatalf("report senza tempi: %+v", profile)
	}
	if elapsed > 5*time.Second {
		t.Fatalf("rendering 1024 px troppo lento: %v", elapsed)
	}
	// 512 MB è un tetto di sicurezza: un canvas 1024² float pesa 16 MB e
	// anche con tiling e supersampling non si deve avvicinare al limite.
	if profile.AllocBytes > 512<<20 {
		t.Fatalf("allocazioni eccessive: %.1f MB", float64(profile.AllocBytes)/(1<<20))
	}
	if profile.Workers < 1 || profile.Tiles < 1 {
		t.Fatalf("report motore incompleto: %+v", profile)
	}
}

// TestEngineNoLeakAcrossRenders verifica che rendering ripetuti non facciano
// crescere in modo monotono la memoria del processo.
func TestEngineNoLeakAcrossRenders(t *testing.T) {
	if testing.Short() {
		t.Skip("test memoria disattivato in -short")
	}
	st := creativeTestStyle()
	for i := 0; i < 3; i++ {
		if _, _, err := RenderCanvas("https://qrcody.ciuffetto.dev/leak", st, 256); err != nil {
			t.Fatal(err)
		}
	}
	first, err := AnalyzeEngine("https://qrcody.ciuffetto.dev/leak", st, 256)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if _, _, err := RenderCanvas("https://qrcody.ciuffetto.dev/leak", st, 256); err != nil {
			t.Fatal(err)
		}
	}
	second, err := AnalyzeEngine("https://qrcody.ciuffetto.dev/leak", st, 256)
	if err != nil {
		t.Fatal(err)
	}
	// La cache rende il secondo giro più economico; tolleriamo comunque
	// un margine per il rumore del garbage collector.
	if second.AllocBytes > first.AllocBytes*2+64<<20 {
		t.Fatalf("allocazioni cresciute tra rendering: %d -> %d", first.AllocBytes, second.AllocBytes)
	}
}
