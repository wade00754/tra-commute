package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"
)

//go:embed index.html
var page []byte

//go:embed favicon.svg apple-touch-icon.png icon-192.png icon-512.png site.webmanifest
var assets embed.FS

var taipei = time.FixedZone("Asia/Taipei", 8*3600)

type server struct {
	demo   bool
	source *tdx
}

func (s server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	switch r.URL.Path {
	case "/":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
		return
	case "/favicon.svg", "/apple-touch-icon.png", "/icon-192.png", "/icon-512.png", "/site.webmanifest":
		if r.URL.Path == "/site.webmanifest" {
			w.Header().Set("Content-Type", "application/manifest+json")
		}
		http.ServeFileFS(w, r, assets, r.URL.Path[1:])
		return
	case "/health":
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		fmt.Fprint(w, `{"ok":true}`)
		return
	case "/api":
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
	default:
		http.NotFound(w, r)
		return
	}
	q := r.URL.Query()
	day, err := time.ParseInLocation(time.DateOnly, q.Get("date"), taipei)
	now := time.Now().In(taipei)
	clock, e := time.Parse("15:04", q.Get("time"))
	gap, g := strconv.Atoi(q.Get("gap"))
	if err != nil || e != nil || g != nil || gap < 1 || gap > 30 || !day.AddDate(0, 0, 1).After(now) || day.After(now.AddDate(0, 0, 7)) {
		http.Error(w, "invalid query", 400)
		return
	}
	start := clock.Hour()*60 + clock.Minute()
	a, b := north, neili
	if q.Get("rev") == "1" {
		a, b = b, a
	}
	var legs []leg
	var board liveBoard
	if s.demo {
		legs = sample(a, b, start)
	} else {
		if day.Format(time.DateOnly) == now.Format(time.DateOnly) {
			board = s.source.live(r.Context(), now)
		}
		for i := 0; i <= (start+searchMinutes)/1440; i++ {
			rows, err := s.source.daily(r.Context(), day.AddDate(0, 0, i))
			if err != nil {
				log.Print(err)
				w.WriteHeader(503)
				fmt.Fprint(w, `{"error":"無法取得 TDX 班表，請確認金鑰、API 額度與日期後再試。"}`)
				return
			}
			legs = appendDay(legs, rows, i, board)
		}
	}
	routes := search(legs, a, b, start, gap)
	json.NewEncoder(w).Encode(map[string]any{
		"live": board.day != "", "updated": board.updated,
		"demo": s.demo, "routes": routes,
		"early": earlyBoarding(legs, routes, a, start, gap),
	})
}

func main() {
	source := &tdx{base: "https://tdx.transportdata.tw", client: &http.Client{Timeout: 25 * time.Second}, id: os.Getenv("TDX_CLIENT_ID"), secret: os.Getenv("TDX_CLIENT_SECRET")}
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "healthcheck":
			resp, err := (&http.Client{Timeout: 3 * time.Second}).Get("http://127.0.0.1:8080/health")
			if err != nil || resp.StatusCode != 200 {
				os.Exit(1)
			}
			resp.Body.Close()
		case "check-tdx":
			rows, err := source.daily(context.Background(), time.Now().In(taipei))
			if err != nil {
				log.Fatal(err)
			}
			fmt.Println(len(rows), "筆可搭乘路段")
		default:
			log.Fatal("unknown command")
		}
		return
	}
	source.cacheDir = os.Getenv("TDX_CACHE_DIR")
	srv := http.Server{Addr: ":8080", Handler: server{os.Getenv("DEMO") == "1", source}, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
