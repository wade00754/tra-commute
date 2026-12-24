package main

import (
	"cmp"
	"slices"
	"strconv"
)

const (
	searchMinutes = 3 * 60
	north         = "北新竹"
	neili         = "內壢"
	hsinchu       = "新竹"
	zhongli       = "中壢"
	taoyuan       = "桃園"
	beihu         = "北湖"
)

var stations = []string{hsinchu, north, "竹北", "新豐", "湖口", beihu, "新富", "富岡", "楊梅", "埔心", zhongli, neili, taoyuan}

type leg struct {
	originMinute int    // First departure of this service, including stations outside the corridor.
	Delay        *int   `json:"delay,omitempty"`
	From         string `json:"x"`
	To           string `json:"y"`
	Departure    int    `json:"d"`
	Arrival      int    `json:"e"`
	Number       string `json:"no"`
	Kind         string `json:"kind"`
	Origin       string `json:"origin"`
	Terminal     string `json:"terminal"`
}
type route []leg

func (p route) last() leg { return p[len(p)-1] }

func (p route) shortestTransfer() int {
	gap := searchMinutes + 1
	for i := 1; i < len(p); i++ {
		gap = min(gap, p[i].Departure-p[i-1].Arrival)
	}
	return gap
}

func search(legs []leg, from, to string, start, gap int) []route {
	edges := map[string][]leg{}
	for _, l := range legs {
		if l.Departure >= start && l.Arrival > l.Departure && l.Arrival <= start+searchMinutes && l.To != from {
			edges[l.From] = append(edges[l.From], l)
		}
	}

	// At the same station, a later departure from home with an earlier
	// arrival and no more transfers can make every useful onward connection.
	best := map[string][]route{}
	frontier := []route{nil}
	for rides := 1; rides <= 4 && len(frontier) > 0; rides++ {
		var candidates []route
		for _, p := range frontier {
			x := from
			if len(p) > 0 {
				x = p.last().To
			}
			for _, l := range edges[x] {
				if len(p) > 0 && (p.last().Number == l.Number || p.last().Arrival+gap > l.Departure) {
					continue
				}
				candidates = append(candidates, append(slices.Clone(p), l))
			}
		}
		// Process ties latest departure first so equivalent transfers collapse.
		slices.SortStableFunc(candidates, func(a, b route) int {
			return cmp.Or(cmp.Compare(a.last().Arrival, b.last().Arrival),
				cmp.Compare(b[0].Departure, a[0].Departure),
				cmp.Compare(b.shortestTransfer(), a.shortestTransfer()))
		})
		frontier = nil
		for _, p := range candidates {
			y := p.last().To
			if slices.ContainsFunc(best[y], func(q route) bool {
				return q[0].Departure >= p[0].Departure && q.last().Arrival <= p.last().Arrival
			}) {
				continue
			}
			best[y] = append(best[y], p)
			if y != to {
				frontier = append(frontier, p)
			}
		}
	}

	results := append([]route{}, best[to]...)
	slices.SortStableFunc(results, func(a, b route) int {
		return cmp.Or(cmp.Compare(a.last().Arrival, b.last().Arrival), cmp.Compare(len(a), len(b)), cmp.Compare(b[0].Departure, a[0].Departure))
	})
	return results
}

// Boarding the same train one station earlier never improves arrival time,
// so look for these alternatives after the normal search has pruned ties.
func earlyBoarding(legs []leg, routes []route, from string, start, gap int) []route {
	previous := hsinchu
	if from == neili {
		previous = taoyuan
	}
	var feeders []leg
	type ride struct {
		number, to string
		arrival    int
	}
	onward := map[ride]leg{}
	for _, l := range legs {
		if l.Departure < start || l.Arrival <= l.Departure {
			continue
		}
		if l.From == from && l.To == previous {
			feeders = append(feeders, l)
		}
		if l.From == previous {
			onward[ride{l.Number, l.To, l.Arrival}] = l
		}
	}
	results := []route{}
	for _, p := range routes {
		first := p[0]
		if len(p) >= 4 || first.To == previous || first.Kind != "區間" && first.Kind != "區間快" {
			continue
		}
		train, ok := onward[ride{first.Number, first.To, first.Arrival}]
		if !ok || train.Departure >= first.Departure {
			continue
		}
		var best leg
		for _, f := range feeders {
			if f.Number != train.Number && f.Arrival+gap <= train.Departure &&
				(best.To == "" || f.Departure > best.Departure) {
				best = f
			}
		}
		if best.To != "" {
			results = append(results, append(route{best, train}, p[1:]...))
		}
	}
	return results
}

func sample(a, b string, start int) []leg {
	h, c, t := hsinchu, zhongli, taoyuan
	if a == neili {
		h, c, t = taoyuan, hsinchu, zhongli
	}
	legs := []leg{
		{From: a, To: h, Departure: 4, Arrival: 10, Kind: "區間"},
		{From: h, To: c, Departure: 17, Arrival: 40, Kind: "自強"},
		{From: c, To: b, Departure: 46, Arrival: 52, Kind: "區間"},
		{From: h, To: t, Departure: 16, Arrival: 49, Kind: "自強"},
		{From: t, To: b, Departure: 56, Arrival: 65, Kind: "區間"},
		{From: a, To: beihu, Departure: 11, Arrival: 34, Kind: "區間"},
		{From: beihu, To: b, Departure: 41, Arrival: 68, Kind: "區間"},
		{From: a, To: b, Departure: 32, Arrival: 86, Kind: "區間"},
		{From: a, To: b, Departure: 70, Arrival: 123, Kind: "區間快"},
	}
	for i := range legs {
		legs[i].Origin, legs[i].Terminal = legs[i].From, legs[i].To
		legs[i].Departure += start
		legs[i].Arrival += start
		legs[i].Number = "D" + strconv.Itoa(i+1)
	}
	legs[7].Origin = h
	early := legs[7]
	early.From, early.Departure = h, start+26
	return append(legs, early)
}
