// loadgen sends GET requests to one URL from C workers for a duration,
// over keep-alive connections, and prints a JSON summary.
package main

import (
	"encoding/json"
	"flag"
	"io"
	"net/http"
	"os"
	"sort"
	"sync"
	"time"
)

func main() {
	url := flag.String("url", "", "URL to load")
	conns := flag.Int("c", 50, "concurrent connections")
	dur := flag.Duration("d", 30*time.Second, "duration")
	want := flag.String("body", "", "expected body, after trimming a final newline")
	flag.Parse()

	tr := &http.Transport{MaxIdleConns: *conns, MaxIdleConnsPerHost: *conns, MaxConnsPerHost: *conns}
	client := &http.Client{Transport: tr, Timeout: 10 * time.Second}
	deadline := time.Now().Add(*dur)

	type result struct {
		lat       []time.Duration
		ok, wrong int
		errs      int
	}
	results := make([]result, *conns)
	var wg sync.WaitGroup
	start := time.Now()
	for i := range *conns {
		wg.Add(1)
		go func(r *result) {
			defer wg.Done()
			for time.Now().Before(deadline) {
				t0 := time.Now()
				resp, err := client.Get(*url)
				if err != nil {
					r.errs++
					continue
				}
				b, _ := io.ReadAll(resp.Body)
				resp.Body.Close()
				r.lat = append(r.lat, time.Since(t0))
				s := string(b)
				if len(s) > 0 && s[len(s)-1] == '\n' {
					s = s[:len(s)-1]
				}
				if resp.StatusCode == 200 && (*want == "" || s == *want) {
					r.ok++
				} else {
					r.wrong++
				}
			}
		}(&results[i])
	}
	wg.Wait()
	elapsed := time.Since(start)

	var all []time.Duration
	ok, wrong, errs := 0, 0, 0
	var sum time.Duration
	for _, r := range results {
		all = append(all, r.lat...)
		ok += r.ok
		wrong += r.wrong
		errs += r.errs
	}
	for _, l := range all {
		sum += l
	}
	sort.Slice(all, func(i, j int) bool { return all[i] < all[j] })
	pct := func(p float64) float64 {
		if len(all) == 0 {
			return 0
		}
		return float64(all[int(p*float64(len(all)-1))].Microseconds()) / 1000
	}
	mean := 0.0
	if len(all) > 0 {
		mean = float64(sum.Microseconds()) / float64(len(all)) / 1000
	}
	_ = json.NewEncoder(os.Stdout).Encode(map[string]any{
		"requests": len(all), "ok": ok, "wrong": wrong, "errors": errs,
		"seconds": elapsed.Seconds(), "rps": float64(len(all)) / elapsed.Seconds(),
		"mean_ms": mean, "p50_ms": pct(0.50), "p99_ms": pct(0.99), "max_ms": pct(1),
	})
}
