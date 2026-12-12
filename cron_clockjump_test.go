package cron

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestClockJumpForward(t *testing.T) {
	start := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
	fake := start.UnixNano()
	timeNow = func() time.Time { return time.Unix(0, atomic.LoadInt64(&fake)) }
	maxSleep = 10 * time.Millisecond
	defer func() { timeNow, maxSleep = time.Now, time.Minute }()

	ran := make(chan struct{}, 10)
	c := New(WithLocation(time.UTC))
	c.AddFunc("0 10 * * *", func() { ran <- struct{}{} })
	c.Start()
	defer c.Stop()

	time.Sleep(50 * time.Millisecond)
	atomic.StoreInt64(&fake, start.Add(time.Hour).UnixNano())

	select {
	case <-ran:
	case <-time.After(time.Second):
		t.Fatal("job took longer than 1s and clock jumped")
	}
}
