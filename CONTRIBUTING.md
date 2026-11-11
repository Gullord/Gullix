# 开发指南

Gullix 采用单仓库组织 Go 网络核心、Flutter Windows 客户端和 Go 账号服务。开发前完整克隆仓库，保留各模块的相对路径。

## 开发环境

Go 模块声明 Go 1.27.0；Flutter 客户端声明 Dart >=3.10.0 <4.0.0。Windows 原生构建需要 Visual Studio C++ 桌面工具链，安装包构建需要 Inno Setup 6。具体步骤见各模块 README。

将 Git、Go 和 Flutter 加入 PATH；Windows 构建脚本也接受 `-Go` 和 `-Flutter` 参数。项目不读取开发者私有 SDK 路径文件。编辑器配置、依赖缓存和编译输出由开发环境自行生成。

## 运行与配置

- 账号服务：在 `gullix-website` 中运行 `go run ./cmd/gullix-web --dev`，可通过 `GULLIX_LISTEN` 和 `GULLIX_DATA_DIR` 指定监听地址与数据目录。
- 客户端：在 `gullix-windows` 中运行 `flutter pub get`、`./scripts/build-core.ps1` 和 `flutter run -d windows`。
- 使用自建账号服务时，在启动客户端前设置 `GULLIX_PORTAL_URL`。开发地址只允许回环 HTTP，其他地址使用 HTTPS。
- 发布默认账号服务是项目运营配置；自建部署应同步检查账号服务地址、灯塔候选池和固定公钥，不能把另一实例的身份直接当作自己的灯塔身份。
- 客户端将运行数据保存在用户应用支持目录，并支持选择已有数据目录。安装位置与身份存储不绑定。

所有路径示例均可替换。遇到工具链对非 ASCII 路径的兼容问题时，可使用 `build-release-ascii.ps1 -BuildRoot <独立英文目录>`。

## 修改与验证

项目使用 `Gullord <qweasd6700@gmail.com>` 记录提交。首次克隆后运行 `./scripts/git-workflow.ps1 -Action Setup`，启用项目身份和提交检查。每个完成的更新单独提交；上传、历史和回退命令见 [Git 工作流程](docs/GIT_WORKFLOW.md)。

按改动涉及的模块运行 Go 测试、静态检查或 Flutter 测试。网络协议、设备身份与授权变更还应执行真实核心进程测试，步骤见 [验证文档](docs/VERIFICATION.md)。

新增配置应提供无真实凭据的模板，使用相对路径、平台用户目录或显式参数，避免假定开发者拥有特定盘符、用户名或已安装的产品目录。

源码提交应保留依赖锁文件、协议源文件和所需生成代码。不要提交运行身份、账号凭据、数据库、真实邮件、构建缓存和发行二进制。提交依赖升级或协议变更时，说明兼容性影响与实际验证范围。

## 构建与发行

Windows 打包入口为 `gullix-windows/scripts/build-windows.ps1`，Linux 官网服务构建入口为 `gullix-website/scripts/build-server.ps1`。发布时让二进制、源码、版本号与构建说明一致，保留许可证和第三方来源说明。
