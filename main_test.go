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
		{north, neili, 1326, 1378, "1288", "區間"},
		{north, zhongli, 1326, 1374, "1288", "區間"},
		{zhongli, neili, 1388, 1391, "1048", "區間快"},
		{north, hsinchu, 1358, 1362, "1847", "區間"},
		{hsinchu, neili, 1370, 1422, "1298", "區間"},
		{north, neili, 1376, 1422, "1298", "區間"},
	}
	got := search(legs, north, neili, 1320, 5)
	if len(got) != 2 || len(got[0]) != 1 || len(got[1]) != 1 {
		t.Fatal(got)
	}
}

func TestUsefulExpressTransfer(t *testing.T) {
	legs := []leg{
		{north, neili, 0, 55, "1", "區間"},
		{north, "湖口", 0, 15, "1", "區間"},
		{"湖口", neili, 20, 49, "2", "區間快"},
		{north, "楊梅", 0, 32, "1", "區間"},
		{"楊梅", neili, 37, 49, "2", "區間快"},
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
	legs := append(sample(north, neili, 0), leg{north, neili, 40, 50, "x", "區間快"})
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
		fmt.Fprint(w, `{"TrainTimetables":[{"TrainInfo":{"TrainNo":"101","TrainTypeName":{"Zh_tw":"區間"}},"StopTimes":[{"StopSequence":2,"StationName":{"Zh_tw":"內壢"},"ArrivalTime":"00:40"},{"StopSequence":1,"StationName":{"Zh_tw":"北新竹"},"DepartureTime":"23:48"}]}]}`)
	}))
	defer mock.Close()
	source := &tdx{base: mock.URL, id: "test", secret: "test", client: mock.Client()}
	now := time.Now()
	for range 2 {
		rows, err := source.daily(t.Context(), now)
		if err != nil || len(rows) != 1 || rows[0].Arrival != 1480 {
			t.Fatal(rows, err)
		}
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
	}{{"/", 200, "竹壢快線"}, {"/health", 200, "ok"}, {path + "0", 400, "invalid"}, {path + "5&rev=1", 200, `"x":"內壢"`}} {
		w := httptest.NewRecorder()
		server{demo: true}.ServeHTTP(w, httptest.NewRequest("GET", tc.url, nil))
		if w.Code != tc.code || !strings.Contains(w.Body.String(), tc.body) {
			t.Fatal(tc.url, w.Code)
		}
	}
}
