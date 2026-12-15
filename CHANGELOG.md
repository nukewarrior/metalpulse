# MetalPulse 更新记录

## v0.3.1

- 看板新增「保持亮屏」，只在用户开启且页面位于前台时请求系统亮屏。包括专注显示和 iPad 主屏幕网页应用（须 iPadOS 18.4+ 和受信任的 HTTPS）。
- 普通局域网 HTTP 或不支持的浏览器会给出提示，不显示虚假的亮屏状态。配对、采集和签名更新机制不变。

## v0.3.0

- 新增 Apple 风格的 Native MetalHUD，铺满工具栏下方。保留原有四种页面模式。
- 齿轮内可切换 FPS Only、Default、Rich、Full 四档；支持鼠标悬停、触屏点击与键盘。Full 为图表留出更多展示空间。
- 样式与指标定义参考 [Apple Metal Performance HUD](https://developer.apple.com/documentation/xcode/understanding-metal-performance-hud-metrics)；预设分档参考 [MetalHUDmenu](https://github.com/Jfishin/MetalHUDmenu)。仍使用真实采集源，缺失数据留空，逐帧直方图和帧编号读取已有的可选 HUD 日志，普通采样不冒充逐帧数据。

## v0.2.0

- 重做内置网页：总览同时展示实时数值、迷你趋势和指标详情，提供深浅主题、紧凑与全屏显示。
- 新增独立 MetalHUD：HUD Overlay、Gaming、Debug Lab、Touch 800×480 四种预设。Touch 可直达专注布局，原有游戏、系统、自动切换和设置地址仍可访问。
- 性能曲线可切换时间范围，较长时间从内存归档读取，无采样的时段不补造数值。
- 调试面板区分系统负载和游戏帧计数。未由 Mac 提供的读数留空，只有演示模式才使用模拟数据。
- 保留局域网配对、离线网页资源、WebSocket 与轮询回退、签名自更新和回滚。不需要额外安装网页服务或客户端。
