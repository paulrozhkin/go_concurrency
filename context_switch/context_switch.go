package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"runtime"
	"runtime/trace"
	"time"

	"go_concurrency/internal/metrics"
)

var stopCh = make(chan struct{})

//go:noinline
func dummy() {
	// Невстраиваемая функция — создаёт предсказуемую синхронную safe point.
}

func tightLoop(useYield bool, useDummy bool, stop <-chan struct{}) {
	// Тут будет Starvation, если asyncpreemptoff=1 и GOMAXPROCS 1
	cnt := 0
	for {
		// work
		cnt++
		if useYield {
			if cnt%10000 == 0 {
				metrics.IncYield()
				runtime.Gosched()
			}
		}
		if useDummy {
			dummy()
		}
		metrics.IncIteration()
	}
}

func main() {
	yield := flag.Bool("yield", false, "insert runtime.Gosched() inside tight loop")
	withDummy := flag.Bool("dummy", false, "call dummy() to add explicit safe points")
	traceFile := flag.String("trace", "", "path to write runtime trace (optional)")
	duration := flag.Duration("d", 5*time.Second, "how long to run the demo")
	skipGoStats := flag.Bool("s", false, "skip goroutine statistic")
	goMaxProcess := flag.Int64("p", 1, "GO MAX PROCS")
	flag.Parse()

	fmt.Printf("yield=%v\n", *yield)
	fmt.Printf("dummy=%v\n", *yield)
	fmt.Printf("traceFile=%s\n", *traceFile)
	fmt.Printf("skipGoStats=%v\n", *skipGoStats)
	fmt.Printf("goMaxProcess=%d\n", *goMaxProcess)

	// Один logical processor — показывает контекстные переключения.
	runtime.GOMAXPROCS(int(*goMaxProcess))

	if *traceFile != "" {
		f, err := os.Create(*traceFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to create trace file: %v\n", err)
			os.Exit(1)
		}
		defer f.Close()
		fmt.Printf("trace file created: %s\n", f.Name())
		if err := trace.Start(f); err != nil {
			fmt.Fprintf(os.Stderr, "failed to start trace: %v\n", err)
			os.Exit(1)
		}
		defer trace.Stop()
	}

	// Контекст для авто-коллектора
	ctx, cancel := context.WithTimeout(context.Background(), *duration)
	defer cancel()

	// Запускаем автосборщик: каждые 200ms, храним до 100 snapshot'ов, печатаем summary
	metrics.StartAutoCollector(ctx, 200*time.Millisecond, *skipGoStats, func(s metrics.Snapshot) {
		fmt.Println(metrics.Summary(s))
	})

	// Стартуем N tight loop горутины
	// воркеры (больше, чем P, или равномерно)
	go tightLoop(*yield, *withDummy, stopCh)
	go tightLoop(*yield, *withDummy, stopCh)

	// Ждём завершения
	<-ctx.Done()
	close(stopCh)

	// Финальный снимок
	final := metrics.TakeSnapshot(*skipGoStats)
	fmt.Println("=== FINAL SNAPSHOT ===")
	fmt.Println(metrics.Summary(final))
	os.Exit(0)
}
