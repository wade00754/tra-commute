package main

import (
	"cmp"
	"slices"
	"strconv"
)

const (
	north   = "北新竹"
	neili   = "內壢"
	hsinchu = "新竹"
	zhongli = "中壢"
	taoyuan = "桃園"
	beihu   = "北湖"
)

var stations = []string{north, neili, hsinchu, zhongli, taoyuan, beihu}

type leg struct {
	From      string `json:"x"`
	To        string `json:"y"`
	Departure int    `json:"d"`
	Arrival   int    `json:"e"`
	Number    string `json:"no"`
	Kind      string `json:"kind"`
}
type route []leg

func (p route) last() leg { return p[len(p)-1] }

func search(legs []leg, from, to string, start, gap int) []route {
	type pair struct{ x, y string }
	edges := map[pair][]leg{}
	for _, l := range legs {
		if l.Departure >= start && l.Arrival > l.Departure && l.Arrival <= start+360 {
			key := pair{l.From, l.To}
			edges[key] = append(edges[key], l)
		}
	}
	results := []route{}
	seen := map[string]bool{from: true}
	var walk func(string, []route)
	walk = func(x string, paths []route) {
		for _, y := range stations {
			if seen[y] || (len(seen) == 4 && y != to) {
				continue
			}
			var next []route
			for _, l := range edges[pair{x, y}] {
				// For a fixed next train, the latest feasible first departure wins.
				for _, p := range paths {
					if len(p) == 0 || (p.last().Number != l.Number && p.last().Arrival+gap <= l.Departure) {
						next = append(next, append(slices.Clone(p), l))
						break
					}
				}
			}
			if len(next) == 0 {
				continue
			}
			slices.SortStableFunc(next, func(a, b route) int {
				return cmp.Or(cmp.Compare(b[0].Departure, a[0].Departure), cmp.Compare(a.last().Arrival, b.last().Arrival))
			})
			if y == to {
				slices.SortStableFunc(next, func(a, b route) int { return cmp.Compare(a.last().Arrival, b.last().Arrival) })
				limit := 1
				if x == from {
					limit = 3
				}
				results = append(results, next[:min(len(next), limit)]...)
			} else {
				seen[y] = true
				walk(y, next)
				delete(seen, y)
			}
		}
	}
	walk(from, []route{nil})
	slices.SortStableFunc(results, func(a, b route) int {
		return cmp.Or(cmp.Compare(a.last().Arrival, b.last().Arrival), cmp.Compare(len(a), len(b)), cmp.Compare(b[0].Departure, a[0].Departure))
	})
	return results
}

func sample(a, b string, start int) []leg {
	h, c, t := hsinchu, zhongli, taoyuan
	if a == neili {
		h, c, t = taoyuan, hsinchu, zhongli
	}
	legs := []leg{
		{a, h, 4, 10, "", "區間"}, {h, c, 17, 40, "", "自強"}, {c, b, 46, 52, "", "區間"},
		{h, t, 16, 49, "", "自強"}, {t, b, 56, 65, "", "區間"}, {a, beihu, 11, 34, "", "區間"},
		{beihu, b, 41, 68, "", "區間"}, {a, b, 32, 86, "", "區間"}, {a, b, 70, 123, "", "區間快"},
	}
	for i := range legs {
		legs[i].Departure += start
		legs[i].Arrival += start
		legs[i].Number = "D" + strconv.Itoa(i+1)
	}
	return legs
}
