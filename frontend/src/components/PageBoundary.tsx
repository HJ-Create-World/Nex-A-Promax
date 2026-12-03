import { Component } from "react";
import { Icon } from "./Icon";
import type { ReactNode } from "react";

type Props = { children: ReactNode };
type State = { error: Error | null };

// 页面级错误边界：面板崩溃时显示可返回的错误卡，而不是白屏
export class PageBoundary extends Component<Props, State> {
  state: State = { error: null };

  static getDerivedStateFromError(error: Error): State {
    return { error };
  }

  render() {
    if (this.state.error) {
      return (
        <div className="page-empty">
          <div className="page-empty-icon" style={{ background: "var(--err-bg)", color: "var(--err)" }}><Icon name="warn" size={28} /></div>
          <h2>页面渲染出错</h2>
          <p className="dim" style={{ maxWidth: 480, textAlign: "center" }}>{String(this.state.error?.message || this.state.error)}</p>
          <button className="mini" onClick={() => this.setState({ error: null })}>重试</button>
        </div>
      );
    }
    return this.props.children;
  }
}