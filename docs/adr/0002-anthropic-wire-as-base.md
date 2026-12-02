# ADR-0002：anthropic wire 作为 agent loop 基座

- 状态：已接受（2026-12-02）

## 决策

agent loop 以 **anthropic messages API 的 tool-use 协议**为基座；openai-compat 层把 OpenAI/Gemini/DeepSeek 等各家请求响应翻译到同一事件模型，Gemini thought-signatures 作为兼容分支。

## 理由

1. 原版双协议实现证明了 anthropic wire 是超集（openai/gemini 都能包进同一 loop）。
2. tool-use 语义（tool_use/tool_result 块）比 openai function calling 表达力更强，天然支持交错思考与工具调用。
3. 只维护两条 wire 代码路径：anthropic 基座 + openai-compat 翻译层，其余 provider 走 openai-compat 网关配置，避免适配矩阵膨胀（03-可行性 §五 风险对策）。

## 后果

- provider registry 中每个 provider 声明 wire 类型：anthropic | openai-compat。
- 流式事件统一为内部事件族（text_delta / tool_call_start / tool_call_delta / tool_call_end / usage / done），前端消费内部事件而非原始 wire。
