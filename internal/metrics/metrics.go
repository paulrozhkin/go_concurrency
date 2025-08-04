package metrics

import (
	"bytes"
	"context"
	"fmt"
	"runtime"
	"runtime/pprof"
	"strings"
	"sync/atomic"
	"time"
)

// Snapshot содержит собранные данные.
type Snapshot struct {
	Timestamp         time.Time
	NumGoroutine      int
	GoroutineProfiles map[string]int // из pprof
	Iterations        uint64         // собственный throughput
	Yields            uint64         // explicit Gosched
	// preemption count не вытягиваем автоматически; включаем GODEBUG=schedtrace и смотрим вручную
}

// internal state
var (
	iters  uint64
	yields uint64
)

// IncIteration увеличивает собственный счётчик итераций.
func IncIteration() {
	atomic.AddUint64(&iters, 1)
}

// IncYield увеличивает счётчик явных уступок.
func IncYield() {
	atomic.AddUint64(&yields, 1)
}

// GoroutineStateCounts парсит профиль goroutine и возвращает map[state]=count.
func GoroutineStateCounts() map[string]int {
	var buf bytes.Buffer
	if err := pprof.Lookup("goroutine").WriteTo(&buf, 2); err != nil {
		return nil
	}
	out := buf.String()
	counts := map[string]int{}
	blocks := strings.Split(out, "\n\n")
	for _, block := range blocks {
		if block == "" {
			continue
		}
		lines := strings.Split(block, "\n")
		if len(lines) == 0 {
			continue
		}
		header := lines[0]
		state := "unknown"
		if i := strings.Index(header, "["); i != -1 {
			if j := strings.Index(header[i:], "]"); j != -1 {
				state = header[i+1 : i+j]
			}
		}
		counts[state]++
	}
	return counts
}

// TakeSnapshot собирает текущие данные.
func TakeSnapshot(skipGoStats bool) Snapshot {
	var profiles map[string]int
	if !skipGoStats {
		profiles = GoroutineStateCounts()
	}

	it := atomic.LoadUint64(&iters)
	yd := atomic.LoadUint64(&yields)

	return Snapshot{
		Timestamp:         time.Now(),
		NumGoroutine:      runtime.NumGoroutine(),
		GoroutineProfiles: profiles,
		Iterations:        it,
		Yields:            yd,
	}
}

// Summary текстовое представление.
func Summary(s Snapshot) string {
	var b strings.Builder
	fmt.Fprintf(&b, "=== Snapshot @ %s ===\n", s.Timestamp.Format("15:04:05"))
	fmt.Fprintf(&b, "Goroutines total: %d\n", s.NumGoroutine)
	fmt.Fprintf(&b, "Iterations: %d, Yields: %d\n", s.Iterations, s.Yields)
	if len(s.GoroutineProfiles) > 0 {
		fmt.Fprintf(&b, "Live goroutine profile:\n")
		for state, cnt := range s.GoroutineProfiles {
			fmt.Fprintf(&b, "  %s=%d ", state, cnt)
		}
		fmt.Fprint(&b, "\n")
	}
	//fmt.Fprintln(&b, "NOTE: preemptions count must be observed via `GODEBUG=schedtrace=...` output or `go tool trace`.")
	return b.String()
}

// StartAutoCollector запускает сбор snapshot’ов и вызывает callback.
func StartAutoCollector(ctx context.Context, interval time.Duration, skipGoStats bool, callback func(Snapshot)) {
	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				snap := TakeSnapshot(skipGoStats)
				if callback != nil {
					callback(snap)
				}
			}
		}
	}()
}
