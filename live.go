package main

import (
	"context"
	"log"
	"time"
)

type liveBoard struct {
	minute  int
	day     string
	updated string
	delays  map[string]int
}
type trainUpdate struct {
	TrainNo    string
	DelayTime  *int
	UpdateTime time.Time
}
type boardResponse struct {
	SrcUpdateTime, UpdateTime           time.Time
	TrainLiveBoards, TrainLiveBoardList []trainUpdate
}

func fresh(at, now time.Time) bool {
	return !at.After(now.Add(time.Minute)) && now.Sub(at) <= 5*time.Minute
}

func (t *tdx) live(ctx context.Context, now time.Time) liveBoard {
	t.mu.Lock()
	defer t.mu.Unlock()
	day := now.In(taipei).Format(time.DateOnly)
	if t.board.day == day && now.Before(t.retryAt) {
		return t.board
	}
	empty := liveBoard{day: day}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var data boardResponse
	err := t.request(ctx, "TrainLiveBoard?$select=TrainNo,DelayTime,UpdateTime&$format=JSON", &data)
	if ctx.Err() == context.Canceled {
		return empty
	}
	t.retryAt = now.Add(time.Minute)
	t.board = empty
	if err != nil {
		log.Printf("live board unavailable: %v", err)
		return empty
	}
	updated := data.SrcUpdateTime
	if updated.IsZero() {
		updated = data.UpdateTime
	}
	if updated.IsZero() {
		updated = now
	}
	updated = updated.In(taipei)
	if !fresh(updated, now) || updated.Format(time.DateOnly) != day {
		return empty
	}
	delays := make(map[string]int)
	for _, row := range append(data.TrainLiveBoards, data.TrainLiveBoardList...) {
		if row.TrainNo == "" || row.DelayTime == nil || *row.DelayTime < 0 || *row.DelayTime >= 1440 || (!row.UpdateTime.IsZero() && (!fresh(row.UpdateTime, now) || row.UpdateTime.In(taipei).Format(time.DateOnly) != day)) {
			continue
		}
		delays[row.TrainNo] = *row.DelayTime
	}
	if len(delays) > 0 {
		t.board = liveBoard{minute: updated.Hour()*60 + updated.Minute(), day: day, updated: updated.Format("15:04:05"), delays: delays}
	}
	return t.board
}

// Shift copies only. A train number can recur on the next service day.
func appendDay(dst, rows []leg, offset int, board liveBoard) []leg {
	for _, l := range rows {
		shift := offset * 1440
		// Just after midnight, the board can still describe yesterday’s run.
		if delay, ok := board.delays[l.Number]; offset == 0 && ok && l.originMinute <= board.minute && board.minute <= l.Departure+delay {
			l.Delay = &delay
			shift += delay
		}
		l.Departure += shift
		l.Arrival += shift
		dst = append(dst, l)
	}
	return dst
}
