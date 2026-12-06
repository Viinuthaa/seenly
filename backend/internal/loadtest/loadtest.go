package loadtest

import (
	"context"
	"errors"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

type Config struct {
	URL         string
	Duration    time.Duration
	Warmup      time.Duration
	Concurrency int
	Client      *http.Client
}

type Result struct {
	Requests   int
	Errors     int
	Elapsed    time.Duration
	Throughput float64
	P50        time.Duration
	P95        time.Duration
	P99        time.Duration
	Max        time.Duration
}

func Percentile(sorted []time.Duration, p float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	if p <= 0 {
		return sorted[0]
	}
	if p >= 100 {
		return sorted[len(sorted)-1]
	}
	rank := int(float64(len(sorted))*p/100 + 0.5)
	if rank < 1 {
		rank = 1
	}
	if rank > len(sorted) {
		rank = len(sorted)
	}
	return sorted[rank-1]
}

func Run(ctx context.Context, cfg Config) (Result, error) {
	if cfg.URL == "" {
		return Result{}, errors.New("url is required")
	}
	if cfg.Concurrency < 1 {
		return Result{}, errors.New("concurrency must be at least 1")
	}
	if cfg.Duration <= 0 {
		return Result{}, errors.New("duration must be positive")
	}
	client := cfg.Client
	if client == nil {
		client = &http.Client{
			Timeout: 10 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        cfg.Concurrency,
				MaxIdleConnsPerHost: cfg.Concurrency,
			},
		}
	}

	if cfg.Warmup > 0 {
		phase(ctx, client, cfg.URL, cfg.Concurrency, cfg.Warmup)
	}

	started := time.Now()
	latencies, errs := phase(ctx, client, cfg.URL, cfg.Concurrency, cfg.Duration)
	elapsed := time.Since(started)

	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
	total := len(latencies) + errs
	result := Result{
		Requests: total,
		Errors:   errs,
		Elapsed:  elapsed,
		P50:      Percentile(latencies, 50),
		P95:      Percentile(latencies, 95),
		P99:      Percentile(latencies, 99),
		Max:      Percentile(latencies, 100),
	}
	if elapsed > 0 {
		result.Throughput = float64(total) / elapsed.Seconds()
	}
	return result, nil
}

func phase(ctx context.Context, client *http.Client, url string, concurrency int, duration time.Duration) ([]time.Duration, int) {
	deadline := time.Now().Add(duration)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var all []time.Duration
	var errCount int

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			local := make([]time.Duration, 0, 1024)
			localErrors := 0
			for time.Now().Before(deadline) && ctx.Err() == nil {
				start := time.Now()
				if err := fetch(ctx, client, url); err != nil {
					localErrors++
					continue
				}
				local = append(local, time.Since(start))
			}
			mu.Lock()
			all = append(all, local...)
			errCount += localErrors
			mu.Unlock()
		}()
	}
	wg.Wait()
	return all, errCount
}

func fetch(ctx context.Context, client *http.Client, url string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if _, err := io.Copy(io.Discard, resp.Body); err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return errors.New("unexpected status " + resp.Status)
	}
	if !strings.HasPrefix(resp.Header.Get("Content-Type"), "image/gif") {
		return errors.New("response is not a gif")
	}
	return nil
}
