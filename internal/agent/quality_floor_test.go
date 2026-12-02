package agent

import (
	"context"
	"strings"
	"testing"
)

func TestQualityFloorRoundTrip(t *testing.T) {
	l := &Loop{Floors: map[string]string{}, Efforts: map[string]string{}, Planners: map[string]string{}, cancels: map[string]context.CancelFunc{}}
	if got := l.QualityFloorForTab("t1"); got != "" {
		t.Fatalf("want empty floor, got %q", got)
	}
	l.SetQualityFloorForTab("t1", QualityFloorDelivery)
	if got := l.QualityFloorForTab("t1"); got != QualityFloorDelivery {
		t.Fatalf("want delivery, got %q", got)
	}
	l.SetQualityFloorForTab("t1", QualityFloorStandard)
	if got := l.QualityFloorForTab("t1"); got != QualityFloorStandard {
		t.Fatalf("want standard, got %q", got)
	}
	l.SetQualityFloorForTab("t1", "")
	if got := l.QualityFloorForTab("t1"); got != "" {
		t.Fatalf("want cleared, got %q", got)
	}
	// 非法值被忽略
	l.SetQualityFloorForTab("t1", "bogus")
	if got := l.QualityFloorForTab("t1"); got != "" {
		t.Fatalf("bogus floor should be ignored, got %q", got)
	}
}

func TestQualityFloorPrefix(t *testing.T) {
	l := &Loop{Floors: map[string]string{}, Efforts: map[string]string{}, Planners: map[string]string{}, cancels: map[string]context.CancelFunc{}}
	if got := l.qualityFloorPrefix("t1"); got != "" {
		t.Fatalf("off floor should have empty prefix, got %q", got)
	}
	l.SetQualityFloorForTab("t1", QualityFloorStandard)
	if got := l.qualityFloorPrefix("t1"); got != "" {
		t.Fatalf("standard floor should have empty prefix, got %q", got)
	}
	l.SetQualityFloorForTab("t1", QualityFloorDelivery)
	p := l.qualityFloorPrefix("t1")
	if !strings.Contains(p, "delivery discipline") || !strings.Contains(p, "verify") {
		t.Fatalf("delivery prefix unexpected: %q", p)
	}
}