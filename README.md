# DevingGo 开发手册

此分支保存 Docusaurus 源稿及 GitHub Pages 发布文件。站点发布在 `https://devinggo.devinghub.com/`。应用代码位于 `dev` 分支。

在 `_manual` 目录执行 `npm ci`，使用 `npm start` 本地预览。编辑 `docs/` 的章节、`sidebars.js` 的目录和 `src/css/custom.css` 的品牌样式。执行 `npm run build`，检查构建成功后，在分支根目录运行 `./publish.ps1` 同步静态产物。审阅差异并提交到 `gh-pages` 即可更新分支。
