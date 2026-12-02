package agent

import (
	"context"
	"testing"
)

func TestEffortForTab(t *testing.T) {
	l := &Loop{cancels: map[string]context.CancelFunc{}}
	if l.EffortForTab("t1") != "" {
		t.Fatal("default effort should be empty")
	}
	l.SetEffortForTab("t1", "high")
	if l.EffortForTab("t1") != "high" {
		t.Fatal("effort not persisted")
	}
	l.SetEffortForTab("t1", "")
	if l.EffortForTab("t1") != "" {
		t.Fatal("clear failed")
	}
}