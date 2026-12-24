package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestLiveCacheAndFallback(t *testing.T) {
	now := time.Date(2026, 12, 24, 8, 0, 0, 0, taipei)
	var calls atomic.Int32
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/basic/v3/Rail/TRA/TrainLiveBoard" || r.Header.Get("Authorization") != "Bearer test" {
			t.Error("unexpected request")
		}
		if calls.Add(1) > 1 {
			w.WriteHeader(503)
			return
		}
		fmt.Fprint(w, `{"SrcUpdateTime":"2026-12-24T07:59:30+08:00","TrainLiveBoards":[{"TrainNo":"1","DelayTime":0},{"TrainNo":"2","DelayTime":10},{"TrainNo":"3"},{"TrainNo":"4","DelayTime":3,"UpdateTime":"2026-12-24T07:00:00+08:00"}]}`)
	}))
	defer mock.Close()
	source := &tdx{base: mock.URL, id: "test", secret: "test", token: "test", expiry: time.Now().Add(time.Hour), client: mock.Client()}
	for _, offset := range []int{0, 59} {
		b := source.live(t.Context(), now.Add(time.Duration(offset)*time.Second))
		if d, ok := b.delays["1"]; !ok || d != 0 || b.delays["2"] != 10 || len(b.delays) != 2 || b.updated != "07:59:30" {
			t.Fatal(b)
		}
	}
	for _, offset := range []int{60, 100} {
		b := source.live(t.Context(), now.Add(time.Duration(offset)*time.Second))
		if b.delays != nil || b.updated != "" {
			t.Fatal(b)
		}
	}
	if calls.Load() != 2 {
		t.Fatal(calls.Load())
	}
}
