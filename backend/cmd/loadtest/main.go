// Command loadtest drives a running TOPAMIZ API with a realistic request
// mix and reports throughput and latency per endpoint. It is for staging
// or local runs against a disposable database — never production.
//
//	go run ./cmd/loadtest -base http://localhost:18080 -c 50 -d 60s
//	go run ./cmd/loadtest -base ... -users 40 -verify-dsn postgres://.../topamiz_smoke   # adds signed-in reads and writes
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"os"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type op struct {
	name   string
	weight int
	auth   bool
	run    func(c *vuser) (*http.Request, error)
}

type vuser struct {
	token string
	rnd   *rand.Rand
}

type stat struct {
	mu        sync.Mutex
	latencies []time.Duration
	errors    map[int]int
}

func main() {
	base := flag.String("base", "http://localhost:18080", "API base URL")
	conc := flag.Int("c", 20, "concurrent virtual users")
	dur := flag.Duration("d", 30*time.Second, "test duration")
	users := flag.Int("users", 0, "accounts to register for signed-in traffic (0: anonymous only)")
	verifyDSN := flag.String("verify-dsn", "", "scratch database DSN to mark load-test accounts verified (needed for writes)")
	writes := flag.Bool("writes", true, "include listing creation when signed in")
	flag.Parse()
	if strings.Contains(*base, "onrender.com") || strings.Contains(*base, "topamiz.uz") {
		fmt.Fprintln(os.Stderr, "refusing to load-test a production host")
		os.Exit(2)
	}
	hc := &http.Client{Timeout: 30 * time.Second, Transport: &http.Transport{MaxIdleConnsPerHost: *conc * 2}}
	ctx := context.Background()

	ids := sampleIDs(hc, *base)
	if len(ids) == 0 {
		fmt.Fprintln(os.Stderr, "no listings found: seed the database first")
		os.Exit(1)
	}
	tokens := register(ctx, hc, *base, *users, *verifyDSN)
	words := []string{"telefon", "hamyon", "kalit", "pasport", "sumka", "noutbuk", "iphone", "soat", "ko'zoynak", "mushuk"}
	get := func(path string) func(*vuser) (*http.Request, error) {
		return func(*vuser) (*http.Request, error) { return http.NewRequest("GET", *base+path, nil) }
	}
	ops := []op{
		{"GET /listings (feed)", 30, false, func(u *vuser) (*http.Request, error) {
			kind := []string{"lost", "found"}[u.rnd.IntN(2)]
			return http.NewRequest("GET", fmt.Sprintf("%s/api/v1/listings?kind=%s&page=%d", *base, kind, 1+u.rnd.IntN(3)), nil)
		}},
		{"GET /listings (filter)", 10, false, func(u *vuser) (*http.Request, error) {
			return http.NewRequest("GET", fmt.Sprintf("%s/api/v1/listings?kind=lost&region=tashkent-city&category=phones&page=1", *base), nil)
		}},
		{"GET /listings?q= (search)", 15, false, func(u *vuser) (*http.Request, error) {
			return http.NewRequest("GET", *base+"/api/v1/listings?q="+words[u.rnd.IntN(len(words))], nil)
		}},
		{"GET /listings/{id}", 25, false, func(u *vuser) (*http.Request, error) {
			return http.NewRequest("GET", *base+"/api/v1/listings/"+ids[u.rnd.IntN(len(ids))], nil)
		}},
		{"GET /categories", 5, false, get("/api/v1/categories")},
		{"GET /listings/stats/regions", 3, false, get("/api/v1/listings/stats/regions")},
	}
	if len(tokens) > 0 {
		ops = append(ops,
			op{"GET /me", 4, true, get("/api/v1/me")},
			op{"GET /me/notifications/unread-count", 4, true, get("/api/v1/me/notifications/unread-count")},
			op{"GET /me/listings", 2, true, get("/api/v1/me/listings")},
		)
		if *writes && *verifyDSN != "" {
			ops = append(ops, op{"POST /listings", 2, true, func(u *vuser) (*http.Request, error) {
				b, _ := json.Marshal(map[string]any{
					"kind": "lost", "title": "Yuklama testi " + words[u.rnd.IntN(len(words))], "description": "Metro bekatida yo'qotdim, qora rangli.",
					"category": "phones", "region": "tashkent-city", "place": "Chilonzor", "occurred_on": time.Now().Format("2006-01-02"),
					"private_details": "IMEI 35693803564" + fmt.Sprint(1000+u.rnd.IntN(8999)),
				})
				r, err := http.NewRequest("POST", *base+"/api/v1/listings", bytes.NewReader(b))
				if r != nil {
					r.Header.Set("Content-Type", "application/json")
				}
				return r, err
			}})
		}
	}
	total := 0
	for _, o := range ops {
		total += o.weight
	}
	stats := map[string]*stat{}
	for _, o := range ops {
		stats[o.name] = &stat{errors: map[int]int{}}
	}

	fmt.Printf("load test: %d virtual users, %s, %d sample listings, %d accounts\n", *conc, *dur, len(ids), len(tokens))
	deadline := time.Now().Add(*dur)
	var done atomic.Int64
	var wg sync.WaitGroup
	start := time.Now()
	for i := range *conc {
		wg.Add(1)
		go func() {
			defer wg.Done()
			u := &vuser{rnd: rand.New(rand.NewPCG(uint64(i), uint64(time.Now().UnixNano())))}
			if len(tokens) > 0 {
				u.token = tokens[i%len(tokens)]
			}
			for time.Now().Before(deadline) {
				o := pick(ops, total, u.rnd)
				if o.auth && u.token == "" {
					continue
				}
				req, err := o.run(u)
				if err != nil {
					panic(err)
				}
				if o.auth {
					req.Header.Set("Authorization", "Bearer "+u.token)
				}
				req.Header.Set("Origin", *base)
				t0 := time.Now()
				res, err := hc.Do(req)
				lat := time.Since(t0)
				code := 0
				if err == nil {
					_, _ = io.Copy(io.Discard, res.Body)
					res.Body.Close()
					code = res.StatusCode
				}
				st := stats[o.name]
				st.mu.Lock()
				st.latencies = append(st.latencies, lat)
				if code < 200 || code >= 300 {
					st.errors[code]++
				}
				st.mu.Unlock()
				done.Add(1)
			}
		}()
	}
	wg.Wait()
	elapsed := time.Since(start)
	report(stats, done.Load(), elapsed)
}

func pick(ops []op, total int, r *rand.Rand) op {
	n := r.IntN(total)
	for _, o := range ops {
		if n -= o.weight; n < 0 {
			return o
		}
	}
	return ops[0]
}

func sampleIDs(hc *http.Client, base string) []string {
	var ids []string
	for _, kind := range []string{"lost", "found"} {
		for page := 1; page <= 5; page++ {
			res, err := hc.Get(fmt.Sprintf("%s/api/v1/listings?kind=%s&page=%d", base, kind, page))
			if err != nil {
				continue
			}
			var body struct {
				Items []struct {
					ID string `json:"id"`
				} `json:"items"`
			}
			_ = json.NewDecoder(res.Body).Decode(&body)
			res.Body.Close()
			for _, it := range body.Items {
				ids = append(ids, it.ID)
			}
		}
	}
	return ids
}

func register(ctx context.Context, hc *http.Client, base string, n int, verifyDSN string) []string {
	run := time.Now().Unix()
	var tokens, emails []string
	for i := range n {
		email := fmt.Sprintf("loadtest-%d-%d@example.test", run, i)
		b, _ := json.Marshal(map[string]string{"email": email, "password": "LoadTest2026x", "full_name": fmt.Sprintf("Yuklama Test %d", i)})
		req, _ := http.NewRequest("POST", base+"/api/v1/auth/register", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", base)
		res, err := hc.Do(req)
		if err != nil {
			fmt.Fprintln(os.Stderr, "register:", err)
			continue
		}
		var body struct {
			AccessToken string `json:"access_token"`
		}
		_ = json.NewDecoder(res.Body).Decode(&body)
		res.Body.Close()
		if body.AccessToken == "" {
			fmt.Fprintln(os.Stderr, "register: status", res.StatusCode)
			continue
		}
		tokens = append(tokens, body.AccessToken)
		emails = append(emails, email)
	}
	if verifyDSN != "" && len(emails) > 0 {
		pool, err := pgxpool.New(ctx, verifyDSN)
		if err == nil {
			_, err = pool.Exec(ctx, "UPDATE users SET email_verified_at = now() WHERE email = ANY($1) AND email LIKE 'loadtest-%@example.test'", emails)
			pool.Close()
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "verify:", err)
		}
	}
	return tokens
}

func report(stats map[string]*stat, total int64, elapsed time.Duration) {
	names := make([]string, 0, len(stats))
	for n := range stats {
		names = append(names, n)
	}
	sort.Strings(names)
	var all []time.Duration
	errs := 0
	fmt.Printf("\n%-36s %8s %8s %8s %8s %8s %8s  %s\n", "endpoint", "count", "rps", "p50", "p95", "p99", "max", "non-2xx")
	for _, n := range names {
		s := stats[n]
		if len(s.latencies) == 0 {
			continue
		}
		slices.Sort(s.latencies)
		all = append(all, s.latencies...)
		e := 0
		for _, c := range s.errors {
			e += c
		}
		errs += e
		fmt.Printf("%-36s %8d %8.1f %8s %8s %8s %8s  %v\n", n, len(s.latencies), float64(len(s.latencies))/elapsed.Seconds(),
			pct(s.latencies, 50), pct(s.latencies, 95), pct(s.latencies, 99), s.latencies[len(s.latencies)-1].Round(time.Millisecond), s.errors)
	}
	slices.Sort(all)
	fmt.Printf("%-36s %8d %8.1f %8s %8s %8s %8s  %d (%.2f%%)\n", "TOTAL", total, float64(total)/elapsed.Seconds(),
		pct(all, 50), pct(all, 95), pct(all, 99), all[len(all)-1].Round(time.Millisecond), errs, 100*float64(errs)/float64(max(total, 1)))
}

func pct(s []time.Duration, p int) string {
	if len(s) == 0 {
		return "-"
	}
	i := (len(s) * p) / 100
	if i >= len(s) {
		i = len(s) - 1
	}
	return s[i].Round(100 * time.Microsecond).String()
}
