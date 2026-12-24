# InkDesk Clip（浏览器剪藏扩展）

把当前网页转换成 Markdown 草稿，直接写入正在运行的 InkDesk 站点的草稿目录。

## 安装（Chrome / Edge）

1. 启动 InkDesk 并打开一个博客站点（本地剪藏服务监听 `http://127.0.0.1:4777`）。
2. 浏览器地址栏打开 `chrome://extensions`（Edge：`edge://extensions`），开启右上角「开发者模式」。
3. 点击「加载已解压的扩展程序」，选择本目录 `extensions/chrome-clip`。
4. 打开任意文章页，点击工具栏的 InkDesk Clip 图标；成功后图标显示 ✓，InkDesk 草稿箱会出现一篇新草稿。

也可以使用 InkDesk 内的「导入」对话框：直接输入网页 URL 剪藏、从本地 Markdown / Obsidian 文件夹导入，或把剪贴板文本存为草稿。

## 说明

- 只接受发往 `127.0.0.1:4777` 的请求，数据不会离开本机；InkDesk 未运行或没有打开站点时剪藏会失败（图标显示 !）。
- 扩展优先提取 `<article>` / `<main>` 正文，自动转成 Markdown，并把来源 URL 写入 Front Matter 的 `source` 字段。
