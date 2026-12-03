package kb

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	_ "modernc.org/sqlite/vec" // vec0 虚拟表（进程级 auto_extension 注册）
)

// Store 知识库存储（复用 catalog 库）
type Store struct {
	db *sql.DB
}

// NewStore 传入 store.Catalog 连接
func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// Doc 文档元信息
type Doc struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Source     string `json:"source"`
	ChunkCount int    `json:"chunkCount"`
	Dim        int    `json:"dim"`
	UpdatedAt  string `json:"updatedAt"`
}

// Hit 检索命中
type Hit struct {
	DocName string   `json:"docName"`
	Seq     int      `json:"seq"`
	Text    string   `json:"text"`
	Score   float32  `json:"score"`
}

// AddDoc 分块+向量化+入库（原子：先删同名旧文档再插入）
func (s *Store) AddDoc(ctx context.Context, name, text string, emb Embedder) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("doc name required")
	}
	chunks := SplitChunks(text, 800, 1200)
	if len(chunks) == 0 {
		return fmt.Errorf("document is empty")
	}
	vectors := make([][]float32, len(chunks))
	if emb != nil {
		var err error
		vectors, err = emb.Embed(ctx, chunks)
		if err != nil {
			return fmt.Errorf("embed: %w", err)
		}
		if len(vectors) != len(chunks) {
			return fmt.Errorf("embedder returned %d vectors for %d chunks", len(vectors), len(chunks))
		}
	} else {
		for i := range chunks {
			vectors[i] = HashEmbed(chunks[i])
		}
	}
	dim := len(vectors[0])

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 同名替换（同步清 kb_vec 镜像：级联删 chunks 前按旧 chunk_id 删向量）
	if _, err := tx.ExecContext(ctx, "DELETE FROM kb_vec WHERE rowid IN (SELECT chunk_id FROM kb_chunks WHERE doc_id IN (SELECT doc_id FROM kb_docs WHERE name = ?))", name); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM kb_chunks WHERE doc_id IN (SELECT doc_id FROM kb_docs WHERE name = ?)", name); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM kb_docs WHERE name = ?", name); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx,
		"INSERT INTO kb_docs(name, source, chunk_count, dim) VALUES(?, 'manual', ?, ?)", name, len(chunks), dim)
	if err != nil {
		return err
	}
	docID, err := res.LastInsertId()
	if err != nil {
		return err
	}
	for i, ch := range chunks {
		vecJSON, _ := json.Marshal(vectors[i])
		cr, err := tx.ExecContext(ctx,
			"INSERT INTO kb_chunks(doc_id, seq, text, vector, dim) VALUES(?,?,?,?,?)",
			docID, i, ch, string(vecJSON), dim)
		if err != nil {
			return err
		}
		cid, err := cr.LastInsertId()
		if err != nil {
			return err
		}
		// vec 镜像（dim 固定 256——HashEmbed 输出；其他维度走全表扫路径）
		if dim == 256 {
			if _, err := tx.ExecContext(ctx,
				"INSERT INTO kb_vec(rowid, embedding) VALUES(?, ?)", cid, vecJSONText(vectors[i])); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

// RemoveDoc 删除文档（级联删块）
func (s *Store) RemoveDoc(name string) error {
	if _, err := s.db.Exec("DELETE FROM kb_vec WHERE rowid IN (SELECT c.chunk_id FROM kb_chunks c JOIN kb_docs d ON d.doc_id = c.doc_id WHERE d.name = ?)", name); err != nil {
		return err
	}
	res, err := s.db.Exec("DELETE FROM kb_docs WHERE name = ?", name)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("doc not found: %s", name)
	}
	return nil
}

// ListDocs 文档列表
func (s *Store) ListDocs() ([]Doc, error) {
	rows, err := s.db.Query("SELECT doc_id, name, source, chunk_count, dim, updated_at FROM kb_docs ORDER BY updated_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Doc
	for rows.Next() {
		var d Doc
		if err := rows.Scan(&d.ID, &d.Name, &d.Source, &d.ChunkCount, &d.Dim, &d.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// Search 向量检索 topK；queryVec 由调用方产生（同一 embedder）
// Search 向量检索：dim=256 时优先 vec0 KNN（精确距离），失败/空表/其他维度 fallback 全表扫余弦。
func (s *Store) Search(queryVec []float32, topK int) ([]Hit, error) {
	if topK <= 0 {
		topK = 5
	}
	if len(queryVec) == 256 {
		if hits, err := s.searchVec(queryVec, topK); err == nil && hits != nil {
			return hits, nil
		}
		// vec 路径失败（空表/表不存在）→ fallback
	}
	return s.searchScan(queryVec, topK)
}

// searchVec vec0 KNN 路径（distance 越小越近；命中转 1/(1+d) 分数语义）
func (s *Store) searchVec(queryVec []float32, topK int) ([]Hit, error) {
	q := `SELECT c.text, d.name, c.seq, v.distance
		FROM kb_vec v
		JOIN kb_chunks c ON c.chunk_id = v.rowid
		JOIN kb_docs d ON d.doc_id = c.doc_id
		WHERE v.embedding MATCH ? AND k = ?
		ORDER BY v.distance`
	rows, err := s.db.Query(q, vecJSONText(queryVec), topK)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var hits []Hit
	for rows.Next() {
		var h Hit
		var dist float64
		if err := rows.Scan(&h.Text, &h.DocName, &h.Seq, &dist); err != nil {
			return nil, err
		}
		h.Score = float32(1 / (1 + dist))
		hits = append(hits, h)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return hits, nil
}

// searchScan 旧全表扫余弦路径（任意维度可用）
func (s *Store) searchScan(queryVec []float32, topK int) ([]Hit, error) {
	rows, err := s.db.Query(`SELECT c.text, c.vector, d.name, c.seq FROM kb_chunks c JOIN kb_docs d ON d.doc_id = c.doc_id WHERE c.dim = ?`, len(queryVec))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type scored struct {
		text, doc string
		seq       int
		score     float32
	}
	var all []scored
	for rows.Next() {
		var text, vecJSON, doc string
		var seq int
		if err := rows.Scan(&text, &vecJSON, &doc, &seq); err != nil {
			return nil, err
		}
		var vec []float32
		if err := json.Unmarshal([]byte(vecJSON), &vec); err != nil {
			continue
		}
		all = append(all, scored{text: text, doc: doc, seq: seq, score: Cosine(queryVec, vec)})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.Slice(all, func(i, j int) bool { return all[i].score > all[j].score })
	if len(all) > topK {
		all = all[:topK]
	}
	hits := make([]Hit, 0, len(all))
	for _, x := range all {
		hits = append(hits, Hit{DocName: x.doc, Seq: x.seq, Text: x.text, Score: x.score})
	}
	return hits, nil
}

// CountBlocks 块总数
func (s *Store) CountChunks() (int, error) {
	var n int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM kb_chunks").Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

// vecJSONText float32 向量 → vec0 JSON 文本格式
func vecJSONText(v []float32) string {
	var b strings.Builder
	b.WriteByte('[')
	for i, f := range v {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, "%g", f)
	}
	b.WriteByte(']')
	return b.String()
}
