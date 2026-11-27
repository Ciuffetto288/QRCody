package qr

import (
	"crypto/sha256"
	"image"
	"sync"
)

// matrixCache evita di ricodificare lo stesso payload a ogni anteprima.
// Matrix è immutabile dopo Encode, quindi può essere condivisa.
type matrixCache struct {
	mu      sync.Mutex
	entries map[string]*Matrix
	order   []string
	limit   int
	hits    int64
	misses  int64
}

var matrices = &matrixCache{entries: map[string]*Matrix{}, limit: 128}

func (c *matrixCache) get(key string) (*Matrix, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	m, ok := c.entries[key]
	if ok {
		c.hits++
	}
	return m, ok
}

func (c *matrixCache) put(key string, m *Matrix) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.entries[key]; exists {
		return
	}
	c.entries[key] = m
	c.order = append(c.order, key)
	for len(c.order) > c.limit {
		old := c.order[0]
		c.order = c.order[1:]
		delete(c.entries, old)
	}
}

func (c *matrixCache) stats() (hits, misses int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.hits, c.misses
}

// imageCache conserva i dati decodificati di logo, texture e maschere.
// Il limite è per numero di immagini e per pixel complessivi.
type imageCache struct {
	mu      sync.Mutex
	entries map[[32]byte]*cachedImage
	order   [][32]byte
	pixels  int
	limit   int
	maxPix  int
	hits    int64
	misses  int64
}

type cachedImage struct {
	img    image.Image
	pixels int
}

var images = &imageCache{
	entries: map[[32]byte]*cachedImage{},
	limit:   24,
	maxPix:  60_000_000,
}

func (c *imageCache) get(key [32]byte) (image.Image, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[key]
	if ok {
		c.hits++
		return e.img, true
	}
	c.misses++
	return nil, false
}

func (c *imageCache) stats() (hits, misses int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.hits, c.misses
}

func (c *imageCache) put(key [32]byte, img image.Image) {
	b := img.Bounds()
	pixels := b.Dx() * b.Dy()
	if pixels <= 0 || pixels > c.maxPix {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.entries[key]; exists {
		return
	}
	c.entries[key] = &cachedImage{img: img, pixels: pixels}
	c.order = append(c.order, key)
	c.pixels += pixels
	for len(c.order) > c.limit || c.pixels > c.maxPix {
		old := c.order[0]
		c.order = c.order[1:]
		if e, ok := c.entries[old]; ok {
			c.pixels -= e.pixels
			delete(c.entries, old)
		}
		if len(c.order) == 0 {
			break
		}
	}
}

func imageKey(raw string) [32]byte {
	return sha256.Sum256([]byte(raw))
}
