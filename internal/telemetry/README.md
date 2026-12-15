# 采集源与边界 / Telemetry contract

默认调用系统的 `/usr/bin/metalperftrace listen --json --interval 1`，不采集桌面、不注入游戏、不更改 HUD、系统日志或隐私设置，也不提权。没有这个工具时游戏状态为 unavailable；硬件采集独立运行。查看者全部离开且超过空闲期后，监听器和硬件子进程均退出。采集器异常退出按 1、2、4…30 秒退避重启。

## 游戏

- 自动模式跳过常见桌面进程，要求初次至少 15 FPS，尺寸已知时面积不小于 640×360，至少两份分开的报告。以图层尺寸、FPS 和选中状态评分，同分不猜。视频与非游戏 Metal 程序仍可能误选。建议对测试固定 `--pid 1234 --layer 19`（实际 macOS 渲染 PID，不是 Windows PID 或启动器；layer 参数可省略）。图层缺少 ID 时使用标签或 `index:0`，索引在重建后可能改变。`/api/game` 返回当前 layer 和 selection。
- 每 15 秒检查选中进程的启动时间与已加载模块文件名。D3DMetal 或 DXMT 标记仅作线索，证据冲突或缺失不认定为原生。只输出进程短名、标识和指标，不发送文件路径或进程列表。进程重启、换层、尺寸变化或超过 3.5 秒没有数据时重置统计。报告的 `age_ms` 为输入样本在本进程中的年龄，不含上游缓冲。
- FPS 来自 Presented Frame Stats；平均值覆盖最近 30 份有效报告，优先按活跃秒数加权。GPU 耗时来自 On-GPU Walltime Stats，帧间隔来自 Frame-On-Glass Interval Stats，均为均值。尺寸来自图层像素宽高，不等于引擎内部动态渲染分辨率。
- `runtime_seconds` 是当前图层首份至最新一份连续报告的跨度，不是进程启动时间或游戏累计时长。切换预设不改变采集设置。
- `hud` 只发布本次报告中的数值白名单：活跃时长（`active_seconds`）、呈现帧数（`presented_frames`）、GPU 总墙钟时间（`gpu_total_ms`）、间隔标准差（`interval_stddev_ms`），以及 `interval`、`gpu`、`cpu` 的 `_count`、`_min_ms`、`_max_ms`。没有逐帧输入时，图表反映的是每次报告的均值变化，不是逐帧回放。游戏 `cpu_ms` 只认 Presented Frame Stats 中明确的 On-CPU Walltime Stats 或 CPU Time Stats 的 Average (ms)，不拿帧间隔减 GPU 时间，也不从系统负载推算。**某些版本可能根本没有此项**。CPU 组、标准差等可选键以合成样本覆盖，不代表已在真实设备上观测到；未给出的键一律省略，不复制原始系统报告。
- 默认**不显示 1% Low**。可在目标程序已经允许逐帧 HUD 日志且只记录目标图层时使用 `--pid 1234 --frame-log auto` 读取过滤后的统一日志，或 `--pid 1234 --frame-log /path/to/hud.log` 跟踪专属于该进程、该图层的普通文本文件新增行（不会导入旧数据）。日志格式：`metal-HUD: 起始帧号,显存,进程内存,帧间隔毫秒,GPU耗时毫秒,...`。缺失、脱敏、序号中断或数据过期时不填补样本。最近 30 秒、最多 32 个连续批次、至少 100 帧；取最长的 ceil(N×1%) 帧间隔，1000 除以其算术平均值。对 Apple 仅提供汇总数据的环境，不能从每秒 FPS 还原逐帧数据。系统可能已弃用或隐藏 HUD 日志；不建议为了该指标关闭系统隐私保护。逐帧模式有额外性能代价。
- 重现校验：在启动游戏后执行 `/usr/bin/metalperftrace listen --json --interval 1 --pid 1234` 检查是否有 PID、Layers、Performance Stats 等键；对照同一秒、同一个图层的仪表盘读数。先在本机脱敏再分享测试片段。

## Apple Silicon 硬件

独立进程仍使用原可执行文件，便于隔离私有框架变化。失去心跳 12 秒或异常退出后，当前会话降级为仅 Mach 采集。可通过环境变量 `METALPULSE_BASIC_SENSORS=1` 仅使用 Mach。无额外安装项。未获取的数值在 JSON 中省略，不冒充零。

| 来源 | 周期 | 口径 |
|---|---|---|
| Mach | 2s / 5s | CPU 用忙碌 ticks 在总 ticks 中的比例。已用内存近似为有线页 + 压缩器占用页 + 匿名页 − 可清理页；可用量 = 总量 − 已用量，非 Activity Monitor 的严格复刻。 |
| Mach，明细 | 2s / 5s | `cpu_cores_pct` 为系统顺序的逐逻辑核忙碌比例，不推断 P/E 类型。内存细分为匿名页扣除可清理页、压缩器物理占用、有线和估算可用量；不把匿名页称作精确的 App 占用，也不把压缩页称为文件缓存。 |
| BSD 路由统计 | 2s | `network_rx_bps`、`network_tx_bps` 为系统启用的 en 数字接口收发合计（**字节/秒**），不重复叠加回环、网桥或 utun；不是游戏流量。系统可能对累计计数取整。 |
| IOKit / statfs | 2s / 30s | `disk_read_bps`、`disk_write_bps` 是所有可读 IOBlockStorageDriver 的合计字节/秒（可含外置盘），不是文件系统缓存吞吐。`disk_total_bytes`、`disk_free_bytes` 单独取启动数据卷的总量及当前用户可用量，不含其他盘。 |
| BSD sysctl | 5s | `swap_total_bytes`、`swap_used_bytes` 为系统当前交换空间；`uptime_seconds` 为墙钟与系统启动时间之差，包含睡眠时间。 |
| IOReport | 2s | 整机 GPU 活跃驻留比例，不是某个游戏的 GPU 使用率。CPU/GPU MHz 是活跃状态按驻留时间加权的 DVFS 频率，状态和频率表不匹配则省略；不是实际瞬时频率或降频判定。 |
| IOReport | 3s | CPU/GPU Energy 增量按各自能量单位和时间差换算。macOS 27 某些机器计数器会停滞或跳变；不发布停滞的 0 增量，不用其他器件功耗冒充 CPU。 |
| AppleSMC，只读 | 5s | 可读的 Tp/Te、Tg 温度探头子集求平均，排除常见占位值。风扇为可读 F0Ac–F3Ac 的最大转速。PSTR 为系统传感器读数，不是墙上功率计。 |

速率须两次完整采样。接口或设备集合变化、计数回退、采样间隔超过 10 秒等情况下丢弃该次差值，下一对有效样本自动恢复。计数未变时 0 表示该时段未观测到变化。接口地址、磁盘标识、挂载路径均不发送。新增项目不调用额外命令或常驻服务。基本模式保留 Mach 内存明细，但跳过逐核、网络、磁盘和交换区等扩展数据。

SMC、IOReport、图层 JSON 字段不是长期稳定的公开契约。本实现未在目标 M5、CrossOver 两个后端或 LX04 真机验证。Apple Silicon CI 检查 Mach，并对环境实际提供的可选接口作只读探测；虚拟机器可能不暴露传感器。

## References and testing

- Apple: [Metal performance tools](https://developer.apple.com/videos/play/wwdc2026/388/) · [HUD log format](https://developer.apple.com/documentation/xcode/monitoring-your-metal-apps-graphics-performance/) · [XNU host information](https://github.com/apple-oss-distributions/xnu/blob/main/osfmk/mach/host_info.h) · [VM counters](https://github.com/apple-oss-distributions/xnu/blob/main/osfmk/mach/vm_statistics.h)
- Apple source for optional counters: [per-core load](https://github.com/apple-oss-distributions/xnu/blob/main/osfmk/mach/processor_info.h) · [interface messages](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/net/if.h) · [64-bit link counters](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/net/if_var.h) · [kernel accounting and rounding](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/net/rtsock.c) · [swap layout](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/sys/sysctl.h) · [block counters](https://github.com/apple-oss-distributions/IOStorageFamily/blob/main/IOBlockStorageDriver.h) · [IOKit registry](https://github.com/apple-oss-distributions/IOKitUser/blob/main/IOKitLib.h).
- CLI and community observations, not compatibility guarantees: [metalperftrace man page](https://keith.github.io/xcode-man-pages/metalperftrace.1.html) · [live schema](https://github.com/zzoko/PerformanceHUD/blob/26fd9e2b15aad94931e2bbc81593da8842b5d44f/PerformanceHUD/MetalPerfTraceMonitor.swift#L203-L238) · [SMC keys and DVFS tables](https://github.com/sebhildebrandt/macos-smc/blob/main/docs/smc-keys.md) · [IOReport channels](https://github.com/kennss/SiliconScope/blob/main/docs/ioreport-channels.md) · [SMC read protocol](https://github.com/yolo-labz/fand/blob/main/docs/SMC-PROTOCOL.md)
- `go test -race ./internal/telemetry` and `go test -bench=. -benchmem ./internal/telemetry`. Parser fixtures are synthetic; these tests do not certify frame loss, hardware accuracy, or total process overhead. See [device acceptance](../../docs/acceptance.md).
