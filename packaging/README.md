# 打包与分发模板

这个目录放的是把 InkDesk 发布到常见包管理器的模板，当前对应 **v0.2.0** 的已发布资产。它们还没有提交到 Homebrew / Scoop / winget 的官方仓库，需要由维护者按下面的步骤发布（或先创建自己的 tap / bucket）。

## 自动构建

打上 `v*` 标签（例如 `v0.3.0`）后，[`.github/workflows/release.yml`](../.github/workflows/release.yml) 会自动：

- macOS arm64（`macos-14`）与 macOS x64（`macos-15-intel`）打包为 `InkDesk-<版本>-macOS-arm64.zip` / `InkDesk-<版本>-macOS-x64.zip`；
- Windows x64 打包为 `InkDesk-<版本>-Windows-x64.zip`（内含 exe 与 `README-Windows.txt`）；
- Linux x64 打包为 `InkDesk-<版本>-Linux-x64.tar.gz`（实验性，见 `linux/README-Linux.txt`）；
- 生成 `SHA256SUMS.txt` 并创建 / 更新 GitHub Release。

也可以在 Actions 页面手动触发 `Release` 工作流：只构建并上传 workflow artifacts，不会创建 Release，适合发版前验证。

## Homebrew Cask

模板：[`homebrew/Casks/inkdesk.rb`](homebrew/Casks/inkdesk.rb)（当前仅 Apple Silicon，因为 v0.2.0 只有 arm64 资产）。

最省事的方式是建一个 tap 仓库：

1. 创建仓库 `alan22333/homebrew-tap`，把 `homebrew/Casks/inkdesk.rb` 放到 `Casks/inkdesk.rb`。
2. 用户安装：`brew install --cask alan22333/tap/inkdesk`。
3. 新版本发布后更新 `version`、`sha256` 与 url 中的版本号；有 Intel 资产后可拆分 `on_arm` / `on_intel`。

如果希望进入官方 `homebrew/cask`，需要 Apple 开发者签名并公证（目前未做），并且提交 PR 到 [Homebrew/homebrew-cask](https://github.com/Homebrew/homebrew-cask)。

## Scoop

模板：[`scoop/inkdesk.json`](scoop/inkdesk.json)（Windows x64，含 `autoupdate`）。

- 自建 bucket：创建仓库 `alan22333/scoop-bucket`，把 JSON 放到 `bucket/inkdesk.json`，用户执行 `scoop bucket add alan22333 https://github.com/alan22333/scoop-bucket && scoop install inkdesk`。
- 或向 [ScoopInstaller/Extras](https://github.com/ScoopInstaller/Extras) 提交 manifest。新版本发版后更新 `version`、`hash` 与 URL；Scoop 的 `checkver` 可自动发现后续 GitHub Release。

## winget

模板：[`winget/`](winget/) 下的三个 manifest（version / installer / defaultLocale，`en-US` 与 `zh-CN`）。

```powershell
# 本地校验（需要 winget）
winget validate --manifest packaging/winget

# 向社区仓库提交
wingetcreate submit --token <github-token> packaging/winget
```

新版本发布后，用 `wingetcreate update alan22333.InkDesk --version <版本> --urls <新 zip 地址> --submit` 更新即可（需要维护者自己的 GitHub token）。

## Linux

目前 release 工作流产出可移植的 `tar.gz`（内含可执行文件与 `README-Linux.txt`），依赖 GTK 4 + WebKitGTK 6.0。AppImage / deb 的模板在 `build/linux/` 里已经具备，等 Linux 桌面验证通过后可以接入工作流；AUR / Flathub 同样需要先完成这一步。

## 其他分发入口

- Release 资产、README 中的下载表格与自动更新提示始终是主渠道。
- Chrome / Edge 扩展 `extensions/chrome-clip` 可以单独打包提交到扩展商店，作为剪藏入口的流量来源。
