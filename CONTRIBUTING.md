# Contributing to InkDesk

感谢你愿意参与 InkDesk（墨案）。无论是一个引擎适配器、一个 bug 修复、一段文案，还是补充文档，都很有帮助。

English summary: contributions are welcome in Chinese or English. Please keep changes focused, run the Go and frontend checks below, and preserve the project's safety rules (no shell execution, paths confined to the site root, backup + atomic writes, both UI languages updated).

## 开始之前

- 先看看 [Issues](https://github.com/alan22333/inkDesk/issues) 和 [Discussions](https://github.com/alan22333/inkDesk/discussions)，避免重复工作；较大的功能建议先开一个 issue 或 discussion 对齐范围。
- 安全相关问题请不要公开提交 issue，按 [SECURITY.md](SECURITY.md) 私密报告。
- 测试时请使用博客的**副本目录**，不要直接在正在使用的博客上做破坏性尝试。

## 开发环境

前置：Go 1.26+、Node.js 20+、Wails v3.1.0 CLI（`go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0`，确保 `wails3 version` 为 v3.1.0）。

```sh
npm --prefix frontend install
wails3 generate bindings -ts -i -clean=true   # 修改 Go 服务方法签名后重新生成
wails3 dev                                    # 开发模式
```

`frontend/bindings/` 由 Wails 生成、已加入 `.gitignore`，不要手工编辑或提交。

## 测试与检查

提交前请在仓库根目录跑完：

```sh
gofmt -l .                       # 应为空
go vet ./internal/... .
go test ./... -count=1

cd frontend
npx tsc --noEmit
npx vitest run
npm run build
```

涉及并发或缓存的改动建议再跑一次 `go test -race ./internal/... -count=1`。端到端测试 `TestE2ECopy` 需要按 `internal/service/e2e_test.go` 顶部说明准备博客副本，不是每次提交的必须项。

## 代码约定

- **安全边界**：命令直接执行，不经过 shell；前端传入的路径一律限定在站点根目录内；写文件遵循「备份 → 临时文件 → 原子替换」；删除进回收站或备份回收站；Git 只做非破坏性操作。
- **引擎适配**：新引擎实现 `internal/engine/engine.go` 的接口，可选能力用可选接口表达；不要为了某个引擎改坏其它引擎的通用逻辑。参考 [docs/adapters.md](docs/adapters.md)。
- **配置改写**：需要保留注释时，通过 `internal/yamlio` 或 `internal/tomlio` 做节点级修改，不要整文件重写。
- **文案**：同时更新 `frontend/src/locales/zh.ts` 与 `en.ts`；后端错误使用稳定错误码，方便英文界面按错误码本地化。
- **样式**：沿用现有 Tailwind 设计变量与组件（如 `Select`、`Modal`、`btnPrimary`），注意浅色 / 深色与 macOS / Windows 标题栏差异。
- **测试**：纯逻辑放到 `frontend/src/lib` 并配 Vitest；Go 服务行为优先在 `internal/service` 或对应包的测试中覆盖。
- **依赖**：新增依赖请说明原因；不要让运行时依赖系统 shell 或在线服务。

## 新增引擎适配器

1. 在 `internal/engine/<name>` 实现 `Engine` 接口，并在 `internal/engine/registry.go` 注册。
2. 为 `Detect`、`Paths`、`PreviewCommand`、`BuildCommand`、`NewPost`、`PostURL`、`Health` 等写单元测试，最好附带一个最小的站点 fixture。
3. 更新 `docs/adapters.md`、README 的引擎表与 `frontend/src/locales/*` 中的引擎说明。
4. 如果该引擎有特殊 Front Matter 或草稿语义，优先扩展已有可选接口而不是加特例分支。

## 提交 Pull Request

- 保持一个 PR 聚焦一件事；在 PR 模板里写清改了什么、为什么，以及如何验证。
- 界面改动请附截图（浅色 / 深色至少其一）。
- 确认没有提交真实博客内容、token、API key 或其它凭据。
- 如果改动影响用户可见行为，请更新 `README.md`、`README.en.md` 和 `CHANGELOG.md` 的 Unreleased 部分。

贡献者名单见 README 的 Contributors 部分；欢迎在 Discussion 里介绍你自己。
