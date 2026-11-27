package engine

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// ParallelFor esegue fn(0..n-1) usando al massimo workers goroutine.
// L'ordine di completamento non è garantito, ma ogni indice viene eseguito
// esattamente una volta. Con workers <= 1 il ciclo resta sequenziale.
// Un panic in un worker viene propagato al chiamante dopo l'attesa, così la
// pipeline può trasformarlo in errore invece di chiudere l'app.
func ParallelFor(workers, n int, fn func(i int)) {
	if n <= 0 || fn == nil {
		return
	}
	if workers <= 1 || n == 1 {
		for i := 0; i < n; i++ {
			fn(i)
		}
		return
	}
	if workers > n {
		workers = n
	}
	var next atomic.Int64
	var wg sync.WaitGroup
	var panicMu sync.Mutex
	var panicVal any
	recoverWorker := func() {
		if r := recover(); r != nil {
			panicMu.Lock()
			if panicVal == nil {
				panicVal = r
			}
			panicMu.Unlock()
		}
	}
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			defer recoverWorker()
			for {
				i := int(next.Add(1)) - 1
				if i >= n {
					return
				}
				fn(i)
			}
		}()
	}
	wg.Wait()
	if panicVal != nil {
		panic(fmt.Sprintf("engine: panic in ParallelFor: %v", panicVal))
	}
}
