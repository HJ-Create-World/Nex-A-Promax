import { Icon } from "./Icon";
import type { IconName } from "./Icon";

// R3 页面壳范式：图标(蓝底圆角) + 标题(20/600) + 一行副题(13 dim)
export function PageHeader(props: { icon: IconName; title: string; desc?: string }) {
  return (
    <div className="pagehead">
      <div className="pagehead-icon"><Icon name={props.icon} size={22} /></div>
      <div>
        <h2 className="pagehead-title">{props.title}</h2>
        {props.desc ? <p className="pagehead-desc">{props.desc}</p> : null}
      </div>
    </div>
  );
}
