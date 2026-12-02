package heartbeat

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

type countingJob struct {
	name  string
	iv    time.Duration
	calls atomic.Int64
	err   error
}

func (c *countingJob) Name() string                 { return c.name }
func (c *countingJob) Interval() time.Duration      { return c.iv }
func (c *countingJob) Run(ctx context.Context) error {
	c.calls.Add(1)
	return c.err
}

func TestSchedulerRunsImmediatelyAndTicks(t *testing.T) {
	s := NewScheduler()
	j := &countingJob{name: "fast", iv: 30 * time.Millisecond}
	s.Register(j)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s.Start(ctx)
	// 立即一次 + tick 至少 2 次
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && j.calls.Load() < 3 {
		time.Sleep(10 * time.Millisecond)
	}
	s.Stop()
	if j.calls.Load() < 3 {
		t.Fatalf("calls: %d", j.calls.Load())
	}
	st := s.Status()
	if len(st) != 1 || st[0].Name != "fast" {
		t.Fatalf("status: %+v", st)
	}
	if st[0].LastError != "" {
		t.Fatalf("unexpected error: %s", st[0].LastError)
	}
}

func TestSchedulerRecordsError(t *testing.T) {
	s := NewScheduler()
	j := &countingJob{name: "bad", iv: time.Hour, err: context.Canceled}
	s.Register(j)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s.Start(ctx)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && s.Status()[0].LastError == "" {
		time.Sleep(10 * time.Millisecond)
	}
	s.Stop()
	st := s.Status()
	if len(st) != 1 || st[0].LastError == "" {
		t.Fatalf("status: %+v", st)
	}
	if st[0].LastRun.IsZero() {
		t.Fatal("lastRun not recorded")
	}
}
