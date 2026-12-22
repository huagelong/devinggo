# DevingGo 官网与开发手册

GitHub Pages 从 `gh-pages` 分支根目录发布到 https://devinggo.devinghub.com/ 。应用开发在 `dev` 分支进行。

## 修改站点

在 `_manual` 目录执行 `npm ci` 和 `npm start` 预览。首页位于 `src/pages/index.jsx`，样式在同目录的 `index.module.css`。后台演示截图位于 `static/img/`，更新时请检查是否包含私人数据。

手册源稿在 `docs/`，目录在 `sidebars.js`。站点路由、中文本地搜索和旧链接跳转在 `docusaurus.config.js` 配置。首页为 `/`，手册入口为 `/docs/`。原有章节保留根路径跳转，新增章节只需发布在 `/docs/` 下，避免占用首页下的其他路径。

## 验证与发布

1. 在 `_manual` 执行 `npm run build`，再用 `npx docusaurus serve` 检查生产构建。搜索索引在构建时生成。
2. 检查首页截图切换、窄屏导航、深浅色、搜索「代码生成」及旧链接 `/setup/` 到 `/docs/setup/` 的跳转。
3. 回到分支根目录，用 PowerShell 7 执行 `./publish.ps1` 同步静态产物。脚本按 `_manual/published-files.txt` 清理旧产物。保留根目录的 CNAME 和 .nojekyll。
4. 检查差异，将源码和发布文件一起提交并推送至 `gh-pages`，核对 Pages 部署和线上页面。

桌面导航与首页预览区共用 `--site-content-width`，最大宽度 1120px。移动端沿用 Docusaurus 折叠菜单。
