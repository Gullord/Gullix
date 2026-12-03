<p align="center">
  <img src="icon.png" alt="Gullix 海鸥 Logo" width="160">
</p>

<h1 align="center">Gullix</h1>

<p align="center">
  <strong>面向个人设备互联、服务共享与私有网络探索的 P2P 网络系统。</strong>
</p>

Gullix 将 Go 网络核心、Flutter 桌面客户端和官网账号服务组织在同一仓库。用户可以为设备创建独立身份，完成账号激活，在双方授权后建立节点连接，并将本机 TCP/UDP 服务提供给可信设备。灯塔负责节点发现与连接引导，设备业务数据通过建立的节点链路传输。

Gullix **0.7.5** 提供 Windows amd64/arm64、Linux amd64/arm64、macOS 13+ Universal 客户端和 Android arm64-v8a/x86_64 APK。终端工作台支持 Windows amd64/arm64、Linux amd64/arm64/armv7 和 Docker amd64/arm64，另有 V3s 专用软件包。构建和安装见[多平台发布说明](docs/MULTIPLATFORM_RELEASES.md)。

## 目录导航

- [项目定位与实现范围](#项目定位与实现范围)
- [系统架构](#系统架构)
- [主要功能](#主要功能)
- [技术栈与目录结构](#技术栈与目录结构)
- [快速开始](#快速开始)
- [构建与部署](#构建与部署)
- [测试与验证](#测试与验证)
- [安全与数据管理](#安全与数据管理)
- [当前限制与后续方向](#当前限制与后续方向)

开发环境约定见 [开发指南](CONTRIBUTING.md)，版本变化见 [版本记录](CHANGELOG.md)。
更新记录、上传和版本回退见 [Git 工作流程](docs/GIT_WORKFLOW.md)。

GitHub 仅维护技术源码、协议、测试、通用构建工具和工程文档。官网运营页面、赞助配置、业务计划和生产发布资料保留在本地或部署环境。

## 项目定位与实现范围

项目围绕“让可信设备能够直接连接并共享服务”展开，适合个人电脑互联、远程访问自有设备上的服务、多设备协作，以及 P2P 网络与嵌入式节点的研究。

系统采用分层设计：网络核心处理节点身份、QUIC 连接、发现与转发；桌面客户端提供设备和服务管理；官网服务处理账号注册、邮箱验证、设备绑定和激活状态。节点间通信采用 P2P 思路，账号管理与灯塔发现仍依赖相应服务。

| 能力 | 当前范围 |
| --- | --- |
| 节点身份 | 本地生成 Ed25519 密钥，使用设备公钥识别节点 |
| 设备连接 | 可达 UDP 地址直连、经灯塔按公钥发现、双方白名单授权 |
| 服务共享 | TCP/UDP 服务发布与远端服务映射 |
| 桌面端 | 真实核心接入、设备与服务管理、状态、主题、托盘和自启动设置 |
| 官网账号 | 注册、登录、邮箱验证、激活 Key、设备绑定与解绑 |
| 灯塔 | 固定公钥校验、发现服务、候选池探测、稳定性评分与切换策略 |
| 虚拟组网 | 双方信任并启用 TUN 后协商连接；需要管理员权限、Wintun 和实际网络环境验证 |
| Linux | 桌面客户端 amd64/arm64；无界面核心与 TUI 支持 amd64/arm64/armv7 |
| 嵌入式硬件 | 全志 V3s ARMv7 专用软件、opkg 安装包和 BusyBox 服务；完整系统位于 hardware 分支，实机验证待完成 |

## 系统架构

~~~mermaid
flowchart TB
    User[用户] --> Desktop[Flutter 桌面客户端]
    User --> PortalUI[官网账号页面]
    PortalUI --> Portal[Go 账号与设备服务]
    Portal --> DB[(SQLite 数据库)]
    Portal --> Mail[SMTP 邮件服务]
    Desktop -->|HTTPS 账号认证与灯塔候选池| Portal
    Desktop -->|TLS gRPC + 本地 PassKey| CoreA[本机 Go 核心]
    CoreA <-->|节点注册与公钥发现| Lighthouse[灯塔节点]
    CoreB[可信设备 Go 核心] <-->|节点注册与公钥发现| Lighthouse
    CoreA <-->|QUIC 节点链路 / TCP与UDP服务转发| CoreB
    CoreB --> Service[远端应用服务]
~~~

### 1. 网络核心

核心负责节点连接、密钥身份、QUIC 数据链路、白名单、灯塔发现、事件通知、TCP/UDP 转发和虚拟网络接口。核心与本机界面之间使用独立的控制协议；节点间协议与本机 gRPC 控制接口分开定义。

初始化器显式创建数据目录和设备身份，拒绝覆盖已有身份。常驻核心启动时读取已有配置，配置或身份缺失时报告错误。桌面端以用户数据目录作为核心工作目录，控制安装文件与运行数据的存放位置。

### 2. Windows 客户端

客户端通过 TLS gRPC 操作 Go 核心，普通请求和订阅携带本机 PassKey。它提供总览、设备、服务和设置页面，管理自己启动的核心进程，并将底层连接与授权错误转为可操作提示。浏览器预览使用内存演示数据；Windows 版本接入真实核心。

### 3. 官网账号服务

官网模块提供账号页面与 HTTP API，使用 SQLite 保存业务数据，通过 SMTP 发送邮箱验证码。设备在本机生成身份后，用官网激活 Key 与设备签名完成绑定，后续凭设备 token 和签名验证状态。设备私钥留在本机。

### 4. 灯塔发现

灯塔帮助设备查找公钥对应的网络地址，并辅助连接协商。客户端从官网获取候选池，校验固定公钥，按成功率、延迟和波动评分选择发现服务。灯塔授权只提供发现能力，业务设备之间仍需单独建立互信。

详见 [架构与工作流程](docs/ARCHITECTURE.md)。

## 主要功能

### 设备管理

- 创建设备身份，选择并接入已有数据目录。
- 使用设备公钥建立信任，支持“仅授权，等待对方”。
- 账号服务为设备分配带用户名标签的显示名，设备认证与寻址仍使用公钥。
- 使用可达地址或灯塔公钥发现发起连接。
- 查看设备详情、连接状态，执行收藏、重连、断开和移除。
- 保留双方授权要求；官网激活 Key 与设备公钥承担不同职责。

### 服务共享

- 将本机 TCP/UDP 服务发布到节点网络。
- 将可信设备发布的服务映射到本机回环端口。
- 查看与管理服务和转发规则。
- 对端口占用等失败情况提供反馈。

### 状态与桌面体验

- 总览展示核心状态、在线设备、转发服务、UDP 收发速率与最近活动。
- 区分本地核心状态与灯塔发现服务状态。
- 提供浅色、深色和跟随系统主题。
- 在设置中控制 TUN 组网；设备双方均需启用，灯塔不参与设备虚拟组网。
- 支持设备名称设置、诊断记录、托盘与 Windows 自启动配置。
- 关闭窗口默认进入托盘；从托盘退出时停止客户端启动的核心。

### 账号与设备激活

- 用户名与邮箱注册、邮箱验证码验证、登录和退出。
- 验证后分配账号激活 Key，并在账号控制台管理设备。
- 提供短时设备签名挑战、激活、启动前认证与解绑。
- 当前账号绑定没有配置设备数量配额或到期时间。
- 解绑阻止旧凭据后续通过认证；已运行核心没有实时强制下线机制。
- 账号页面包含 11 种语言文案，验证码邮件支持 HTML 与纯文本。

## 技术栈与目录结构

| 层次 | 技术 |
| --- | --- |
| 网络核心 | Go、QUIC / quic-go、Ed25519、gRPC / Protocol Buffers、INI、zap |
| 桌面客户端 | Flutter、Dart、Material、gRPC、Windows / Linux / macOS 桌面插件 |
| 官网服务 | Go 标准 HTTP 服务、SQLite / modernc、HTML、CSS、JavaScript |
| 邮件与部署 | SMTP、Nginx 反向代理、systemd |
| Windows 分发 | PowerShell、Visual Studio C++ 工具链、Inno Setup |
| 验证 | Go 测试、Flutter 测试、真实核心进程联调、浏览器脚本 |

~~~text
Gullix/
├── README.md                          # 项目总览与启动入口
├── LICENSE                            # AGPL v3 许可文本
├── THIRD_PARTY_NOTICES.md              # 来源与第三方说明
├── docs/
│   ├── ARCHITECTURE.md                 # 架构、身份与连接流程
│   └── VERIFICATION.md                 # 测试方法与验证记录
├── gullix-source/Gullix-core-main/
│   ├── main.go                        # 常驻核心入口
│   ├── cmd/main.go                    # 终端界面入口
│   ├── cmd/init/                      # 身份初始化与账号认证工具
│   ├── account/                       # 设备账号认证客户端
│   ├── auth/                          # 密钥、签名与本地认证
│   ├── desktopinit/                   # 桌面数据目录初始化
│   ├── engine/                        # 本地控制接口与事件
│   ├── core_grpc/                     # 本机控制协议
│   ├── jetty_grpc/                     # 节点间控制协议
│   ├── jetty_nat/                      # 网络、发现、信任与转发
│   ├── tun/                           # 虚拟网卡与隧道
│   ├── integration/                   # 真实核心进程集成测试
│   └── deploy/lighthouse/             # 灯塔部署脚本与说明
├── gullix-windows/
│   ├── lib/core/                      # 网关、状态与灯塔调度
│   ├── lib/ui/                        # 桌面界面
│   ├── lib/generated/                 # Dart 控制协议生成代码
│   ├── assets/branding/               # 品牌图片与图标
│   ├── windows/                       # Windows 原生工程
│   ├── scripts/                       # 核心、GUI、安装包与联调脚本
│   ├── installer/                     # Inno Setup 安装配置
│   └── test/                          # 界面、状态与核心接入测试
└── gullix-website/
    ├── cmd/gullix-web/                 # 官网服务入口
    ├── internal/site/                 # 账号、设备、邮件与灯塔接口
    ├── web/                           # 账号页面与多语言资源
    ├── deploy/                        # Nginx、systemd 与环境变量模板
    ├── scripts/                       # 构建、浏览器检查与部署辅助
    └── docs/核心身份与激活协议.md       # 身份与激活协议
~~~

保留现有目录关系是为了兼容官网 go.mod 的本地 core 替换路径，以及 Windows 构建脚本的核心定位路径。完整克隆仓库后再构建各模块。

## 快速开始

### 环境准备

- Git。
- Go：两个 Go 模块声明 go 1.27.0；启用工具链自动选择时，首次执行可能下载所需工具链。
- Flutter 与 Dart：客户端声明 Dart >=3.10.0 <4.0.0，依赖版本锁定于 pubspec.lock。
- Windows 桌面编译：Visual Studio 2022 或 Build Tools、C++ 桌面开发组件、MSVC、CMake、Windows SDK；插件符号链接需要相应系统支持。
- 创建 Windows 安装包另需 Inno Setup 6。

~~~powershell
git clone https://github.com/Gullord/Gullix.git
cd Gullix
~~~

这是私有仓库，克隆者需有仓库访问权限。

### 本地启动官网账号服务

~~~powershell
cd gullix-website
$env:GULLIX_LISTEN = '127.0.0.1:8187'
$env:GULLIX_DATA_DIR = Join-Path $PWD 'data/local-dev'
go run ./cmd/gullix-web --dev
~~~

打开 http://127.0.0.1:8187/account/register 。开发模式仅监听回环地址，验证码保存为数据目录 outbox 下的 .eml 文件。数据库和开发主密钥也位于该数据目录。

### 本地运行 Windows 客户端

在仓库根目录新开 PowerShell：

~~~powershell
cd gullix-windows
flutter pub get
./scripts/build-core.ps1
flutter run -d windows
~~~

首次使用时创建身份或选择已有数据目录，然后按照客户端提示导入官网 Key。账号服务、灯塔候选池和激活约定见各模块文档。

### Windows / Linux 终端工作台

Gullix TUI 0.7.5 提供总览、设备、服务、拓扑、审批、活动和设置。Linux 可一键安装并配置 systemd 用户服务，Windows 提供独立 EXE 安装程序。构建、安装和键盘说明见 [终端工作台部署指南](gullix-source/Gullix-core-main/deploy/node/README.md)。

### 独立构建 Go 核心与初始化器

~~~powershell
cd gullix-source/Gullix-core-main
New-Item -ItemType Directory -Path dist -Force
go build -trimpath -o dist/gullix-core.exe .
go build -trimpath -o dist/gullix-init.exe ./cmd/init
./dist/gullix-init.exe --dir (Join-Path $HOME 'GullixData/node-a') --name '我的电脑'
~~~

初始化完成后，将核心程序放到可执行位置，并以生成的数据目录为工作目录运行。直接运行核心需要已有 config/core.ini；配置模板中的空密钥不能直接使用。独立核心的账号校验行为与桌面端启动前校验有区别，详见架构文档。

## 构建与部署

### Windows 发布包

~~~powershell
cd gullix-windows
./scripts/build-windows.ps1
~~~

脚本构建 Go 核心、初始化器与 Flutter Release，整理 runtime 和运行库，并调用 Inno Setup 生成安装包。输出位于 gullix-windows/dist/，包含 Gullix-Windows-Setup.exe 和版本分发 ZIP。

工作目录包含中文时，可使用独立英文目录暂存构建：

~~~powershell
./scripts/build-release-ascii.ps1 -BuildRoot 'C:/GullixBuild' -Flutter 'C:/path/to/flutter/bin/flutter.bat'
~~~

选择一个现有磁盘上的独立英文路径作为 `-BuildRoot`；Flutter 在 PATH 中时可省略 `-Flutter`。源码库排除了预编译 EXE、DLL、安装包与缓存。若需要 TUN 功能，应另行准备与目标架构匹配的 Wintun DLL，放到核心目录中的 wintun.dll，使打包脚本将它复制到 runtime。使用时保留相应发行许可。

### Linux 官网服务

~~~powershell
cd gullix-website
./scripts/build-server.ps1
~~~

脚本运行 Go 测试与静态检查，交叉编译 Linux amd64/arm64 服务，并复制部署模板。目标服务器可参考 deploy/install-release.sh、gullix-portal.service 和 nginx-location.conf 部署。实际环境变量由运维填写，SMTP_PASSWORD 与 GULLIX_MASTER_KEY 不进入源码库。

官网模块包含账号页面及接口，不包含现有官网完整静态站点。反向代理应合入现有站点配置；官网的根首页与账号服务按部署路由分别提供。

### 灯塔

[灯塔部署说明](gullix-source/Gullix-core-main/deploy/lighthouse/README.md) 提供 Linux 安装脚本、服务配置、UDP 端口要求和自建流程。新增灯塔需要验证地址、公钥和可达性，再加入官网候选池。部署服务本身不会自动完成所有云安全组、路由器和本机防火墙配置。

## 测试与验证

~~~powershell
# 网络核心
cd gullix-source/Gullix-core-main
go test ./...
go vet ./...

# 官网服务：从仓库根目录进入该模块
cd gullix-website
go test ./...
go vet ./...

# Windows 客户端：从仓库根目录进入该模块
cd gullix-windows
flutter analyze
flutter test
./scripts/verify-integration.ps1
~~~

以上三个模块的目录均相对仓库根目录；执行下一模块前回到根目录。

Windows 原生集成测试与灯塔测试需要分别启用 GULLIX_NATIVE_SMOKE=1 和 GULLIX_LIGHTHOUSE_SMOKE=1，测试会创建临时身份并运行真实核心进程。Go 进程集成测试由 GULLIX_TEST_BINARY 指定核心程序。默认 go test 不能替代这些显式启用的进程测试。

测试范围、运行方式和验证限制见 [验证记录](docs/VERIFICATION.md)。

## 安全与数据管理

账号激活 Key、设备 Ed25519 私钥、本机 IPC PassKey、设备 token 和服务器主密钥分别承担不同职责，不能互换。设备互联使用双方设备公钥进行信任授权；账号验证和灯塔发现都不会替远端设备授予业务访问权限。

- 设备私钥在本机生成和保存；不要通过消息或源码分享。
- 本地控制接口使用 TLS 与 PassKey，绑定地址应保持在回环接口。
- 灯塔固定公钥负责发现服务身份校验。
- 数据库、真实邮件、运行配置、设备凭据、SSH 私钥与生产环境文件不提交。
- 备份运行数据目录以及官网服务主密钥，按实际部署控制访问权限。
- 诊断日志可能包含设备名、公钥或网络地址，应按运维数据保管。

本仓库仅保留无真实私钥的配置模板。根目录和各模块的 .gitignore 排除运行数据、缓存与分发文件。

## 当前限制与后续方向

1. 跨不同运营商、不同 NAT 或严格防火墙环境的连接仍需系统验证，灯塔无法保证任意网络都可打洞。
2. 当前连接流程没有自动通用中继兜底机制。
3. TUN、路由与 hosts 操作涉及系统权限，真实虚拟网卡场景需独立验收。
4. 官网设备解绑影响后续认证，已经运行的核心没有实时踢下线。
5. Windows 安装包签名、完整人工桌面验收及更多环境兼容性仍可完善。
6. 全志 V3s 系统源码位于独立 hardware 分支，主仓库提供 ARMv7 节点软件和 BusyBox 服务；实机验证仍需单独完成。
7. Linux 核心与灯塔已有部署路径，完整 Linux 设备激活产品流程尚未提供。

## 许可证与来源

仓库保留 GNU Affero General Public License v3 许可文本。原核心的部分源码头注明 AGPL-3.0-or-later，文件自身声明应一并保留。各依赖沿用自身许可。

网络核心来源于 Gullix 原项目及其贡献者；Windows 客户端为 Flutter 实现，视觉参考 FlClash 的侧栏与卡片交互。来源、品牌素材与依赖说明见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) 和 [Windows 模块说明](gullix-windows/THIRD_PARTY_NOTICES.md)。
