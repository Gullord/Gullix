# Gullix Go 网络核心

本模块实现节点身份、QUIC 连接、灯塔发现、设备信任、TCP/UDP 服务转发、本地 TLS gRPC 控制和 TUN 网络能力。使用 Go 1.27.0 工具链。

入口包括根目录常驻核心、cmd/main.go 终端界面、cmd/init 身份初始化与账号认证工具。核心仅读取已有配置；初始化器显式创建身份并拒绝覆盖。

完整项目介绍、构建与测试方法见 [仓库 README](../../README.md)，模块协作与账号认证边界见 [架构文档](../../docs/ARCHITECTURE.md)。

配置模板位于 config/core.ini.example，空身份字段不能直接用于运行。默认初始化使用回环控制地址、开启设备白名单并关闭 TUN。灯塔部署见 [deploy/lighthouse/README.md](deploy/lighthouse/README.md)。

原有 build.bat 和 build_cmd.bat 作为历史构建脚本保留；当前 Windows 客户端使用相邻 gullix-windows/scripts 中的 PowerShell 构建脚本。
