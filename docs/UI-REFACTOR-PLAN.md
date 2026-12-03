# UI 重构计划 v2 —— 企业简洁风 + Nex-A 0.0.44 信息架构

> 触发：用户 m07490 对当前 UI 强烈不满（"完全不美观简洁，粗制滥造，功能也没见到复刻和升级"）。
> 参照：① 用户提供的"企业简洁风" design system（浅色规范全文）② 新版 Nex-A 0.0.44 逐页截图分析（已完成）。

## 设计基调（用户规范 + 0.0.44 归纳）

- 浅色为主：底 #f8fafc / 卡片 #ffffff / 描边 #e5e7eb 1px / 圆角 卡片12px 按钮8px
- 单一主蓝 #1e40af（品牌/选中）+ action blue #3b82f6（按钮/焦点环 2px offset 2px）+ slate #64748b 次要字
- 字体 Inter（系统回退 PingFang/微软雅黑），字重 400/500/600/700，字号 12–24（页面标题 20，正文 14，辅助 12）
- 阴影两级：rest 0 1px 2px rgba(15,23,42,0.06)，hover 0 4px 12px rgba(15,23,42,0.08)；hover 上浮 2px，active scale 0.98
- 动效 ≤200ms ease-out；禁：两种蓝混用/渐变按钮/重阴影/直角或>16px 圆角
- 深色主题保留为可选（现有 theme.tsx），但默认浅色、token 全部走 CSS 变量

## 信息架构（对照 0.0.44 侧边栏四组，映射到我方实际功能）

```
智能研发
  ├ Coding 助手        → 现 Tab 会话主界面（保留 Tab 列表在页内顶栏，不塞侧栏）
  └ 实时日志诊断       → 占位（"开发中"空态页，与 0.0.44 一致）
效率工具
  ├ BOM 转换核查       → SpreadPanel（升级为二级工作面：左侧表列表+右侧数据区）
  ├ AI 翻译            → TranslatePanel（双栏+字数+复制，对齐 0.0.44 布局）
  └ PPT 助手           → 新 PPT 模式卡页（4 张模式卡+输入卡，走 make_pptx/agent）
智慧办公
  ├ 个人知识库         → KnowledgePanel（左侧文件列表+右侧检索/提问双区）
  └ 会议纪要           → 占位
行业洞察
  └ 技术日报           → DailyPanel（发送历史列表范式：日期+成功徽标+导出）
系统（侧栏底部）
  ├ 设置               → SettingsDrawer 保留（12 tab 收纳）
  └ 搜索/退出          → SearchOverlay / 退出=最小化到托盘
```

## 页面范式（从 0.0.44 提炼，全部复用）

1. **页头范式**：图标(蓝底圆角) + 标题(20/600) + 一行副题(13 slate)；页面标题区下 1px 分隔线
2. **侧栏范式**：256px；组标题(12px slate 600 + 蓝点徽标 + 折叠箭头)；item 高 36px 圆角 8px，选中=主蓝底白字；底部 设置/搜索/主题 三图标
3. **空态范式**：居中图标(56px 蓝渐变底) + 大标题 + 副文说明
4. **卡片范式**：白底 1px 描边 12px 圆角 24px padding；hover 阴影升级+上浮
5. **输入区范式**（Coding 主界面）：大圆角框 + 底部工具行 [🤖附件 | effort▾ | floor▾ | planner▾ | 模型▾] + 右侧蓝色发送钮
6. **列表行范式**（日报历史）：复选+展开箭头+标题+徽标(成功绿/数据灰)+次要行(收件人/时间/大小)
7. **二级工作面范式**（BOM）：左侧子面板(表列表/分类树) + 主区动作钮行 + 数据表 + 错误横幅

## 实施顺序（每步独立可验收，全绿才提交）

- **R1 设计 token**：App.css 重写为 CSS 变量体系（:root 浅色 + .dark 覆盖），全局 Inter/Segoe UI 字体栈；不换结构
- **R2 侧栏架构**：App.tsx 侧栏改分组导航（四组+底部三图标），主区按 page 路由（chat/bom/translate/ppt/kb/daily/占位页）；WorkspaceBar/Tab 列表移入 chat 页顶栏
- **R3 页面壳**：PageHeader 组件 + 每页套页头范式；空态页（日志诊断/会议纪要）
- **R4 chat 页重构**：消息气泡（user 右浅蓝 / assistant 左白卡）+ 输入区工具行范式 + 审批卡浮层化
- **R5 各工作台对齐**：Translate 双栏字数/Daily 历史列表/Knowledge 双区/Spread 二级工作面
- **R6 深浅主题核验**：.dark 全 token 映射；vitest 补关键组件快照

## 验收线

- pnpm build + vitest 全绿；wails build exe 成功
- 对照 0.0.44 每页截图逐页核对布局范式；用户验收通过后回归功能迭代

## 风险与备注

- F4.3 xlsx 已提交（b647532）未包含在本重构内
- SpreadPanel/TranslatePanel 等既有功能逻辑不动，只动壳层样式与布局
- File.path 在 WebView2 不可用的导入问题：改用 Wails dialog（R5 一并处理 Spread 的文件选择）