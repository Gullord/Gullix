# 上传前验证记录

日期：2026-11-09。验证对象为本次整理的源码目录，不使用原项目 build 或 dist 中的预编译文件。本文不包含生产账号、邮件验证码或真实设备凭据。

## 执行结果

| 范围 | 检查 | 结果 |
| --- | --- | --- |
| Go 核心 | go test ./... | 通过 |
| Go 核心 | go vet ./... | 通过 |
| 官网服务 | go test ./... | 通过 |
| 官网服务 | go vet ./... | 通过 |
| Windows 接入程序 | 从源码编译 gullix-core.exe 与 gullix-init.exe | 通过 |
| Go 真实进程联调 | GULLIX_TEST_BINARY 指向本次编译核心，执行 integration 测试 | 2 项通过 |
| Flutter | flutter pub get | 通过 |
| Flutter | flutter analyze --no-pub | 通过，无问题 |
| Flutter 常规测试 | flutter test --no-pub | 6 项通过，3 项按环境开关跳过 |
| Flutter 原生核心接入 | GULLIX_NATIVE_SMOKE=1，执行 native_gateway_test.dart | 通过 |
| Flutter 灯塔接入 | GULLIX_LIGHTHOUSE_SMOKE=1，执行 lighthouse_gateway_test.dart | 通过 |
| 源码整理 | 检查私钥头、GitHub token、含凭据 URL、异常控制字符及大文件 | 未发现匹配项 |

## 真实进程测试覆盖

Go 的 TestDesktopTLSAuthAndTCPRoundTrip 验证本地 TLS / gRPC 控制、鉴权、设备信任和 TCP/UDP 服务路径等实际交互，并复现单向授权被拒绝、补齐双方授权后连接成功的流程。

Go 的 TestLighthouseIdentityDiscoveryAndFailure 使用临时灯塔和独立身份验证注册、公钥发现、发现角色的服务权限隔离，以及灯塔停止后核心保持运行的状态。

Flutter 的两项显式启用测试从 Dart 网关接入真实 Go 核心，检查身份初始化、TLS 证书固定、事件订阅、控制调用及灯塔状态。

## 环境说明

初次在包含中文的工作目录执行 Flutter 静态检查时，Dart LSP 消息解析异常退出。将同一份源码复制到独立英文临时目录后，Flutter 静态检查与全部本地测试通过。Go 测试在上传源码目录执行；Go 真实进程测试与 Flutter 测试在该英文目录执行。

依赖按现有 go.sum 和 pubspec.lock 解析，本次没有升级产品依赖版本。Flutter 提示存在更新版本，不影响当前锁定版本测试。

## 本次未执行

- 真实生产账号的注册、邮件发送、激活和解绑验收；账号运行测试需要额外启用，并可能创建生产数据。
- 重新构建 Flutter Windows Release、Inno Setup 安装包，或重新部署官网与灯塔。
- 跨不同网络、运营商和 NAT 的实机打洞。
- 创建真实 TUN 虚拟网卡、修改路由或 hosts。
- 所有托盘、自启动及 GUI 按钮的人工验收。

这些项目不应因为单元测试通过而视为完成。原有历史截图、生产账号记录、数据库、邮件及运行日志没有上传；必要场景应由维护者在相应部署环境中重新验证。
