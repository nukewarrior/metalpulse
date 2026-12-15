# 构建、签名与发布 / Release runbook

MetalPulse 的更新链使用 **Ed25519 签名 + SHA-256**，只从 GitHub Releases 取公开的 macOS arm64 二进制。无需用户给插件、App Store 或第三方更新服务授权。签发者须自己保管私钥。未注入公钥的开发版可以手动检查公开版本，但不会下载或替换自身；要启用安装，请先手工安装一次可信的签名版本。

## 本地验证

仓库根目录执行，要求现代 Go（最低版本见 `go.mod`），完整测试还需 C 工具链、Bash、curl、Python 3、Node、Chromium：

```sh
go mod verify
go vet ./...
go test -race -count=1 ./...
mkdir -p bin
CGO_ENABLED=0 go build -trimpath -o bin/metalpulse ./cmd/metalpulse
bash .github/workflows/smoke.sh ./bin/metalpulse
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath -o bin/metalpulse-darwin-arm64 ./cmd/metalpulse
```

`ci.yml` 在分支推送、PR、手动运行和发行前检查 Linux 及 Apple Silicon macOS：依赖、静态检查、竞态测试、JS 语法、真实服务的隔离 demo 启动与退出。Linux 另跑无头 Chromium 测试。macOS 使用临时密钥构建、验证签名并运行目标程序，绝不向 PR 暴露发行密钥。CI 机器没有代表用户负载的游戏、M5 和 LX04，不能替代[实机验收](acceptance.md)。

## 首次发布前，只需要配置一次

1. 在自己控制的可信环境生成签名密钥。不要用他人提供的私钥，不要把文件放在仓库或聊天里。此命令仅打印公钥，密钥文件已存在时拒绝覆盖。

   ```sh
   mkdir -p "$HOME/.config/metalpulse-release"
   chmod 700 "$HOME/.config/metalpulse-release"
   go run ./cmd/metalpulse-sign -generate "$HOME/.config/metalpulse-release/ed25519.seed"
   ```

2. 在 GitHub 仓库的 Settings → Environments 建立 `release`，限制允许的标签并配置人工审批，审查发布提交及 workflow。设置 **环境变量** `METALPULSE_PUBLIC_KEY` 为上一步打印的公钥，**环境密钥** `METALPULSE_SIGNING_SEED` 为种子文件的一行内容。二者分别是标准带填充 Base64 编码的 32 字节公钥、32 字节随机种子。保管独立离线备份；无受信私钥时无法沿用原更新链，换钥需通过独立可信途径重新安装。若账户不支持受保护环境，请勿把签名密钥放在不可信协作者可启动的任务里。
3. 配置默认分支和 `v*` 标签保护，不允许未审查的标签/工作流使用密钥，开启 Actions 并允许发布作业的 `contents: write` 权限。面向用户的更新仓库和下载资产必须公开可读；私有测试不应把 GitHub 令牌植入程序。
4. 待 CI 与实机验收通过后，从已审查提交创建并推送版本标签，例 `v0.1.0-rc.1`（预览）或 `v0.1.0`（稳定）。`release.yml` 首先调用 CI，之后在受保护环境中重新构建、检查目标架构和 macOS 代码签名、执行 demo 烟测、以密钥签名、独立验签，最后创建 GitHub Release 并自动生成说明。任一步失败均不会进入后续发布步骤。发布中断先检查是否有未完成的草稿和已上传资产，不覆盖已公开版本。标签需要 SemVer 三段式，可有预发布后缀，不接受构建元数据。

也可以在 **Actions → Signed Apple Silicon release → Run workflow** 选择默认分支 `master`，填写尚不存在的版本标签。此入口同样要求 CI、发布环境审批和签名验证全部通过，再针对该次工作流的确切提交创建标签和 Release。仅使用已审查的默认分支；使用此入口时，`release` 环境还需允许 `master` 分支。

### 发行物

| 名称 | 用途 |
|---|---|
| `metalpulse-darwin-arm64` | 原始可执行文件；程序自动更新只下载此文件和签名清单 |
| `metalpulse-darwin-arm64.zip` | 保留可执行权限，方便首次手工安装 |
| `metalpulse-release.json` | 规范化 JSON 载荷和 Base64 编码的 Ed25519 签名，绑定协议、仓库、版本、文件名、字节数与摘要 |
| `SHA256SUMS` | 方便手动传输校验，不能独立证明来源 |

从独立可信渠道取得公钥与可信的校验工具源码后，可在运行下载程序前验证原始二进制（替换示例中的版本和仓库）：

```sh
METALPULSE_PUBLIC_KEY='可信公钥' go run ./cmd/metalpulse-sign \
  -repo owner/metalpulse -version v0.1.0 \
  -binary /path/to/metalpulse-darwin-arm64 \
  -verify /path/to/metalpulse-release.json
```

**Ed25519 和 Apple Developer ID 是两个不同的信任系统。** Go 默认生成 Apple Silicon 所需的 ad-hoc 代码签名，CI 用 `codesign --verify --strict` 检查其完整性，不代表通过了 Apple 公证。当前流程不包含 Developer ID 或 notarization；正式向公众分发时，如需开发者签名、加固运行时和公证，应在生成 Ed25519 清单之前处理最终可执行文件，之后不要再改字节。不要为试用版关闭 Gatekeeper。

## 更新管理与故障处理

- 保持 `metalpulse` 位于用户自己的非组/全局可写目录（例如权限 0700 的子目录），不要用 root 运行。更新需要同一文件系统支持硬链接及原子改名，预留至少一份新版可执行文件及临时下载所需空间。程序不会提权。
- 本机 `/settings` 可以手动检查、查看更新说明、更改通道和来源、开启自动下载。来源可填 `owner/repo` 或 `https://github.com/owner/repo`；改源不改变内置公钥。取 GitHub API 最近 100 个公开发行中符合条件的最高版本；Stable 排除预发行，Preview 同时接受稳定和预发行；永不接受相同或更低版本。将 Preview 切回 Stable 时，要等更高的稳定版本。
- 自动检查默认启动时异步运行，此后每 24 小时一次，失败不影响监控。`--no-update-check` 禁用自动检查。`--update-source` 或主配置中显式给定的来源优先于更新设置。独立设置文件是 `~/Library/Application Support/MetalPulse/update.json`。程序不自动安装，局域网用户不可管理更新。
- 开启自动下载时，校验通过的版本暂存为可执行路径加 `.metalpulse-pending`；安装时会重新获取并验证签名清单、检查已下载内容。文件上限 128 MiB。GitHub 经 HTTPS 获取元数据，受限重定向，不采纳更新说明内的下载地址；清单未签名、仓库或版本不匹配、平台不符、校验失败或网络不可用时停止。
- 本机确认安装后，旧版启动自身的更新子进程并正常退出；子进程最多等待 15 秒，再次验证暂存文件，用硬链接保留一份 `.metalpulse-backup`，原子改名替换，并沿用原参数、工作目录与标准输入输出启动。新版必须在 20 秒内完成配置、TLS 和监听器初始化，通过匿名管道确认启动。超时、启动失败或未确认则恢复旧文件并重新启动；状态中 `last_install` 表示本次进程的更新结果。更新后进程 PID 会改变，已配对设备需要重新配对。无需手工解压或移动文件。
- 这是**启动健康检查**，不是运行期间永久监督。断电、磁盘故障或更新子进程被外部终止时，先确认没有服务在运行，核对当前版本；如需手动恢复，将同目录的可信备份改回原文件名，按原参数重启。因端口被占用而新旧版本都启动失败时，先解决占用。使用外部进程守护器时，应由守护器负责升级，避免其在更新交接时抢先拉起服务。
