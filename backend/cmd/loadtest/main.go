package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/Viinuthaa/seenly/backend/internal/loadtest"
)

func main() {
	url := flag.String("url", "", "tracking pixel address to request")
	duration := flag.Duration("duration", 10*time.Second, "measurement time")
	warmup := flag.Duration("warmup", 2*time.Second, "warm up time that is not measured")
	concurrency := flag.Int("concurrency", 32, "number of parallel clients")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	res, err := loadtest.Run(ctx, loadtest.Config{
		URL:         *url,
		Duration:    *duration,
		Warmup:      *warmup,
		Concurrency: *concurrency,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "loadtest:", err)
		os.Exit(2)
	}

	ms := func(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }
	fmt.Printf("target       %s\n", *url)
	fmt.Printf("clients      %d for %s (after %s warm up)\n", *concurrency, res.Elapsed.Round(time.Millisecond), *warmup)
	fmt.Printf("requests     %d (%d errors)\n", res.Requests, res.Errors)
	fmt.Printf("throughput   %.0f requests per second\n", res.Throughput)
	fmt.Printf("latency ms   p50 %.2f   p95 %.2f   p99 %.2f   max %.2f\n", ms(res.P50), ms(res.P95), ms(res.P99), ms(res.Max))
	if res.Errors > 0 {
		os.Exit(1)
	}
}
