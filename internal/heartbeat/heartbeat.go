// Package heartbeat 定时唤醒调度器（M3-W2 日报跑批等周期任务）。
// 设计：Go ticker 单 goroutine；Job 接口由业务实现；错误不中断调度，记录到 lastError。
package heartbeat

import (
	"context"
	"sync"
	"time"
)

// Job 周期任务
type Job interface {
	Name() string
	Interval() time.Duration
	Run(ctx context.Context) error
}

// Scheduler 心跳调度器
type Scheduler struct {
	mu     sync.Mutex
	jobs   []Job
	cancel context.CancelFunc
	// lastRun/lastError 状态（name → 信息）
	lastRun   map[string]time.Time
	lastError map[string]string
}

// NewScheduler 空调度器
func NewScheduler() *Scheduler {
	return &Scheduler{
		lastRun:   map[string]time.Time{},
		lastError: map[string]string{},
	}
}

// Register 注册任务（运行前注册生效）
func (s *Scheduler) Register(j Job) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.jobs = append(s.jobs, j)
}

// Start 启动（每个 job 独立 goroutine + ticker）
func (s *Scheduler) Start(ctx context.Context) {
	ctx, s.cancel = context.WithCancel(ctx)
	for _, j := range s.jobs {
		go s.loop(ctx, j)
	}
}

// Stop 停止
func (s *Scheduler) Stop() {
	if s.cancel != nil {
		s.cancel()
	}
}

// loop 单任务循环：立即跑一次，然后按 interval tick
func (s *Scheduler) loop(ctx context.Context, j Job) {
	ticker := time.NewTicker(j.Interval())
	defer ticker.Stop()
	s.runOnce(ctx, j)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.runOnce(ctx, j)
		}
	}
}

func (s *Scheduler) runOnce(ctx context.Context, j Job) {
	err := j.Run(ctx)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastRun[j.Name()] = time.Now()
	if err != nil {
		s.lastError[j.Name()] = err.Error()
	} else {
		delete(s.lastError, j.Name())
	}
}

// Status 调度状态快照
func (s *Scheduler) Status() []JobStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]JobStatus, 0, len(s.jobs))
	for _, j := range s.jobs {
		out = append(out, JobStatus{
			Name:      j.Name(),
			Interval:  j.Interval().String(),
			LastRun:   s.lastRun[j.Name()],
			LastError: s.lastError[j.Name()],
		})
	}
	return out
}

// JobStatus 任务状态（API 序列化）
type JobStatus struct {
	Name      string    `json:"name"`
	Interval  string    `json:"interval"`
	LastRun   time.Time `json:"lastRun"`
	LastError string    `json:"lastError,omitempty"`
}
