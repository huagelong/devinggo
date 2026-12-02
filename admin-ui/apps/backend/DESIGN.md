---
name: DevingGo Admin Console
description: 面向 GoFrame + Vue3 开发者与运维人员的企业级管理控制台，采用经典 Arco Pro 暗色侧栏与柔灰填充表单体系。
colors:
  arco-blue: "#165dff"
  arco-blue-hover: "#4080ff"
  arco-blue-active: "#0e42d2"
  arco-blue-tint: "#e8f3ff"
  arco-blue-dark: "#3c7eff"
  success-green: "#00b42a"
  success-tint: "#e8ffea"
  warning-amber: "#ff7d00"
  warning-tint: "#fff7e8"
  danger-red: "#f53f3f"
  danger-tint: "#ffece8"
  sidebar-obsidian: "#1d2129"
  sidebar-obsidian-hover: "#2b2f3a"
  canvas-mist: "#f5f6f8"
  surface-white: "#ffffff"
  surface-hover: "#f7f8fa"
  control-fill: "#f2f3f5"
  control-fill-hover: "#e5e6eb"
  border-hairline: "#e5e7eb"
  border-control: "#c9cdd4"
  ink-primary: "#1d2129"
  ink-secondary: "#4e5969"
  ink-placeholder: "#5c6878"
  ink-disabled: "#c9cdd4"
  dark-canvas: "#17171a"
  dark-surface: "#232324"
  dark-control: "#2e2e30"
  dark-border: "#333335"
typography:
  headline:
    fontFamily: "'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'PingFang SC', 'Hiragino Sans GB', 'Microsoft YaHei', sans-serif"
    fontSize: "1.25rem"
    fontWeight: 600
    lineHeight: 1.4
    letterSpacing: "-0.01em"
  title:
    fontFamily: "'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'PingFang SC', 'Hiragino Sans GB', 'Microsoft YaHei', sans-serif"
    fontSize: "1rem"
    fontWeight: 500
    lineHeight: 1.5
    letterSpacing: "-0.01em"
  body:
    fontFamily: "'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'PingFang SC', 'Hiragino Sans GB', 'Microsoft YaHei', sans-serif"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: 1.5
  label:
    fontFamily: "'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'PingFang SC', 'Hiragino Sans GB', 'Microsoft YaHei', sans-serif"
    fontSize: "0.8125rem"
    fontWeight: 500
    lineHeight: 1.4
  caption:
    fontFamily: "'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'PingFang SC', 'Hiragino Sans GB', 'Microsoft YaHei', sans-serif"
    fontSize: "0.75rem"
    fontWeight: 400
    lineHeight: 1.4
  mono:
    fontFamily: "'JetBrains Mono', 'Cascadia Code', ui-monospace, SFMono-Regular, Menlo, Consolas, monospace"
    fontSize: "0.8125rem"
    fontWeight: 400
    lineHeight: 1.5
rounded:
  xs: "2px"
  sm: "4px"
  md: "6px"
  lg: "8px"
  full: "9999px"
spacing:
  xs: "4px"
  sm: "8px"
  md: "12px"
  lg: "16px"
  xl: "20px"
  2xl: "24px"
components:
  button-primary:
    backgroundColor: "{colors.arco-blue}"
    textColor: "{colors.surface-white}"
    rounded: "{rounded.sm}"
    padding: "0 16px"
    height: "32px"
  button-primary-hover:
    backgroundColor: "{colors.arco-blue-hover}"
    textColor: "{colors.surface-white}"
    rounded: "{rounded.sm}"
  button-secondary:
    backgroundColor: "{colors.surface-white}"
    textColor: "{colors.ink-secondary}"
    rounded: "{rounded.sm}"
    padding: "0 16px"
    height: "32px"
  button-secondary-hover:
    backgroundColor: "{colors.surface-hover}"
    textColor: "{colors.arco-blue}"
    rounded: "{rounded.sm}"
  input-filled:
    backgroundColor: "{colors.control-fill}"
    textColor: "{colors.ink-primary}"
    rounded: "{rounded.sm}"
    padding: "0 12px"
    height: "32px"
  input-filled-focus:
    backgroundColor: "{colors.surface-white}"
    textColor: "{colors.ink-primary}"
    rounded: "{rounded.sm}"
  tag-light-primary:
    backgroundColor: "{colors.arco-blue-tint}"
    textColor: "{colors.arco-blue}"
    rounded: "{rounded.xs}"
    padding: "2px 8px"
  card-sheet:
    backgroundColor: "{colors.surface-white}"
    textColor: "{colors.ink-primary}"
    rounded: "{rounded.md}"
    padding: "16px 20px"
  sidebar-item-active:
    backgroundColor: "{colors.arco-blue}"
    textColor: "{colors.surface-white}"
    rounded: "{rounded.sm}"
    padding: "0 12px"
    height: "36px"
---

# Design System: DevingGo Admin Console

## Overview

**Creative North Star: "经典 Arco 填色工作台（Classic Arco Workbench）"**

DevingGo 管理控制台服务于长期高频操作权限、定时任务、配置、日志与监控的开发者和运维团队。视觉体系回归经典 Arco Design Pro 的冷静克制：左侧以暗岩深灰侧栏稳住导航重心，右侧以冷雾浅灰画布承托零阴影纯白工作纸，通过清晰的 `1px` 细边框与色阶分层建立秩序，而非依赖重阴影或装饰性渐变。

在核心交互上，系统保留 Arco 标志性的柔灰填充输入控件（聚焦时转为纯白底、极客蓝边框与柔和聚焦环），同时将次级操作按钮（如“重置”“取消”）明确收敛为白底细描边形态，从根本上消除“输入框与按钮撞脸”的歧义。每一页 CRUD、监控、配置与仪表盘均遵循同一套标尺（`1rem = 16px`、`4px / 6px` 几何圆角、单一图标库），确保内置系统页与 `devinggo-generator` 生成页视觉完全一致。

**Key Characteristics:**
- 暗岩侧栏 `#1D2129` 搭配极客蓝 `#165DFF` 高亮当前菜单，右侧工作区清爽明亮、零干扰。
- 浅色三层表面严格分层：冷雾画布 `#F5F6F8`、极细边框 `#E5E7EB`、纯白卡片 `#FFFFFF`，绝不发生画布与边框撞色。
- 柔灰填充输入框（`#F2F3F5`）与白底细描边次级按钮（`#FFFFFF` + `1px` 边）形态清晰分离。
- 扁平零阴影卡片（`box-shadow: none`），投影严格仅用于弹窗、抽屉与浮层菜单。
- 全站统一 `1rem = 16px` 与西文优先/等宽字体栈，杜绝小于 `12px` 的缩水文字与半像素字号。

## Colors

以极客蓝作为唯一品牌主强调色，搭配冷调中性灰构建清晰的亮/暗双主题工作台，语义色仅在状态反馈时克制出场。

### Primary
- **极客蓝 Arco Blue** (`#165dff`): 全站主强调色，专用于主操作按钮（新增、查询、保存）、暗色侧栏当前激活菜单、聚焦边框、Tab 激活指示条与文字链接。
- **极客蓝悬停 Arco Blue Hover** (`#4080ff`): 主按钮与主链接悬停态。
- **极客蓝按压 Arco Blue Active** (`#0e42d2`): 主按钮按压激活态。
- **极客蓝浅底 Arco Blue Tint** (`#e8f3ff`): 浅底分类标签、分页当前页胶囊与下拉选中态背景。
- **深色极客蓝 Arco Blue Dark** (`#3c7eff`): 深色模式下的主强调色，保持暗底上的清晰对比度。

### Secondary
- **状态绿 Success Green** (`#00b42a`) / **浅绿底 Success Tint** (`#e8ffea`): 正常、启用、成功运行状态标签与提示。
- **警示橙 Warning Amber** (`#ff7d00`) / **浅橙底 Warning Tint** (`#fff7e8`): 警告、回收站提示横幅与待处理状态。
- **危险红 Danger Red** (`#f53f3f`) / **浅红底 Danger Tint** (`#ffece8`): 失败、禁用、删除确认与错误校验反馈。

### Neutral
- **暗岩侧栏 Sidebar Obsidian** (`#1d2129`) / **暗岩悬停 Sidebar Obsidian Hover** (`#2b2f3a`): 左侧半暗色导航栏底色与悬停态。
- **冷雾画布 Canvas Mist** (`#f5f6f8`): 浅色模式主内容区背景画布，与纯白卡片和浅灰边框形成稳定层次。
- **纯白工作纸 Surface White** (`#ffffff`) / **轻雾悬停 Surface Hover** (`#f7f8fa`): 卡片、统一 CRUD 工作纸、顶栏、表格行与表格行悬停底色。
- **柔灰控件底 Control Fill** (`#f2f3f5`) / **柔灰悬停 Control Fill Hover** (`#e5e6eb`): 输入框、选择器默认填充底色以及表头背景色。
- **极细边框 Border Hairline** (`#e5e7eb`) / **控件描边 Border Control** (`#c9cdd4`): 卡片/工作纸边界、表格分隔线与次级描边按钮、未选中复选框描边。
- **主墨色 Ink Primary** (`#1d2129`): 标题、正文与表格主数据文字。
- **次墨色 Ink Secondary** (`#4e5969`): 表单标签、次级按钮文字与辅助信息。
- **占位灰 Ink Placeholder** (`#5c6878`): 输入框占位符与弱提示文字，在 `#f2f3f5` 底色上对比度达标（≥ 4.5:1）。
- **禁用灰 Ink Disabled** (`#c9cdd4`): 禁用态文字与图标。
- **深色模式中性层**: 深色画布 `#17171a`、深色表面 `#232324`、深色控件填充 `#2e2e30`、深色细边框 `#333335`。

### Named Rules
**The One Accent Rule.** 实心极客蓝（`#165dff`）严格仅用于主 CTA 按钮、暗色侧栏当前选中项与开关开启态；表格分类标签、统计 KPI 与装饰元素一律禁止使用实心品牌色或彩虹多色。

**The Three-Step Light Surface Rule.** 浅色模式必须维持“画布 `#f5f6f8` ≠ 边框 `#e5e7eb` ≠ 工作纸 `#ffffff`”三层色差，任何页面不得将画布色设成与边框同值。

## Typography

**Display Font:** Inter（fallback: `-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'PingFang SC', 'Hiragino Sans GB', 'Microsoft YaHei', sans-serif`）
**Body Font:** Inter（同上西文优先、中文回退栈，确保 Windows 下英文字母与数字由 Segoe UI / Inter 渲染，中文由微软雅黑/苹方清晰承接）
**Label/Mono Font:** JetBrains Mono（fallback: `'Cascadia Code', ui-monospace, SFMono-Regular, Menlo, Consolas, monospace`）

**Character:** 冷静、锐利、高密度可读的工程无衬线体系；西文优先排布消除 Windows 微软雅黑渲染英文数字发挤发虚的问题，技术标识符全面启用等宽字体与表格等宽数字。

### Hierarchy
- **Headline** (`600`, `20px / 1.25rem`, `line-height: 1.4`, `-0.01em`): 页面主标题、核心 KPI 指标数字（配合 `tabular-nums`）。
- **Title** (`500`, `16px / 1rem`, `line-height: 1.5`, `-0.01em`): 弹窗/抽屉标题、区块卡片标题。
- **Body** (`400`, `14px / 0.875rem`, `line-height: 1.5`): 全局正文、表格单元格、输入框文字、标准按钮文字与侧栏菜单项。
- **Label** (`500`, `13px / 0.8125rem`, `line-height: 1.4`): 表头文字、表单字段标签、卡片副标题与元数据说明。
- **Mono** (`400`, `13px / 0.8125rem`, `line-height: 1.5`): Cron 表达式、API 路由、JSON 日志 `<pre>`、IP 地址、数据库表名与代码片段。

### Named Rules
**The 16px Root Rule.** 根元素 `html` 基准字号固定为 `16px`（`theme.fontSize: 16`），确保 Tailwind `rem` 与 TDesign `px` 共用同一整数标尺；全站禁止出现低于 `12px` 的功能文字，禁止使用 `13.5px` 等半像素字号。

**The Tabular & Mono Data Rule.** 所有表格、KPI 卡片、监控指标与时间戳必须启用 `font-variant-numeric: tabular-nums`；所有机器可读字符串（Cron、路由、JSON、表名、版本号）必须使用等宽字体。

## Layout

后台采用经典桌面优先 Operate 布局（主力适配 `1280px–1920px`，兼容 `768px` 及以上断点折行），空间网格严格对齐 `4px / 8px` 节奏（`spacing`: `4 / 8 / 12 / 16 / 20 / 24px`）：

- **壳层框架（App Shell）**：左侧固定 `220px` 暗色侧栏（可折叠）+ 顶部 `50px` 浅色页头（面包屑、全局搜索 `Ctrl K`、通知、语言/主题与独立用户头像）+ 保留 `38px` 多标签栏（Tabbar）。顶栏与标签栏去除重复刷新按钮，全屏仅在数据区工具栏保留单一明确的刷新操作。
- **页面容器**：主内容画布内边距 `16px`（`1rem`），区块间距 `16px`。
- **统一 CRUD 工作纸（`.dg-crud-sheet`）**：筛选栏（`padding: 16px 20px`）+ 操作工具栏 + 数据表格 + 底部固定分页整合在同一张纯白卡片内；筛选区采用响应式 4 列网格（`grid-cols-1 sm:grid-cols-2 xl:grid-cols-4`），统一 `label-width: 80px`，操作按钮固定右对齐在同行末尾，超过 3 个筛选条件支持展开/收起并全量支持回车触发查询。保留全量数据列，同时在少量数据时收紧表体高度避免 450px 空白断层。
- **二级页面布局**：单列系统配置表单控件限制最大宽度 `560px`；监控页取消 `<Card>` 套 `<Card>` 多层嵌套，左侧树形面板不叠加双重内边距。

## Elevation & Depth

本系统采用 **默认完全扁平（Flat-By-Default）** 哲学：常态页面内容、卡片、工作纸与侧边树全部零投影（`box-shadow: none`），完全依靠冷雾画布 `#f5f6f8`、纯白表面 `#ffffff` 与 `1px` 极细边框 `#e5e7eb` 建立清晰的空间层级。阴影仅保留给脱离文档流的瞬态浮层（下拉菜单、弹窗、抽屉）以及输入聚焦态反馈。

### Shadow Vocabulary
- **Overlay Popup** (`box-shadow: 0 4px 10px rgba(0, 0, 0, 0.10)`): 下拉选择框、气泡确认框与右键菜单。
- **Overlay Dialog** (`box-shadow: 0 4px 16px rgba(0, 0, 0, 0.12)`；深色模式 `0 8px 28px rgba(0, 0, 0, 0.45)`): 居中模态弹窗。
- **Overlay Drawer** (`box-shadow: -4px 0 16px rgba(0, 0, 0, 0.08)`): 右侧滑出抽屉。
- **Focus Ring** (`box-shadow: 0 0 0 2px rgba(22, 93, 255, 0.16)`；深色模式 `0 0 0 2px rgba(60, 126, 255, 0.28)`): 输入框与可聚焦控件的键盘/点击聚焦环。

### Named Rules
**The Flat-By-Default Rule.** 所有静态页面卡片（仪表盘、工作台、个人中心、系统配置、监控面板、CRUD 工作纸）必须保持 `box-shadow: none`，禁止添加悬停浮起阴影或装饰性渐变条。

## Shapes

坚持 Arco Design Pro 的利落工业几何圆角体系，通过 `theme.radius: '0.375'`（`6px`）对齐 Tailwind 与 TDesign，全站只允许以下圆角阶梯：

- **微圆角 (`2px`)**：状态标签（Tag）与小型徽章。
- **标准控件圆角 (`4px`)**：按钮、输入框、选择器、数字步进器、表格滚动容器、下拉选项与侧栏选中胶囊。
- **工作纸与容器圆角 (`6px`)**：所有卡片、`.dg-crud-sheet`、侧边树面板、弹窗与抽屉容器。
- **大型展示卡片 (`8px`)**：仅用于登录页等独立大容器。
- **正圆 (`9999px`)**：用户头像与状态圆点。

## Components

所有组件遵循统一交互态（default / hover / focus-visible / active / disabled / loading），状态过渡统一 `150ms–200ms`（`cubic-bezier(0.4, 0, 0.2, 1)`），不添加无意义的入场动效。全站图标收敛为单一线性图标风格，避免同屏混用不同描边粗细。

### Buttons
克制且层级分明的操作触发器，严格区分主操作与次级操作。
- **Shape:** 标准控件圆角（`4px`），默认高度 `32px`，水平内边距 `16px`，`14px` 常规字重。
- **Primary:** 极客蓝实心填充（`#165dff`）+ 纯白文字（`#ffffff`）；悬停切换 `#4080ff`，按压切换 `#0e42d2`。
- **Secondary (Outline):** 纯白底（`#ffffff`）+ `1px solid #c9cdd4` 清晰描边 + 次墨色文字（`#4e5969`）；用于“重置”“取消”“导出”等次级操作，彻底区别于 `#f2f3f5` 柔灰填充输入框。悬停切换浅雾底 `#f7f8fa`、极客蓝描边与文字。
- **Danger / Link / Ghost:** 删除确认按钮使用危险红 `#f53f3f`；表格行内操作优先使用轻量文字按钮，超过 3 项时收拢至“更多”下拉菜单。

### Chips
用于状态与分类扫描的轻量徽章，绝不喧宾夺主。
- **Style:** 统一采用 `variant="light"` 浅底色模式（`2px` 圆角、`2px 8px` 内边距、无重边框），例如分类标签使用 `#e8f3ff` 底 + `#165dff` 字，成功状态使用 `#e8ffea` 底 + `#00b42a` 字，告警使用 `#fff7e8` 底 + `#ff7d00` 字，失败使用 `#ffece8` 底 + `#f53f3f` 字。
- **State:** 严禁在表格列中使用实心 `#165dff` 标签与页面主按钮抢夺视觉权重。

### Cards / Containers
干净利落的纯白工作承载面。
- **Corner Style:** 统一 `6px` 圆角（Tailwind `rounded-lg` / TDesign `--td-radius-large`）。
- **Background:** 浅色 `#ffffff`，深色 `#232324`；嵌套子面板仅在必要时使用微灰底 `#f7f8fa`（禁止全局 `!important` 覆盖导致白卡套白卡）。
- **Shadow Strategy:** 零阴影（遵守 The Flat-By-Default Rule）。
- **Border:** `1px solid #e5e7eb`（深色 `#333335`）。
- **Internal Padding:** 标准 `16px 20px`（`padding: 16px 20px`）。

### Inputs / Fields
Arco 标志性的柔灰填充输入体验，聚焦时明确亮起。
- **Style:** 默认 `#f2f3f5` 柔灰填充 + `1px solid transparent`、`4px` 圆角、高度 `32px`、水平内边距 `12px`；占位符统一 `#5c6878`（保证 ≥ 4.5:1 对比度）。悬停加深至 `#e5e6eb`。
- **Focus:** 转为纯白底 `#ffffff` + `1px solid #165dff` 边框 + `2px` 聚焦环（`0 0 0 2px rgba(22, 93, 255, 0.16)`）。
- **Error / Disabled:** 错误态切换 `#f53f3f` 边框与浅红聚焦环；禁用态使用 `#f7f8fa` 底色与 `#c9cdd4` 文字。代码编辑器随亮/暗主题同步切换浅色/深色编辑器主题。

### Navigation
稳重的暗色侧栏与高效的多标签顶栏协作。
- **Dark Sidebar:** 固定 `220px` 宽、暗岩底色 `#1d2129`、菜单文字 `14px`；悬停切换 `#2b2f3a`；**当前激活叶子菜单必须呈现 `#165dff` 实心胶囊 + 纯白文字（`#ffffff`）**，父级展开目录文字提亮至纯白。顶部品牌名规范显示 `DevingGo`。
- **Header & Tabbar:** `50px` 纯白页头 + `38px` 轻快多标签栏（均以 `1px solid #e5e7eb` 分隔），用户默认头像与品牌 Logo 保持区分，顶栏与标签栏不堆叠重复刷新按钮。

### Unified CRUD Sheet
DevingGo 最高频的标志性容器（`.dg-crud-sheet`），将筛选表单、批量操作工具栏、回收站提示条（`CrudRecycleBanner`）、表头吸顶的数据表（`#f2f3f5` 表头 + 无斑马纹纯白行 + 悬停 `#f7f8fa`）与固定底部分页（当前页 `#e8f3ff` 浅蓝胶囊）融合成一整张 `6px` 圆角纯白工作纸。

## Do's and Don'ts

### Do:
- **Do** 始终保持 `html` 根字号 `16px` 与 `radius: '0.375'`（`6px`），让 Tailwind 与 TDesign 共用整数标尺。
- **Do** 保持浅色三层色差（画布 `#f5f6f8`、边框 `#e5e7eb`、卡片 `#ffffff`）与暗色侧栏 `#165dff` 蓝底白字激活态。
- **Do** 让柔灰填充输入框（`#f2f3f5`）与白底细描边次级按钮（`#ffffff` + `1px solid #c9cdd4`）成对出现，并保留 `2px` 输入聚焦环。
- **Do** 对全站所有 CRUD 筛选区采用统一的响应式 4 列网格、右对齐操作按钮、回车搜索与字段级占位符。
- **Do** 对表格数字、监控指标与日志/Cron/API 路由启用 `tabular-nums` 与等宽字体。

### Don't:
- **Don't** 将中文字体排在西文字体前面，或引入小于 `12px` / `13.5px` 半像素的碎裂字号。
- **Don't** 在同一页面混用不同卡片圆角、叠加卡片阴影/渐变条，或在监控页使用 6 色彩虹 KPI 与多层 `<Card>` 嵌套。
- **Don't** 在表格内使用实心 `#165dff` 标签与主按钮抢权重，或让输入框与“重置/取消”按钮共享完全相同的灰底无边框样式。
- **Don't** 在页头、标签栏、表格工具栏同时放置多个重复刷新图标，也不要移除 Tabbar 或擅自删减默认数据列。
- **Don't** 依赖海量 `!important` 覆盖层修补冲突，或在浅色模式下把代码编辑器硬编码成暗黑黑框。
