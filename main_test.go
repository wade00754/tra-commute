package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestBothDirections(t *testing.T) {
	for _, tc := range []struct{ a, b, x, y string }{{north, neili, hsinchu, zhongli}, {neili, north, taoyuan, hsinchu}} {
		p := search(sample(tc.a, tc.b, 480), tc.a, tc.b, 480, 5)
		var arrivals []int
		for _, r := range p {
			arrivals = append(arrivals, r.last().Arrival)
		}
		if !slices.Equal(arrivals, []int{532, 548, 566, 603}) || p[0][0].To != tc.x || p[0][1].To != tc.y || p[1][0].To != beihu {
			t.Fatal(p)
		}
	}
}

func TestSkipNeedlessTransfers(t *testing.T) {
	legs := []leg{
		{From: north, To: neili, Departure: 1326, Arrival: 1378, Number: "1288", Kind: "區間"},
		{From: north, To: zhongli, Departure: 1326, Arrival: 1374, Number: "1288", Kind: "區間"},
		{From: zhongli, To: neili, Departure: 1388, Arrival: 1391, Number: "1048", Kind: "區間快"},
		{From: north, To: hsinchu, Departure: 1358, Arrival: 1362, Number: "1847", Kind: "區間"},
		{From: hsinchu, To: neili, Departure: 1370, Arrival: 1422, Number: "1298", Kind: "區間"},
		{From: north, To: neili, Departure: 1376, Arrival: 1422, Number: "1298", Kind: "區間"},
	}
	got := search(legs, north, neili, 1320, 5)
	if len(got) != 2 || len(got[0]) != 1 || len(got[1]) != 1 {
		t.Fatal(got)
	}
}

func TestUsefulExpressTransfer(t *testing.T) {
	legs := []leg{
		{From: north, To: neili, Departure: 0, Arrival: 55, Number: "1", Kind: "區間"},
		{From: north, To: "湖口", Departure: 0, Arrival: 15, Number: "1", Kind: "區間"},
		{From: "湖口", To: neili, Departure: 20, Arrival: 49, Number: "2", Kind: "區間快"},
		{From: north, To: "楊梅", Departure: 0, Arrival: 32, Number: "1", Kind: "區間"},
		{From: "楊梅", To: neili, Departure: 37, Arrival: 49, Number: "2", Kind: "區間快"},
	}
	got := search(legs, north, neili, 0, 5)
	if len(got) != 2 || len(got[0]) != 2 || got[0].last().Arrival != 49 || len(got[1]) != 1 {
		t.Fatal(got)
	}
	if got := search(legs, north, neili, 0, 6); len(got) != 1 || len(got[0]) != 1 {
		t.Fatal(got)
	}
}

func TestShortKind(t *testing.T) {
	for raw, want := range map[string]string{
		"自強(推拉式自強號且無自行車車廂)":     "自強",
		"自強(3000)(EMU3000 型電車)": "新自強",
		"新自強":                   "新自強", "區間快": "區間快", "自強(普悠瑪)": "普悠瑪",
	} {
		if got := shortKind(raw); got != want {
			t.Errorf("%s: got %s, want %s", raw, got, want)
		}
	}
}
func TestGap(t *testing.T) {
	for gap, want := range map[int]int{6: 52, 7: 68, 8: 86} {
		if got := search(sample(north, neili, 0), north, neili, 0, gap)[0].last().Arrival; got != want {
			t.Fatal(gap, got)
		}
	}
}
func TestOvertake(t *testing.T) {
	legs := append(sample(north, neili, 0), leg{From: north, To: neili, Departure: 40, Arrival: 50, Number: "x", Kind: "區間快"})
	if search(legs, north, neili, 0, 5)[0][0].Number != "x" {
		t.Fatal("missed express")
	}
}
func TestTDXMidnightAndCache(t *testing.T) {
	var calls atomic.Int32
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method == "POST" && r.FormValue("grant_type") == "client_credentials" {
			fmt.Fprint(w, `{"access_token":"test","expires_in":3600}`)
			return
		}
		if r.Header.Get("Authorization") != "Bearer test" {
			w.WriteHeader(401)
			return
		}
		fmt.Fprint(w, `{"TrainTimetables":[{"TrainInfo":{"TrainNo":"101","TrainTypeName":{"Zh_tw":"區間"}},"StopTimes":[{"StopSequence":4,"StationName":{"Zh_tw":"基隆"},"ArrivalTime":"01:40"},{"StopSequence":1,"StationName":{"Zh_tw":"苗栗"},"DepartureTime":"23:10"},{"StopSequence":3,"StationName":{"Zh_tw":"內壢"},"ArrivalTime":"00:40"},{"StopSequence":2,"StationName":{"Zh_tw":"北新竹"},"DepartureTime":"23:48"}]}]}`)
	}))
	defer mock.Close()
	dir := t.TempDir()
	source := &tdx{cacheDir: dir, base: mock.URL, id: "test", secret: "test", client: mock.Client()}
	now := time.Now()
	for range 2 {
		rows, err := source.daily(t.Context(), now)
		if err != nil || len(rows) != 1 || rows[0].Arrival != 1480 || rows[0].Origin != "苗栗" || rows[0].Terminal != "基隆" {
			t.Fatal(rows, err)
		}
	}
	restarted := &tdx{cacheDir: dir}
	if rows, err := restarted.daily(t.Context(), now); err != nil || len(rows) != 1 || rows[0].Arrival != 1480 {
		t.Fatal(rows, err)
	}
	if calls.Load() != 2 {
		t.Fatal(calls.Load())
	}
}
func TestHTTP(t *testing.T) {
	path := "/api?date=" + time.Now().In(taipei).Format(time.DateOnly) + "&time=08:00&gap="
	for _, tc := range []struct {
		url  string
		code int
		body string
	}{{"/", 200, "竹壢快線"}, {"/", 200, "/favicon.svg"}, {"/favicon.svg", 200, "<svg"}, {"/health", 200, "ok"}, {path + "0", 400, "invalid"}, {path + "5&rev=1", 200, `"x":"內壢"`}} {
		w := httptest.NewRecorder()
		server{demo: true}.ServeHTTP(w, httptest.NewRequest("GET", tc.url, nil))
		if w.Code != tc.code || !strings.Contains(w.Body.String(), tc.body) {
			t.Fatal(tc.url, w.Code)
		}
	}
}

func TestEarlyBoarding(t *testing.T) {
	for _, tc := range []struct{ from, to, previous string }{{north, neili, hsinchu}, {neili, north, taoyuan}} {
		const start = 1430
		legs := sample(tc.from, tc.to, start)
		routes := search(legs, tc.from, tc.to, start, 5)
		later := leg{From: tc.from, To: tc.previous, Departure: start + 15, Arrival: start + 21, Number: "late", Kind: "區間"}
		legs = append([]leg{later}, legs...)
		got := earlyBoarding(legs, routes, tc.from, start, 5)
		if len(got) != 1 || len(got[0]) != 2 || got[0][0] != later || got[0][1].From != tc.previous || got[0][1].Number != "D8" || got[0].last().Arrival != start+86 {
			t.Fatal(got)
		}
		if got := earlyBoarding(legs, routes, tc.from, start, 6); len(got) != 1 || got[0][0].Number != "D1" {
			t.Fatal(got)
		}
		if got := earlyBoarding(legs, routes, tc.from, start+16, 5); len(got) != 0 {
			t.Fatal(got)
		}
		if got := earlyBoarding(legs, routes, tc.from, start, 17); len(got) != 0 {
			t.Fatal(got)
		}
	}
}
