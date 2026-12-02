package approval

import (
	"context"
	"fmt"

	"github.com/hj/nex-a-promax/internal/provider"
)

// ExecutorParams 构造拦截执行器所需的上下文信息
type ExecutorParams struct {
	TabID    string
	Provider string
	Project  string
}

// ExecFn 底层工具执行函数
type ExecFn func(ctx context.Context, name, input string) (string, error)

// InterceptingExecutor 带 tool.before / tool.after 拦截的执行器（装饰器模式，不侵入原执行器）
type InterceptingExecutor struct {
	inner  ExecFn
	in     *Interceptor
	params ExecutorParams
}

// NewInterceptingExecutor 包装底层执行器
func NewInterceptingExecutor(inner ExecFn, in *Interceptor, params ExecutorParams) *InterceptingExecutor {
	return &InterceptingExecutor{inner: inner, in: in, params: params}
}

// Definitions 透传
func (e *InterceptingExecutor) Definitions() []provider.ToolDef {
	return nil // 由 loop 单独取 inner 的 Definitions
}

// DefinitionsOf 取底层定义（loop 需要）
func (e *InterceptingExecutor) DefinitionsOf(inner agentDefiner) []provider.ToolDef {
	return inner.Definitions()
}

// agentDefiner 有 Definitions 的对象（避免 import cycle 的窄接口）
type agentDefiner interface {
	Definitions() []provider.ToolDef
}

// Execute 拦截执行：
//   - tool.before: deny -> 返回 denial；replace -> 用 Replacement 执行；allow/approve-allow -> 原样执行
//   - tool.after:  replace -> 结果被替换；deny -> 结果改为 denial 文本
func (e *InterceptingExecutor) Execute(ctx context.Context, name, input string) (string, error) {
	// before
	before := e.in.Evaluate(Request{
		HookPoint: HookToolBefore,
		TabID:     e.params.TabID,
		ToolName:  name,
		ToolInput: input,
		Provider:  e.params.Provider,
		Project:   e.params.Project,
	})
	switch before.Verdict {
	case VDeny:
		return fmt.Sprintf("[approval denied] tool=%s reason=%s rule=%s", name, before.Reason, before.Rule), nil
	case VReplace:
		input = before.Replacement
	}

	result, execErr := e.inner(ctx, name, input)
	if execErr != nil {
		return result, execErr // 执行错误不走 after 拦截（错误语义属于模型协议）
	}

	// after
	after := e.in.Evaluate(Request{
		HookPoint: HookToolAfter,
		TabID:     e.params.TabID,
		ToolName:  name,
		ToolInput: result,
		Provider:  e.params.Provider,
		Project:   e.params.Project,
	})
	switch after.Verdict {
	case VDeny:
		return fmt.Sprintf("[approval denied after execution] tool=%s reason=%s rule=%s", name, after.Reason, after.Rule), nil
	case VReplace:
		return after.Replacement, nil
	}
	return result, nil
}
