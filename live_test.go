package main

import (
	"encoding/json"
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

func TestDelayReplansConnections(t *testing.T) {
	rows := []leg{
		{From: north, To: "竹北", Number: "1138", Departure: 445, Arrival: 449},
		{From: north, To: neili, Number: "1138", Departure: 445, Arrival: 505},
		{From: "竹北", To: neili, Number: "2008", Departure: 461, Arrival: 497},
	}
	for _, tc := range []struct{ first, second, start, rides, arrival int }{
		{0, 0, 445, 2, 497}, {10, 0, 450, 1, 515}, {10, 3, 450, 2, 500}, {0, 10, 445, 1, 505},
	} {
		legs := appendDay(nil, rows, 0, liveBoard{delays: map[string]int{"1138": tc.first, "2008": tc.second}})
		got := search(legs, north, neili, tc.start, 5)
		if len(got) == 0 || len(got[0]) != tc.rides || got[0].last().Arrival != tc.arrival {
			t.Fatal(tc, got)
		}
	}
	if rows[0].Delay != nil || rows[0].Departure != 445 {
		t.Fatal("changed cached timetable")
	}
}

func TestEarlyAndMidnightDelay(t *testing.T) {
	rows := sample(north, neili, 0)
	legs := appendDay(nil, rows, 0, liveBoard{delays: map[string]int{"D1": 15}})
	if len(earlyBoarding(legs, search(legs, north, neili, 0, 5), north, 0, 5)) != 0 {
		t.Fatal("missed feeder retained")
	}
	next := appendDay(nil, rows, 1, liveBoard{delays: map[string]int{"D1": 15}})
	if next[0].Delay != nil || next[0].Departure != 1444 {
		t.Fatal(next[0])
	}
}

func TestScheduleAndLiveHTTP(t *testing.T) {
	now := time.Now().In(taipei)
	today := now.Format(time.DateOnly)
	tomorrow := now.AddDate(0, 0, 1).Format(time.DateOnly)
	rows := []leg{{From: north, To: neili, Departure: 480, Arrival: 520, Number: "42"}}
	source := &tdx{cache: map[string][]leg{today: rows, tomorrow: rows}}
	for _, tc := range []struct {
		day   string
		live  bool
		delay int
	}{
		{tomorrow, false, 0}, {today, true, 0}, {today, true, 7},
	} {
		source.board = liveBoard{}
		if tc.delay > 0 {
			source.board = liveBoard{minute: 481, day: today, updated: "08:01:00", delays: map[string]int{"42": tc.delay}}
			source.retryAt = now.Add(time.Minute)
		}
		w := httptest.NewRecorder()
		server{source: source}.ServeHTTP(w, httptest.NewRequest("GET", "/api?date="+tc.day+"&time=08:00&gap=5", nil))
		var data struct {
			Live    bool
			Updated string
			Routes  []route
		}
		if err := json.Unmarshal(w.Body.Bytes(), &data); err != nil || data.Live != tc.live || len(data.Routes) != 1 || data.Routes[0][0].Departure != 480+tc.delay || (data.Updated != "") != (tc.delay > 0) {
			t.Fatal(w.Body.String())
		}
	}
}

func TestOvernightBoardDoesNotShiftEveningService(t *testing.T) {
	rows := []leg{{Number: "149", originMinute: 18*60 + 13, Departure: 1181, Arrival: 1209}}
	for _, tc := range []struct{ minute, want int }{{5, 1181}, {1120, 1192}, {1193, 1181}} {
		got := appendDay(nil, rows, 0, liveBoard{minute: tc.minute, delays: map[string]int{"149": 11}})
		if got[0].Departure != tc.want || (got[0].Delay != nil) != (tc.want != 1181) {
			t.Fatal(tc, got)
		}
	}
}
