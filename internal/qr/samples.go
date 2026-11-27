package qr

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"sync"
	"time"
)

// CameraSample è l'immagine degradata di un profilo, pronta per l'anteprima.
type CameraSample struct {
	Profile    string `json:"profile"`
	Label      string `json:"label"`
	Category   string `json:"category"`
	Essential  bool   `json:"essential"`
	Difficulty int    `json:"difficulty"`
	OK         bool   `json:"ok"`
	Attempt    string `json:"attempt"`
	Error      string `json:"error,omitempty"`
	DataURL    string `json:"dataUrl"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	Millis     int64  `json:"millis"`
}

// CameraSamples genera, per ogni profilo, l'immagine che la fotocamera
// simulata vede realmente. È utile per capire perché un codice fallisce.
func CameraSamples(payload string, style Style, px int) ([]CameraSample, error) {
	st := style
	st.Normalize()
	m, err := Encode(payload, st.ECC)
	if err != nil {
		return nil, err
	}
	need := (m.Size + 2*st.QuietZone) * 8
	if px < need {
		px = need
	}
	if px < 320 {
		px = 320
	}
	if px > 1200 {
		px = 1200
	}
	_, data, err := RenderPNG(payload, st, px)
	if err != nil {
		return nil, err
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("immagine non valida: %w", err)
	}
	src := flattenWhite(img)
	samples := make([]CameraSample, len(cameraProfiles))
	var wg sync.WaitGroup
	for i, prof := range cameraProfiles {
		wg.Add(1)
		go func(i int, prof CameraProfile) {
			defer wg.Done()
			started := time.Now()
			degraded := degradeImage(src, prof)
			text, attempt, derr := decodeRobust(degraded)
			sample := CameraSample{
				Profile:    prof.Name,
				Label:      prof.Label,
				Category:   prof.Category,
				Essential:  prof.Essential,
				Difficulty: prof.Difficulty,
				Attempt:    attempt,
				Millis:     time.Since(started).Milliseconds(),
			}
			if derr != nil {
				sample.Error = derr.Error()
			} else if text != payload {
				sample.Error = "contenuto decodificato diverso"
			} else {
				sample.OK = true
			}
			preview := degraded
			if preview.Bounds().Dx() > 360 {
				preview = scaleToWidth(preview, 360)
			}
			var buf bytes.Buffer
			if err := png.Encode(&buf, preview); err == nil {
				sample.DataURL = "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
				sample.Width = preview.Bounds().Dx()
				sample.Height = preview.Bounds().Dy()
			}
			samples[i] = sample
		}(i, prof)
	}
	wg.Wait()
	return samples, nil
}
