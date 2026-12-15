# MetalPulse

[English](README.en.md)

**在另一块屏幕上看 Mac 的游戏性能。** 面向 Apple Silicon 的单文件命令行工具，自带实时 Web 仪表盘、REST API 和 WebSocket。不录屏、不镜像、不注入游戏，不需要给手机或音箱安装客户端。

> 实时 Metal 指标来自系统的 `metalperftrace`，主要面向 macOS 27。没有相应数据源时显示「—」，不是 0。可用 `--demo` 试用模拟界面。

## 启动

把可执行文件放到当前用户拥有的目录，例如 `~/Applications`，不需要 sudo。

```sh
chmod +x ./metalpulse
./metalpulse
```

打开 [总览](http://127.0.0.1:8765/)。桌面一屏看当前值和趋势；点击指标进入详情。打开 [MetalHUD](http://127.0.0.1:8765/game) 可选择 HUD Overlay（精简叠加）、Gaming（游戏指标和趋势）、Debug Lab（采集到的调试计数）、Touch 800×480（小屏专注模式）或 Native MetalHUD（Apple 风格的全区域 HUD）。Native 内的齿轮支持悬停、点击和键盘操作，在 FPS Only、Default、Rich、Full 四档间切换；未采集到的原生指标不会用近似值冒充。`/system` 看硬件，`/auto` 在游戏与时钟/硬件之间切换，`/settings` 管理更新。命令行 `--help` 列出选项；`version` 和 `licenses` 分别显示版本和第三方许可。

局域网需要显式开启。终端会显示可用地址；如果只有一个候选接口可用 `auto`：

```sh
./metalpulse --lan auto         # 或 --lan 192.168.1.23
./metalpulse --pid 12345        # 自动选择不明确时，指定实际渲染 PID
./metalpulse --demo            # 模拟数据，含游戏启动/退出与硬件变化
```

在 LX04 或手机上打开程序打印的局域网地址，输入终端里的六位配对码。配对码两分钟有效，输错五次会锁定；在 Mac 本地设置里刷新，或向进程发送 `USR1` 生成新码。API 和 WebSocket 使用相同的会话认证；局域网不能安装更新。HTTP 不加密，请勿转发到公网或放在不受信任的网络；有合适证书时可用 `--tls-cert`、`--tls-key`。

## iPad 副屏保持亮屏

在看板点「保持亮屏」。只在看板位于前台时生效，点第二次会关闭。如果切回看板，仍在本次页面会话内时会尝试恢复。浏览器或系统可以拒绝、撤回亮屏请求；状态变化会在看板上显示。

iPad 主屏幕网页应用从 **iPadOS 18.4** 起支持该功能，局域网访问还需要 **Safari 认可的 HTTPS**。普通的 `http://192.168.x.x:8765` 以及从该地址添加的主屏幕图标不能请求亮屏。继续用 HTTP 的话，可在 iPad「设置 → 显示与亮度 → 自动锁定」选「永不」，看完再恢复；也可以用「辅助功能 → 引导式访问」单独设置引导式访问期间的显示屏自动锁定。[Apple 自动锁定说明](https://support.apple.com/en-ie/guide/ipad/ipad11dbabaf/ipados) · [WebKit 主屏幕应用支持](https://webkit.org/blog/16574/)

如果已有受 iPad 信任、且包含 Mac 局域网 IP 的 TLS 证书，可以这样启动（换成实际 IP 和路径）：

```sh
./metalpulse --lan 192.168.1.23 --tls-cert /path/to/cert.pem --tls-key /path/to/key.pem
```

在 iPad 用 Safari 打开终端打印的 `https://` 地址，重新配对，再把 **HTTPS 地址**添加到主屏幕。不要忽略证书错误，不要把 TLS 私钥复制到 iPad，也不需要开放公网端口。

## 采集与指标

- 游戏：FPS、窗口平均 FPS、真实逐帧来源可用时的 1% Low、GPU 耗时、帧间隔、分辨率、进程/后端和趋势。没有统计有效来源时不从每秒 FPS 倒推低帧或分位数。
- 硬件：CPU/GPU 使用率、温度、功率、频率、内存、风扇与整机功率；具体硬件与 macOS 版本能否提供数据取决于传感器。GPU 硬件负载不是游戏进程负载。
- 后端根据可见信号判断，不能证明时显示未知；不写游戏目录、不启用游戏 HUD、不请求提权。使用已有的逐帧日志时才传 `--pid … --frame-log /path/to/hud.log`。
- API 无读取者时暂停采集。历史保存在有上限的内存缓冲区，退出不落盘。较长时间范围用 12 秒归档点表示，只显示实际采到的历史。

高级选项可存成 JSON（默认 `~/Library/Application Support/MetalPulse/config.json`），命令行覆盖配置文件。示例：`{"port":8765,"idle_seconds":15,"history_samples":300,"disable_auto_check":false}`。

[API](docs/api.md) · [实机验收与基准](docs/acceptance.md) · [构建和发布](docs/release.md)

## 更新

签名发布构建在启动时和每天异步检查 GitHub Releases；设置页可手动查询、查看更新内容和选择更新通道。默认不自动下载，安装必须在 Mac 本机明确确认。安装前校验 Ed25519 签名和 SHA-256，替换后健康检查失败会回滚。没有内置受信公钥的本地构建不能安装自更新；详见[发布文档](docs/release.md)。

## 源码构建

```sh
go test -race ./...
go vet ./...
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath -o metalpulse ./cmd/metalpulse
```

下载的测试包不等于正式 Developer ID 签名或公证发布。不要关闭系统安全检查来运行不受信任的二进制。
