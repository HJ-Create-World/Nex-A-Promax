import { Component } from "react";
import { Icon } from "./Icon";
import { useI18n } from "../i18n";
import type { ReactNode } from "react";

type Props = { children: ReactNode };
type State = { error: Error | null };

// 错误卡（函数组件，吃 i18n context）
function ErrorCard(props: { error: Error | null }) {
  const { t } = useI18n();
  return (
    <div className="page-empty">
      <div className="page-empty-icon err"><Icon name="warn" size={28} /></div>
      <h2>{t("pb.errTitle", "Something went wrong")}</h2>
      <p className="dim page-empty-text">{String(props.error?.message || props.error)}</p>
      <button className="mini" onClick={() => window.location.reload()}>{t("pb.retry", "Retry")}</button>
    </div>
  );
}

// 页面级错误边界：面板崩溃时显示可返回的错误卡，而不是白屏
export class PageBoundary extends Component<Props, State> {
  state: State = { error: null };

  static getDerivedStateFromError(error: Error): State {
    return { error };
  }

  render() {
    if (this.state.error) {
      return <ErrorCard error={this.state.error} />;
    }
    return this.props.children;
  }
}
