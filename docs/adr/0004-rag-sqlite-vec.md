# ADR-0004：知识库 RAG 采用 sqlite-vec（超越原版）

- 状态：已接受（2026-12-02）

## 决策

F4.1 知识库用 **sqlite-vec 内嵌向量检索** + 【知识N】引用溯源，而非原版的全文检索式 kb。

## 理由

1. 原版 kb 未见向量库证据（架构破解报告），这是明确的超越点。
2. sqlite-vec 与 modernc sqlite 同库生态，保持纯 Go、免 CGO、单文件分发。
3. 引用溯源（【知识N】+ 源文件路径）让答案可验证。

## 后果

- embedding 由 provider registry 提供（BYOK 各家 embedding API）。
- M3 实现，M0-M2 不阻塞。
