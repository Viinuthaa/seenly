package loadtest

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestPercentile(t *testing.T) {
	var sorted []time.Duration
	for i := 1; i <= 100; i++ {
		sorted = append(sorted, time.Duration(i)*time.Millisecond)
	}
	cases := map[float64]time.Duration{
		0:   1 * time.Millisecond,
		50:  50 * time.Millisecond,
		95:  95 * time.Millisecond,
		99:  99 * time.Millisecond,
		100: 100 * time.Millisecond,
	}
	for p, want := range cases {
		if got := Percentile(sorted, p); got != want {
			t.Errorf("p%v: got %v, want %v", p, got, want)
		}
	}
	if Percentile(nil, 95) != 0 {
		t.Error("percentile of nothing should be zero")
	}
	if got := Percentile([]time.Duration{7 * time.Millisecond}, 99); got != 7*time.Millisecond {
		t.Errorf("single sample: got %v", got)
	}
}

func gifServer(hits *atomic.Int64) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "image/gif")
		w.Write([]byte("GIF89a"))
	}))
}

func TestRunMeasuresRequestsAndLatency(t *testing.T) {
	var hits atomic.Int64
	srv := gifServer(&hits)
	defer srv.Close()

	res, err := Run(context.Background(), Config{URL: srv.URL, Duration: 300 * time.Millisecond, Warmup: 50 * time.Millisecond, Concurrency: 4})
	if err != nil {
		t.Fatal(err)
	}
	if res.Requests == 0 || res.Errors != 0 {
		t.Fatalf("requests %d errors %d", res.Requests, res.Errors)
	}
	if res.Throughput <= 0 || res.P50 <= 0 || res.P95 < res.P50 || res.P99 < res.P95 || res.Max < res.P99 {
		t.Fatalf("unexpected result %+v", res)
	}
	if int64(res.Requests) > hits.Load() {
		t.Fatalf("counted %d requests but the server saw %d", res.Requests, hits.Load())
	}
}

func TestRunCountsBadResponsesAsErrors(t *testing.T) {
	failing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer failing.Close()
	res, err := Run(context.Background(), Config{URL: failing.URL, Duration: 150 * time.Millisecond, Concurrency: 2})
	if err != nil {
		t.Fatal(err)
	}
	if res.Requests == 0 || res.Errors != res.Requests {
		t.Fatalf("requests %d errors %d", res.Requests, res.Errors)
	}

	notGIF := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
	}))
	defer notGIF.Close()
	res, _ = Run(context.Background(), Config{URL: notGIF.URL, Duration: 100 * time.Millisecond, Concurrency: 1})
	if res.Errors == 0 || res.Errors != res.Requests {
		t.Fatalf("wrong content type was not counted: %+v", res)
	}
}

func TestRunRejectsBadConfig(t *testing.T) {
	for name, cfg := range map[string]Config{
		"no url":           {Duration: time.Second, Concurrency: 1},
		"no concurrency":   {URL: "http://x", Duration: time.Second},
		"no duration":      {URL: "http://x", Concurrency: 1},
		"negative workers": {URL: "http://x", Duration: time.Second, Concurrency: -1},
	} {
		if _, err := Run(context.Background(), cfg); err == nil {
			t.Errorf("%s: config was accepted", name)
		}
	}
}

func TestRunStopsWhenContextIsCancelled(t *testing.T) {
	var hits atomic.Int64
	srv := gifServer(&hits)
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	started := time.Now()
	if _, err := Run(ctx, Config{URL: srv.URL, Duration: 10 * time.Second, Concurrency: 2}); err != nil {
		t.Fatal(err)
	}
	if time.Since(started) > 3*time.Second {
		t.Fatal("run ignored the cancelled context")
	}
}
