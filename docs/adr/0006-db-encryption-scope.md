# ADR-0006: 数据库加密范围决策

日期: 2026-12-02
状态: 已决策（部分实现）

## 背景

安全红线要求"本地库 DPAPI 加密"。当前存储栈：

- 4 库 SQLite（modernc.org/sqlite，纯 Go）：usage / task / history / catalog
- keys.json 明文密钥 → 已迁移 OS keyring（ADR 已落地）
- session .jsonl → 每行 HMAC 签名 + master.key DPAPI 保护（已落地）

## 备选方案

1. **SQLCipher 全库加密**：需要 CGO（或 mattn/go-sqlite3 + sqlcipher 驱动），
   放弃纯 Go 交叉编译单 exe 的核心优势（约定 5）。排除。
2. **modernc/sqlite 自带加密**：无此能力。排除。
3. **文件级信封加密**：打开时 DPAPI 解密整库到临时文件，退出时加密回写。
   崩溃窗口暴露明文 + 大库性能不可接受。排除。
4. **列级加密（采纳，渐进）**：敏感内容列（session content 已由文件级 HMAC 覆盖完整性；
   如需机密性，对 content 列做 AES-GCM，key 派生自 DPAPI master.key）。
   查询代价：加密列不可 LIKE 索引——对 chat content 可接受（kb_chunks 文本列不入库加密，
   保持向量检索可用）。

## 决策

- **完整性**：session .jsonl 每行 HMAC（已落地，internal/agent/session_mac.go）。
- **机密性**：密钥不落盘（keyring）、master.key DPAPI（已落地）；
  history/task 库的 content 级加密列为后续增强（AES-GCM + DeriveFileKey 派生），
  触发条件：处理敏感工作流的真实需求出现时再做——当前 P0 优先完整性而非静态机密性。
- **明确不做**：SQLCipher/CGO、整库临时文件解密。

## 后果

- 保持纯 Go 单 exe 交付与 17 包测试绿。
- 安全预算集中在：keyring（静态机密）+ HMAC（完整性）+ 沙箱（运行时）。
