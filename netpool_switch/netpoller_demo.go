package main

import (
	"context"
	"flag"
	"fmt"
	"net"
	"os"
	"runtime"
	"runtime/trace"
	"sync/atomic"
	"time"
)

var (
	activeHandlers int64
	totalAccepted  int64
	totalServed    int64
)

func handleConn(ctx context.Context, conn net.Conn) {
	atomic.AddInt64(&activeHandlers, 1)
	defer func() {
		atomic.AddInt64(&activeHandlers, -1)
		conn.Close()
	}()

	// Симулируем блокировку на чтение: ждем, пока клиент не отправит что-то
	buf := make([]byte, 64)
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	n, err := conn.Read(buf) // сюда уходит в park до readiness
	if err != nil {
		return
	}
	// небольшой процессинг
	time.Sleep(50 * time.Millisecond)
	_, _ = conn.Write([]byte(fmt.Sprintf("echo: %s", string(buf[:n]))))
	atomic.AddInt64(&totalServed, 1)
}

func startServer(ctx context.Context, addr string) error {
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	fmt.Printf("Server listening on %s\n", addr)
	go func() {
		<-ctx.Done()
		l.Close()
	}()
	for {
		conn, err := l.Accept()
		if err != nil {
			select {
			case <-ctx.Done():
				return nil
			default:
			}
			continue
		}
		atomic.AddInt64(&totalAccepted, 1)
		go handleConn(ctx, conn)
	}
}

func startClients(addr string, concurrency int, duration time.Duration) {
	for i := 0; i < concurrency; i++ {
		go func(id int) {
			deadline := time.Now().Add(duration)
			for time.Now().Before(deadline) {
				conn, err := net.Dial("tcp", addr)
				if err != nil {
					time.Sleep(10 * time.Millisecond)
					continue
				}
				// Пишем и читаем
				msg := fmt.Sprintf("client-%d %d", id, time.Now().UnixNano())
				_, _ = conn.Write([]byte(msg))
				buf := make([]byte, 128)
				conn.SetReadDeadline(time.Now().Add(1 * time.Second))
				_, _ = conn.Read(buf) // тоже блокирует на I/O
				conn.Close()
				// короткая пауза
				time.Sleep(5 * time.Millisecond)
			}
		}(i)
	}
}

func printStats(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			fmt.Printf("[stats] handlers= %d accepted=%d served=%d goroutines=%d\n",
				atomic.LoadInt64(&activeHandlers),
				atomic.LoadInt64(&totalAccepted),
				atomic.LoadInt64(&totalServed),
				runtime.NumGoroutine())
		case <-ctx.Done():
			return
		}
	}
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8081", "listen address")
	clients := flag.Int("c", 50, "number of concurrent clients")
	duration := flag.Duration("d", 10*time.Second, "duration")
	traceFile := flag.String("trace", "", "trace output file")
	flag.Parse()

	runtime.GOMAXPROCS(runtime.NumCPU())

	var tf *osFile
	if *traceFile != "" {
		f, err := os.Create(*traceFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "trace create error: %v\n", err)
			os.Exit(1)
		}
		tf = &osFile{f}
		if err := trace.Start(f); err != nil {
			fmt.Fprintf(os.Stderr, "trace start error: %v\n", err)
			os.Exit(1)
		}
		defer trace.Stop()
	}

	ctx, cancel := context.WithTimeout(context.Background(), *duration)
	defer cancel()

	go printStats(ctx, 500*time.Millisecond)
	go startClients(*addr, *clients, *duration)

	if err := startServer(ctx, *addr); err != nil {
		fmt.Fprintf(os.Stderr, "server error: %v\n", err)
	}

	if tf != nil {
		fmt.Printf("trace written to %s\n", (*tf).Name())
	}
}

// helper to expose Name()
type osFile struct {
	*os.File
}
