---
name: DevingGo Admin Console
description: 面向开发者与运维人员的管理控制台，采用 SCRM 混合导航与紧凑数据表，表单使用 Arco 风格的填充控件。
colors:
  arco-blue: "#006be6"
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
  sidebar-obsidian: "#1c1e23"
  sidebar-obsidian-hover: "#2b2f3a"
  canvas-mist: "#f1f3f6"
  surface-white: "#ffffff"
  surface-hover: "#f7f8fa"
  control-fill: "#f2f3f5"
  control-fill-hover: "#e5e6eb"
  border-hairline: "#e5e7eb"
  border-control: "#c9cdd4"
  ink-primary: "#1c1e23"
  ink-secondary: "#4e5969"
  ink-placeholder: "#5c6878"
  ink-disabled: "#c9cdd4"
  dark-canvas: "#17171a"
  dark-surface: "#232324"
  dark-control: "#2e2e30"
  dark-border: "#333335"
typography:
  overview-metric-mobile:
    fontSize: "1.65rem"
    fontWeight: 600
  overview-metric-desktop:
    fontSize: "2.5rem"
    fontWeight: 600
  headline:
    fontFamily: "-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, 'Noto Sans', sans-serif"
    fontSize: "1.25rem"
    fontWeight: 600
    lineHeight: 1.4
    letterSpacing: "-0.01em"
  title:
    fontFamily: "-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, 'Noto Sans', sans-serif"
    fontSize: "1rem"
    fontWeight: 500
    lineHeight: 1.5
    letterSpacing: "-0.01em"
  body:
    fontFamily: "-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, 'Noto Sans', sans-serif"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: 1.5
  label:
    fontFamily: "-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, 'Noto Sans', sans-serif"
    fontSize: "0.875rem"
    fontWeight: 500
    lineHeight: 1.5
  caption:
    fontFamily: "-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, 'Noto Sans', sans-serif"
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
    rounded: "{rounded.lg}"
    padding: "0 12px"
    height: "32px"
  button-primary-hover:
    backgroundColor: "{colors.arco-blue-hover}"
    textColor: "{colors.surface-white}"
    rounded: "{rounded.lg}"
  button-secondary:
    backgroundColor: "{colors.surface-white}"
    textColor: "{colors.ink-primary}"
    rounded: "{rounded.lg}"
    padding: "0 12px"
    height: "32px"
  button-secondary-hover:
    backgroundColor: "{colors.surface-hover}"
    textColor: "{colors.ink-primary}"
    rounded: "{rounded.lg}"
  input-filled:
    backgroundColor: "{colors.control-fill}"
    textColor: "{colors.ink-primary}"
    rounded: "{rounded.md}"
    padding: "0 12px"
    height: "32px"
  input-filled-hover:
    backgroundColor: "{colors.control-fill-hover}"
    textColor: "{colors.ink-primary}"
    rounded: "{rounded.md}"
  input-filled-focus:
    backgroundColor: "{colors.surface-white}"
    textColor: "{colors.ink-primary}"
    rounded: "{rounded.md}"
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

**视觉参考：益学 SCRM 后台。**

DevingGo 使用深色模块导航、浅灰内容画布和白色工作区。列表以筛选、操作区、表格和分页组织高频工作。

表单采用填充式文本框与蓝色聚焦环。首页和监控使用同一组空间尺度、面板和控件，保留各自的信息层级。

**Key Characteristics:**
- 暗岩侧栏 `#1C1E23` 搭配炭灰 `#2E3033` 高亮当前菜单，右侧工作区清爽明亮、零干扰。
- 浅色三层表面严格分层：冷雾画布 `#F5F6F8`、极细边框 `#E5E7EB`、纯白卡片 `#FFFFFF`，绝不发生画布与边框撞色。
- 文本框与选择器统一采用浅灰填充，聚焦状态使用品牌蓝。
- 扁平零阴影卡片（`box-shadow: none`），投影严格仅用于弹窗、抽屉与浮层菜单。
- 全站统一 `1rem = 16px` 与西文优先/等宽字体栈，杜绝小于 `12px` 的缩水文字与半像素字号。

## Colors

以极客蓝作为唯一品牌主强调色，搭配冷调中性灰构建清晰的亮/暗双主题工作台，语义色仅在状态反馈时克制出场。

### Primary
- **极客蓝 Arco Blue** (`#006be6`): 全站主强调色，专用于主操作按钮（新增、查询、保存）、聚焦边框、Tab 激活指示条与文字链接。
- **极客蓝悬停 Arco Blue Hover** (`#4080ff`): 主按钮与主链接悬停态。
- **极客蓝按压 Arco Blue Active** (`#0e42d2`): 主按钮按压激活态。
- **极客蓝浅底 Arco Blue Tint** (`#e8f3ff`): 浅底分类标签、分页当前页胶囊与下拉选中态背景。
- **深色极客蓝 Arco Blue Dark** (`#3c7eff`): 深色模式下的主强调色，保持暗底上的清晰对比度。

### Secondary
- **状态绿 Success Green** (`#00b42a`) / **浅绿底 Success Tint** (`#e8ffea`): 正常、启用、成功运行状态标签与提示。
- **警示橙 Warning Amber** (`#ff7d00`) / **浅橙底 Warning Tint** (`#fff7e8`): 警告、回收站提示横幅与待处理状态。
- **危险红 Danger Red** (`#f53f3f`) / **浅红底 Danger Tint** (`#ffece8`): 失败、禁用、删除确认与错误校验反馈。

### Neutral
- **暗岩侧栏 Sidebar Obsidian** (`#1c1e23`) / **暗岩悬停 Sidebar Obsidian Hover** (`#2b2f3a`): 左侧半暗色导航栏底色与悬停态。
- **冷雾画布 Canvas Mist** (`#f1f3f6`): 浅色模式主内容区背景画布，与纯白卡片和浅灰边框形成稳定层次。
- **纯白工作纸 Surface White** (`#ffffff`) / **轻雾悬停 Surface Hover** (`#f7f8fa`): 卡片、统一 CRUD 工作纸、顶栏、表格行与表格行悬停底色。
- **中性填充**：用于表头、状态背景和禁用控件。
- **极细边框 Border Hairline** (`#e5e7eb`) / **控件描边 Border Control** (`#c9cdd4`): 卡片/工作纸边界、表格分隔线与次级描边按钮、未选中复选框描边。
- **主墨色 Ink Primary** (`#1c1e23`): 标题、正文与表格主数据文字。
- **次墨色 Ink Secondary** (`#4e5969`): 表单标签、次级按钮文字与辅助信息。
- **占位灰 Ink Placeholder** (`#5c6878`): 输入框占位符与弱提示文字，在 `#f2f3f5` 底色上对比度达标（≥ 4.5:1）。
- **禁用灰 Ink Disabled** (`#c9cdd4`): 禁用态文字与图标。
- **深色模式中性层**: 深色画布 `#17171a`、深色表面 `#232324`、深色控件填充 `#2e2e30`、深色细边框 `#333335`。

### Named Rules
**The One Accent Rule.** 实心极客蓝（`#006be6`）严格仅用于主 CTA 按钮与开关开启态；表格分类标签、统计 KPI 与装饰元素一律禁止使用实心品牌色或彩虹多色。

**The Three-Step Light Surface Rule.** 浅色模式必须维持“画布 `#f1f3f6` ≠ 边框 `#e5e7eb` ≠ 工作纸 `#ffffff`”三层色差，任何页面不得将画布色设成与边框同值。

## Typography

**界面字体**沿用 SCRM 系统字体栈，Windows 优先 Segoe UI，中文由系统回退。
**Label/Mono Font:** JetBrains Mono（fallback: `'Cascadia Code', ui-monospace, SFMono-Regular, Menlo, Consolas, monospace`）

**Character:** 冷静、锐利、高密度可读的工程无衬线体系；西文优先排布消除 Windows 微软雅黑渲染英文数字发挤发虚的问题，技术标识符全面启用等宽字体与表格等宽数字。

### Hierarchy
- **Headline** (`600`, `20px / 1.25rem`, `line-height: 1.4`, `-0.01em`): 页面主标题、核心 KPI 指标数字（配合 `tabular-nums`）。
- **Title** (`500`, `16px / 1rem`, `line-height: 1.5`, `-0.01em`): 弹窗/抽屉标题、区块卡片标题。
- **Body** (`400`, `14px / 0.875rem`, `line-height: 1.5`): 全局正文、输入框文字、侧栏菜单项与普通页签。
- **Label** (`500`, `13px / 0.8125rem`, `line-height: 1.4`): 卡片副标题与元数据说明。
- **Mono** (`400`, `13px / 0.8125rem`, `line-height: 1.5`): Cron 表达式、API 路由、JSON 日志 `<pre>`、IP 地址、数据库表名与代码片段。

### Named Rules
**The 16px Root Rule.** 根元素 `html` 基准字号固定为 `16px`（`theme.fontSize: 16`），确保 Tailwind `rem` 与 TDesign `px` 共用同一整数标尺；全站禁止出现低于 `12px` 的功能文字，禁止使用 `13.5px` 等半像素字号。

**The Tabular & Mono Data Rule.** 所有表格、KPI 卡片、监控指标与时间戳必须启用 `font-variant-numeric: tabular-nums`；所有机器可读字符串（Cron、路由、JSON、表名、版本号）必须使用等宽字体。

## Layout

后台采用经典桌面优先 Operate 布局（主力适配 `1280px–1920px`，兼容 `768px` 及以上断点折行），空间网格严格对齐 `4px / 8px` 节奏（`spacing`: `4 / 8 / 12 / 16 / 20 / 24px`）：

- **壳层框架（App Shell）**：左侧固定 `224px` 暗色侧栏（可折叠）+ 顶部 `50px` 深色模块导航页头（面包屑、全局搜索 `Ctrl K`、通知、语言/主题与独立用户头像）+ 保留 `38px` 多标签栏（Tabbar）。顶栏与标签栏去除重复刷新按钮，全屏仅在数据区工具栏保留单一明确的刷新操作。
- **页面容器**：主内容画布内边距 `16px`（`1rem`），区块间距 `16px`。
- **列表**：筛选和结果间隔 12px。结果区内边距 8px。工具栏左侧显示当前页面名称，右侧排列业务操作、刷新及列设置。
- **表单行距**：表单内部的网格用 `gap` 分隔字段。个人资料、安全设置等纵向表单使用 TDesign 默认行距，为校验提示和保存按钮保留空间。
- **二级页面布局**：单列系统配置表单控件限制最大宽度 `560px`；监控页取消 `<Card>` 套 `<Card>` 多层嵌套，左侧树形面板不叠加双重内边距。

## Elevation & Depth

本系统采用 **默认完全扁平（Flat-By-Default）** 哲学：常态页面内容、卡片、工作纸与侧边树全部零投影（`box-shadow: none`），完全依靠冷雾画布 `#f1f3f6`、纯白表面 `#ffffff` 与 `1px` 极细边框 `#e5e7eb` 建立清晰的空间层级。阴影仅保留给脱离文档流的瞬态浮层（下拉菜单、弹窗、抽屉）以及输入聚焦态反馈。

### Shadow Vocabulary
- **Overlay Popup** (`box-shadow: 0 4px 10px rgba(0, 0, 0, 0.10)`): 下拉选择框、气泡确认框与右键菜单。
- **Overlay Dialog** (`box-shadow: 0 4px 16px rgba(0, 0, 0, 0.12)`；深色模式 `0 8px 28px rgba(0, 0, 0, 0.45)`): 居中模态弹窗。
- **Overlay Drawer** (`box-shadow: -4px 0 16px rgba(0, 0, 0, 0.08)`): 右侧滑出抽屉。
- **Focus Ring** (`box-shadow: 0 0 0 2px rgba(22, 93, 255, 0.16)`；深色模式 `0 0 0 2px rgba(60, 126, 255, 0.28)`): 输入框与可聚焦控件的键盘/点击聚焦环。

### Named Rules
**The Flat-By-Default Rule.** 所有静态页面卡片（仪表盘、工作台、个人中心、系统配置、监控面板、CRUD 工作纸）必须保持 `box-shadow: none`，禁止添加悬停浮起阴影或装饰性渐变条。

## Shapes

主题基础圆角为 8px，常用输入控件为 6px。

- **微圆角 (`2px`)**：状态标签（Tag）与小型徽章。
- **标准控件圆角 (`6px`)**：输入框与选择器。
- **容器圆角 (`8px`)**：工作区、侧树和弹窗。

- **正圆 (`9999px`)**：用户头像与状态圆点。

## Components

所有组件遵循统一交互态（default / hover / focus-visible / active / disabled / loading），状态过渡统一 `150ms–200ms`（`cubic-bezier(0.4, 0, 0.2, 1)`），不添加无意义的入场动效。全站图标收敛为单一线性图标风格，避免同屏混用不同描边粗细。

### Buttons
克制且层级分明的操作触发器，严格区分主操作与次级操作。
- **Shape:** 标准按钮圆角 `8px`，高度 `32px`，水平内边距 `12px`，字号 `13px`。主操作字重 `500`，次操作 `400`。
- **Primary:** 极客蓝实心填充（`#006be6`）+ 纯白文字（`#ffffff`）；悬停切换 `#4080ff`，按压切换 `#0e42d2`。
- **Secondary (Outline):** 纯白底（`#ffffff`）+ `1px solid #c9cdd4` 清晰描边 + 主墨色文字（`#1c1e23`）；用于“重置”“取消”“导出”等次级操作。悬停切换浅雾底 `#f7f8fa`、中性灰描边与深色文字。
- **Danger / Link / Ghost:** 删除确认按钮使用危险红 `#f53f3f`；表格行内操作优先使用轻量文字按钮，超过 3 项时收拢至“更多”下拉菜单。

### Chips
用于状态与分类扫描的轻量徽章，绝不喧宾夺主。
- **Style:** 统一采用 `variant="light"` 浅底色模式（`2px` 圆角、`2px 8px` 内边距、无重边框），例如分类标签使用 `#e8f3ff` 底 + `#006be6` 字，成功状态使用 `#e8ffea` 底 + `#00b42a` 字，告警使用 `#fff7e8` 底 + `#ff7d00` 字，失败使用 `#ffece8` 底 + `#f53f3f` 字。
- **State:** 严禁在表格列中使用实心 `#006be6` 标签与页面主按钮抢夺视觉权重。

### Cards / Containers
干净利落的纯白工作承载面。
- **Corner Style:** 统一 `8px` 圆角（Tailwind `rounded-lg` / TDesign `--td-radius-large`）。
- **Background:** 浅色 `#ffffff`，深色 `#232324`；嵌套子面板仅在必要时使用微灰底 `#f7f8fa`（禁止全局 `!important` 覆盖导致白卡套白卡）。
- **Shadow Strategy:** 零阴影（遵守 The Flat-By-Default Rule）。
- **Border:** `1px solid #e5e7eb`（深色 `#333335`）。
- **Internal Padding:** 标准 `16px 20px`（`padding: 16px 20px`）。

### Inputs / Fields
文本框、选择器与日期区间共用品牌色焦点环。
- **Style:** 单行文本框、文本域、下拉选择器和日期时间控件默认使用 `#f2f3f5` 填充和透明边框，悬停加深为 `#e5e6eb`。深色模式分别使用 8% 和 12% 白色叠加。日期区间在同一个背景中显示起止值。
- **Focus:** 转为主题表面色（浅色 `#ffffff`） + `1px solid #006be6` 边框 + `2px` 聚焦环（`0 0 0 2px rgba(22, 93, 255, 0.16)`）。
- **Error / Disabled:** 错误态切换 `#f53f3f` 边框与浅红聚焦环；禁用态使用 `#f7f8fa` 底色与 `#c9cdd4` 文字。代码编辑器随亮/暗主题同步切换浅色/深色编辑器主题。

表单适配器的 `InputNumber` 默认使用 `theme="column"`。直接引用的数字框也使用这个属性，右侧上下箭头用于增减。代码生成器的数值配置和表格排序沿用同款填充。表格排序列使用 TDesign 官方 `InputNumber`，采用 `small` 尺寸和 `column` 按钮布局。后台所有数字输入框的箭头尺寸、位置、颜色和显隐均由 TDesign 管理，页面按布局设置控件宽度。在 CRUD 表格单元格内悬停验证上下箭头，列表按钮的统一高度须排除数字框内部按钮。

### Navigation
稳重的暗色侧栏与高效的多标签顶栏协作。
- **Dark Sidebar:** 固定 `224px` 宽、暗岩底色 `#1c1e23`、菜单文字 `14px`；悬停切换 `#2b2f3a`；**当前激活叶子菜单必须呈现 `#2e3033` 圆角底色 + 纯白文字（`#ffffff`）**，父级展开目录文字提亮至纯白。顶部品牌名规范显示 `DevingGo`。
- **Header & Tabbar:** `50px` 深色模块页头 + `38px` Chrome 风格多标签栏（均以 `1px solid #e5e7eb` 分隔），用户默认头像与品牌 Logo 保持区分，顶栏与标签栏不堆叠重复刷新按钮。

### Unified CRUD Sheet
列表保留回收站提示、吸顶表头和底部分页。表体使用浅色交替行，选中态优先，固定列保持不透明。

## Do's and Don'ts

### Do:
- **Do** 始终保持 `html` 根字号 `16px` 与 `radius: '0.5'`（`8px`），让 Tailwind 与 TDesign 共用整数标尺。
- **Do** 保持浅色三层色差（画布 `#f1f3f6`、边框 `#e5e7eb`、卡片 `#ffffff`）与暗色侧栏 `#2e3033` 灰底白字激活态。
- **Do** 保留文本框的键盘聚焦环。
- **Do** 按可用容器宽度排列三列、两列或单列筛选项。
- **Do** 对表格数字、监控指标与日志/Cron/API 路由启用 `tabular-nums` 与等宽字体。

### Don't:
- **Don't** 将中文字体排在西文字体前面，或引入小于 `12px` / `13.5px` 半像素的碎裂字号。
- **Don't** 在同一页面混用不同卡片圆角、叠加卡片阴影/渐变条，或在监控页使用 6 色彩虹 KPI 与多层 `<Card>` 嵌套。
- **Don't** 在表格内使用实心 `#006be6` 标签与主按钮抢权重，或让输入框与“重置/取消”按钮共享完全相同的灰底无边框样式。
- **Don't** 在页头、标签栏、表格工具栏同时放置多个重复刷新图标，也不要移除 Tabbar 或擅自删减默认数据列。
- **Don't** 依赖海量 `!important` 覆盖层修补冲突，或在浅色模式下把代码编辑器硬编码成暗黑黑框。

### 分析首页 `/analytics`

运行概览使用一张白底报表（深色模式使用卡片主题色）。页首并排展示今日登录、新增用户、操作和附件，累计值紧随各项指标。宽屏下登录趋势与公告按 2:1 分栏。内容区窄于 680px 时公告移到图表下方，窄于 520px 时指标按两列排列。

登录趋势默认近 7 天，可切换到 10 天或 30 天。页头刷新同时更新指标、趋势和公告，各区域独立显示加载、失败及重试状态。公告展示当前用户收到的最新三条公告，点击标题可原位展开正文；消息中心提供完整收件列表。快捷入口按可访问菜单展示。

### 个人设置与监控

个人设置页内的两组页签以灰色底和白色选中项区分。身份区显示昵称、角色和账号。日志按日期分组，时间使用等宽数字，登录失败时可展开接口提供的原因。

服务器资源按同一次采样展示 CPU、内存和各磁盘。队列状态旁显示快照时间，处理量与失败量按今日和累计区分。定时任务日志总数按日志创建日期统计，日期区间包含首尾两天。

账号设置横向铺满内容区，沿用页面公共边距。页面从通栏身份栏开始，下方资料和活动并排布局，窄屏上下排列。资料字段宽屏两列、窄屏单列。保存与撤销放在表单底部，账号活动独立显示最近的记录。

工作台四页共用 16px 面板间距、8px 圆角与细边框。概览使用指标面板、趋势面板和公告面板，个人信息将身份、资料与活动分区。消息类别使用横向下划线页签。概览顶部展示日期、刷新与指标，快捷入口采用紧凑身份栏、四列功能目录和并排的消息与公告，随可用宽度切换为两列或单列，消息中心使用横向分类，筛选和列表共用同一工作区。

工作区面板至少填满可用内容高度，底部沿用页面公共边距。概览趋势图随剩余高度伸展，长内容随页面滚动。

普通列表和生成模板共用 `dg-list-page` 与 `dg-grid-toolbar`。部门树与结果之间保留 16px，桌面端用户页的树约占四分之一，窄屏移至列表上方。

角色列表的名称、标识、数据范围、备注和时间左对齐。常规列表仅含内置超级管理员时省略操作列，回收站保留恢复和永久删除入口。

浅色页签栏通栏白底，活动页签使用主色 15% 浅蓝底，画布为 `#f1f3f6`。列表筛选标签为 14px / 500，表头为 13px / 700，表体为 13px / 400。表头列间使用 1px × 20px 居中短线。

宽表在表头上方显示 10px 高的圆角横向滚动条，顶部与表体双向同步。列宽总和小于或等于可用宽度时收起。

维护字典数据弹窗的回收站入口使用图标，进入后切换为返回图标，悬停显示相应操作名称。维护字典数据弹窗复用列表筛选区。四个字段使用 14px 中等字重标签，宽屏右对齐并省略冒号，窄屏时移至输入框上方。

列表与生成模板使用 `CrudFilterActions` 承载筛选操作。操作区独占末行并靠右，与输入框右边缘对齐。重置在左，搜索在右，两键至少 64px 宽、32px 高，间距 12px。

CRUD、监控和弹窗中的 TDesign 表格共用 13px 字号、700 字重表头、主题底色、列间分隔线和交替行底色。

数据表右上角统一使用 `CrudToolbar` 的刷新、全屏和列配置。独立表、弹窗与监控子表通过 `CrudTableFrame` 连接各自的列定义和刷新函数。工具图标从左到右依次为全屏、刷新、列配置。同一张表只保留一个刷新入口，例如「部门领导管理」在表格工具栏刷新列表，业务操作栏用于添加领导和删除所选。监控页的页级刷新用于同时更新指标与多个数据集。

后台首屏采用应用内的 DG 加载模板。`make ui.build` 同步构建产物到本地静态发布目录，Go 服务在编译时嵌入前端产物。

后台业务弹窗以菜单管理的「新增菜单」为基准，复用 `useVbenModal`。标题栏提供全屏和关闭，正文按内容选择宽度，提交操作位于底部右侧，取消在前、主操作在后。
