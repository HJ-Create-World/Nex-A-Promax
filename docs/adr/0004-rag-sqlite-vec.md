# ADR-0004：知识库 RAG 采用 sqlite-vec（超越原版）

- 状态：已接受（2026-12-02）

## 决策

F4.1 知识库用 **sqlite-vec 内嵌向量检索** + 【知识N】引用溯源，而非原版的全文检索式 kb。

## 理由

1. 原版 kb 未见向量库证据（架构破解报告），这是明确的超越点。
2. sqlite-vec 与 modernc sqlite 同库生态，保持纯 Go、免 CGO、单文件分发。
3. 引用溯源（【知识N】+ 源文件路径）让答案可验证。

## 实现（2026-12-03）

- 载体：`modernc.org/sqlite/vec`（内嵌 sqlite-vec v0.1.9，CGo-free，import 即进程级注册 vec0 模块）
- catalog v3 迁移：`CREATE VIRTUAL TABLE kb_vec USING vec0(embedding float[256])`，rowid = kb_chunks.chunk_id
- 写路径：AddDoc 同事务维护镜像（同名替换先删旧向量）；RemoveDoc 在级联删 chunks 前按 chunk_id 清向量
- 读路径：dim=256 优先 vec0 KNN（MATCH + k = topK，score = 1/(1+distance)）；空表/表缺失/其他维度 fallback 全表扫余弦（行为不变）
- 非 256 维 embedding（自定义 embedder）不入镜像，走 fallback

## 后果

- embedding 由 provider registry 提供（BYOK 各家 embedding API）。
- M3 实现，M0-M2 不阻塞。
