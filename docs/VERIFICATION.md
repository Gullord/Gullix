# 测试与验证

验证分为模块测试、真实进程联调和实际部署验收。默认测试不访问生产账号、不创建真实虚拟网卡，也不能替代跨网络验证。

## 模块测试

分别在 `gullix-source/Gullix-core-main` 和 `gullix-website` 中运行：

```powershell
go test ./...
go vet ./...
```

在 `gullix-windows` 中运行：

```powershell
flutter pub get
flutter analyze --no-pub
flutter test --no-pub
```

需要时可使用 Flutter SDK 自带的 Dart 执行 `dart analyze --fatal-infos`。若工具链无法处理项目路径中的非 ASCII 字符，选择独立英文目录构建与验证。

## 真实核心进程联调

在 Windows 客户端模块中运行：

```powershell
./scripts/verify-integration.ps1
$env:GULLIX_NATIVE_SMOKE = '1'
$env:GULLIX_LIGHTHOUSE_SMOKE = '1'
flutter test --no-pub test/native_gateway_test.dart test/lighthouse_gateway_test.dart
```

脚本从源码构建核心与初始化器，使用临时设备身份和本地端口。测试覆盖 TLS 证书校验、控制接口鉴权、设备双方互信、服务数据往返、公钥发现、灯塔角色隔离和灯塔停止后的状态。TUN 检查覆盖配置、双方许可、权限门槛及清理逻辑，测试不以真实虚拟网卡收发 IP 数据。

直接执行 Go 集成测试时，需将 `GULLIX_TEST_BINARY` 设置为实际核心可执行文件路径；否则相关测试按设计跳过。

## 账号部署验收

账号运行测试需显式设置 `GULLIX_ACCOUNT_SMOKE=1`、`GULLIX_ACCOUNT_QA_FILE` 和 `GULLIX_ACCOUNT_RUNTIME`，再运行 `test/account_activation_test.dart`。它可能访问真实账号服务并创建临时设备绑定，应使用受控测试账号。凭据文件保存在源码库外。

服务器上线应单独检查 HTTPS、真实邮件投递、注册与验证、设备激活、解绑后拒绝后续认证，以及下载文件完整性。跨网络场景需要不同网络中的真实设备；TUN 还需管理员权限、匹配架构的驱动和双机通信验收。

## 0.4.0 源码检查记录

验证日期：2026-11-10。Go 模块在源码目录检查，Flutter 和真实进程联调在英文路径的源码副本中执行。

| 检查 | 结果 |
| --- | --- |
| Go 核心测试与 go vet | 通过，包含设备名称、TUN 与隧道新增测试 |
| 官网服务测试与 go vet | 通过，包含设备命名和迁移测试 |
| Flutter 依赖解析与静态检查 | 通过，无静态检查问题 |
| Flutter 常规测试 | 7 项通过；3 项按环境开关跳过 |
| 核心与初始化器源码构建 | 通过 |
| Go 真实进程集成测试 | 2 项通过 |
| Dart 原生网关与灯塔测试 | 显式开启后，2 项通过 |
| 修改的 PowerShell 构建脚本 | 语法检查通过 |

未在该验证中重新生成安装包、访问生产账号、部署服务、创建真实 TUN 或开展跨 NAT 双机验收。依赖版本保持锁文件约束。
