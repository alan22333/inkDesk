InkDesk 墨案 — Linux 使用说明（实验性）

这个压缩包里的 inkdesk 是单个可执行文件，本地优先，不会上传你的博客文件。

运行前请确认：
1. 系统具备 GTK 4 与 WebKitGTK 6.0（Ubuntu 24.04+ / Debian 13+ / Fedora 41+ 等较新发行版）。
   Ubuntu / Debian: sudo apt install libgtk-4-1 libwebkitgtk-6.0-4
   Fedora:          sudo dnf install gtk4 webkitgtk6.0
2. 管理 Hexo / Docusaurus / VitePress / Astro / Eleventy 站点需要 Node.js 20+；Hugo 站点需要 hugo 命令；Jekyll 站点需要 Ruby 与 Jekyll。
3. 管理 Git 仓库需要 git 命令；准备一个博客的副本目录进行试用。

运行：
  chmod +x inkdesk
  ./inkdesk
  ./inkdesk /path/to/your-blog   # 直接打开指定博客目录

Linux 版本尚未在桌面环境完整验证，欢迎在 GitHub Issues 反馈发行版、桌面环境与现象。
