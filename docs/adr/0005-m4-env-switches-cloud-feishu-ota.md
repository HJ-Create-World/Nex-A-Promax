# ADR-0005: M4 环境开关式外围接入（云宿主 / 飞书 Bot / OTA）

日期: 2026-12-02
状态: 已实现

## 背景

M4 的三类外围能力（AG-UI SSE 云宿主、飞书 Bot、OTA 自更新）都是可选服务：
桌面用户日常不需要它们，CI/测试也不能依赖真实外部服务。

## 决策

1. **环境变量开关**：不设变量 = 完全关闭，零 goroutine 零端口占用。
   - NEXA_CLOUD_ADDR → agui.Server 挂 /api/（SSE 事件流 + turn 触发）
   - NEXA_FEISHU_APP_ID/SECRET/ADDR → feishubot.Bot 挂 /callback
   - NEXA_OTA_URL → ota.Client 检查更新
2. **Runner 解耦**：云宿主与飞书 Bot 都只依赖 func(ctx, tabID, text) 签名，
   内部统一走 agent.OpenSession + loop.RunTurnForTab —— 本地与云端共用同一 runtime（AG-UI 契约）。
3. **飞书协议纯手写**：只实现 url_verification 挑战回显 + im.message.receive_v1 文本消息 +
   tenant_access_token 缓存（25 分钟提前续期）+ im/v1/messages 回复。
   事件先 ACK 再异步处理（飞书要求 3s 内 200）。
4. **OTA 原子替换**：下载临时文件 → SHA256 校验 → 当前 exe rename 备份 → 新件 rename 上位 → 失败回滚。

## 后果

- 无 SDK 依赖（飞书/OTA 都是纯 net/http），单 exe 体积不受影响。
- 测试全部用 httptest mock（飞书 API / OTA manifest / SSE 客户端）。
- 云宿主的 Runner 目前串行执行 turn；并发扩容留给后续 ADR。
