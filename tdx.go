package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

type localized struct{ Zh_tw string }
type trainInfo struct {
	TrainNo       string
	TrainTypeName localized
}
type stop struct {
	StopSequence               json.Number
	StationName                localized
	ArrivalTime, DepartureTime string
}
type timetable struct {
	TrainTimetables []struct {
		trainInfo
		TrainInfo, DailyTrainInfo trainInfo
		StopTimes                 []stop
	}
}

var passenger = regexp.MustCompile("自強|區間|普悠瑪|太魯閣")

func shortKind(kind string) string {
	switch {
	case strings.Contains(kind, "普悠瑪"):
		return "普悠瑪"
	case strings.Contains(kind, "太魯閣"):
		return "太魯閣"
	case strings.Contains(kind, "新自強") || strings.Contains(kind, "自強") && strings.Contains(kind, "3000"):
		return "新自強"
	case strings.Contains(kind, "自強"):
		return "自強"
	}
	return kind
}

func minutes(s string, prev int) (int, error) {
	parts := strings.Split(s, ":")
	if len(parts) < 2 {
		return 0, errors.New("TDX invalid time")
	}
	h, e := strconv.Atoi(parts[0])
	m, f := strconv.Atoi(parts[1])
	if e != nil || f != nil || h < 0 || h > 47 || m < 0 || m > 59 {
		return 0, errors.New("TDX invalid time")
	}
	n := h*60 + m
	if n < prev {
		n += 1440
	}
	return n, nil
}
func parse(data timetable) ([]leg, error) {
	var rows []leg
	for _, row := range data.TrainTimetables {
		info := row.TrainInfo
		if info.TrainNo == "" {
			info = row.DailyTrainInfo
		}
		if info.TrainNo == "" {
			info = row.trainInfo
		}
		kind := info.TrainTypeName.Zh_tw
		if !passenger.MatchString(kind) || len(row.StopTimes) < 2 {
			continue
		}
		kind = shortKind(kind)
		slices.SortStableFunc(row.StopTimes, func(a, b stop) int {
			x, _ := a.StopSequence.Int64()
			y, _ := b.StopSequence.Int64()
			return cmp.Compare(x, y)
		})
		origin := html.EscapeString(row.StopTimes[0].StationName.Zh_tw)
		terminal := html.EscapeString(row.StopTimes[len(row.StopTimes)-1].StationName.Zh_tw)
		prev := 0
		type boarding struct {
			name string
			dep  int
		}
		var earlier []boarding
		originMinute := 0
		for i, s := range row.StopTimes {
			arr, err := minutes(cmp.Or(s.ArrivalTime, s.DepartureTime), prev)
			if err != nil {
				return nil, err
			}
			dep, err := minutes(cmp.Or(s.DepartureTime, s.ArrivalTime), arr)
			if err != nil {
				return nil, err
			}
			if i == 0 {
				originMinute = dep
			}
			prev = dep
			name := s.StationName.Zh_tw
			if !slices.Contains(stations, name) {
				continue
			}
			for _, p := range earlier {
				rows = append(rows, leg{
					From: p.name, To: name, Departure: p.dep, Arrival: arr,
					Number: html.EscapeString(info.TrainNo), Kind: html.EscapeString(kind),
					Origin: origin, Terminal: terminal, originMinute: originMinute,
				})
			}
			earlier = append(earlier, boarding{name, dep})
		}
	}
	if len(rows) == 0 {
		return nil, errors.New("TDX no matching timetable")
	}
	return rows, nil
}

type tdx struct {
	base, id, secret, token string
	client                  *http.Client
	mu                      sync.Mutex
	board                   liveBoard
	retryAt                 time.Time
	expiry                  time.Time
	cache                   map[string][]leg
	cacheDir                string
}

func (t *tdx) fetch(req *http.Request, out any) error {
	resp, err := t.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("TDX HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}
func (t *tdx) daily(ctx context.Context, day time.Time) ([]leg, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	key := day.In(taipei).Format(time.DateOnly)
	if rows := t.cache[key]; rows != nil {
		return rows, nil
	}
	t.prune(time.Now().In(taipei).Format(time.DateOnly))
	if t.cache == nil {
		t.cache = make(map[string][]leg)
	}
	if t.cacheDir != "" {
		if rows := t.load(key); rows != nil {
			t.cache[key] = rows
			return rows, nil
		}
	}
	rows, err := t.download(ctx, key)
	if err == nil {
		t.cache[key] = rows
	}
	return rows, err
}

func (t *tdx) request(ctx context.Context, path string, out any) error {
	now := time.Now()
	if t.id == "" || t.secret == "" {
		return errors.New("missing TDX credentials")
	}
	if !now.Before(t.expiry) {
		form := url.Values{"grant_type": {"client_credentials"}, "client_id": {t.id}, "client_secret": {t.secret}}
		req, err := http.NewRequestWithContext(ctx, "POST", t.base+"/auth/realms/TDXConnect/protocol/openid-connect/token", strings.NewReader(form.Encode()))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		var auth struct {
			AccessToken string `json:"access_token"`
			Expires     int    `json:"expires_in"`
		}
		if err := t.fetch(req, &auth); err != nil {
			return err
		}
		if auth.AccessToken == "" {
			return errors.New("missing TDX token")
		}
		t.token = auth.AccessToken
		t.expiry = now.Add(time.Duration(auth.Expires-60) * time.Second)
	}
	req, err := http.NewRequestWithContext(ctx, "GET", t.base+"/api/basic/v3/Rail/TRA/"+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+t.token)
	return t.fetch(req, out)
}
func (t *tdx) download(ctx context.Context, key string) ([]leg, error) {
	var data timetable
	if err := t.request(ctx, "DailyTrainTimetable/TrainDate/"+key+"?$format=JSON", &data); err != nil {
		return nil, err
	}
	rows, err := parse(data)
	if err != nil {
		return nil, err
	}
	if t.cacheDir != "" {
		t.save(key, data)
	}
	return rows, nil
}
