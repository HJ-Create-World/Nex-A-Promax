package memory

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// Op 修订操作类型
type Op string

const (
	OpAdd Op = "add"
	OpDel Op = "del"
)

// Status 修订状态
type Status string

const (
	StatusPending  Status = "pending"
	StatusApproved Status = "approved"
	StatusRejected Status = "rejected"
)

// Revision 一条待审批的记忆修订（F2.4 MemoryRevisions 语义：agent 不直接写 MEMORY.md）
type Revision struct {
	ID        string `json:"id"`
	Layer     Layer  `json:"layer"`
	Op        Op     `json:"op"`
	Section   string `json:"section"`
	Text      string `json:"text"`
	CreatedAt string `json:"createdAt"`
	Status    Status `json:"status"`
}

func (st *Store) revPath() string { return st.dataDir + "/memory_revisions.json" }

func (st *Store) loadRevs() []Revision {
	b, err := os.ReadFile(st.revPath())
	if err != nil {
		return nil
	}
	var out []Revision
	if json.Unmarshal(b, &out) != nil {
		return nil
	}
	return out
}

func (st *Store) saveRevs(revs []Revision) error {
	b, err := json.MarshalIndent(revs, "", "  ")
	if err != nil {
		return err
	}
	tmp := st.revPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, st.revPath())
}

// Propose 提交一条修订（幂等：同 layer+op+text 已 pending 则复用）
func (st *Store) Propose(layer Layer, op Op, section, text string) (Revision, error) {
	st.mu.Lock()
	defer st.mu.Unlock()
	if text == "" {
		return Revision{}, fmt.Errorf("empty text")
	}
	sum := sha256.Sum256([]byte(string(layer) + string(op) + section + text))
	id := "rev-" + hex.EncodeToString(sum[:4])
	revs := st.loadRevs()
	for _, r := range revs {
		if r.ID == id && r.Status == StatusPending {
			return r, nil
		}
	}
	r := Revision{ID: id, Layer: layer, Op: op, Section: section, Text: text, CreatedAt: time.Now().UTC().Format(time.RFC3339), Status: StatusPending}
	revs = append(revs, r)
	return r, st.saveRevs(revs)
}

// ListRevisions 修订清单（可选按状态过滤）
func (st *Store) ListRevisions(status string) []Revision {
	st.mu.Lock()
	defer st.mu.Unlock()
	revs := st.loadRevs()
	if status == "" {
		return revs
	}
	var out []Revision
	for _, r := range revs {
		if string(r.Status) == status {
			out = append(out, r)
		}
	}
	return out
}

// Resolve 审批：approve=true 执行 Add/Delete，false 拒绝。仅 pending 可裁决。
func (st *Store) Resolve(id string, approve bool) (Revision, error) {
	st.mu.Lock()
	defer st.mu.Unlock()
	revs := st.loadRevs()
	for i := range revs {
		if revs[i].ID != id {
			continue
		}
		if revs[i].Status != StatusPending {
			return Revision{}, fmt.Errorf("revision %s already %s", id, revs[i].Status)
		}
		if approve {
			if revs[i].Op == OpAdd {
				if err := st.addLocked(revs[i].Layer, revs[i].Section, revs[i].Text); err != nil {
					return Revision{}, err
				}
			} else {
				if err := st.deleteLocked(revs[i].Layer, revs[i].Text); err != nil {
					return Revision{}, err
				}
			}
		}
		revs[i].Status = StatusApproved
		if !approve {
			revs[i].Status = StatusRejected
		}
		return revs[i], st.saveRevs(revs)
	}
	return Revision{}, fmt.Errorf("revision %s not found", id)
}