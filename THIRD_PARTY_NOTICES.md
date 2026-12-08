# 来源与第三方说明 / Sources and third-party notices

## 网络核心的起源项目提名 / Origin of the network core

- **项目 / Project**：[X140J/Gullix-core](https://github.com/X140J/Gullix-core) · 作者 [X140J](https://github.com/X140J) 及贡献者
- **作用 / Role**：Gullix 网络核心的原始实现与设计来源。节点身份、QUIC 链路、灯塔发现、信任授权与 TCP/UDP 服务转发的早期设计来自该项目；本仓库的 `gullix-source/Gullix-core-main` 在其基础上继续演进。
- **许可 / License**：沿用上游 AGPL 许可文本，部分源文件标注 `AGPL-3.0-or-later`；各文件自身的版权声明与许可头一并保留。

本仓库对上述原始实现保持提名致谢，后续修订不改变其署名与许可要求。

## 其他来源与依赖 / Other sources and dependencies

- **界面设计参考**：[concord-net/FlClash](https://github.com/concord-net/FlClash)（GPL-3.0）。桌面客户端的侧栏、卡片与主题交互参考其视觉与交互方式；本仓库不含 FlClash 源码，客户端为独立的 Flutter 实现。
- **Flutter 客户端与配套账号服务**：保留各模块 LICENSE 和来源说明。
- **品牌图片**：沿用项目提供的海鸥 Logo 与图标资源。
- **Go 依赖**：以两个模块的 go.mod / go.sum 为准，依赖保留自身许可。
- **Flutter / Dart 与插件依赖**：以 pubspec.yaml / pubspec.lock 为准；Flutter 的开源许可页展示汇集的依赖许可。
- **Wintun**：仓库没有包含预编译 DLL，启用和分发时另行准备匹配架构的运行库，并保留其许可。
- **管理控制台**：Refine Core 与 Refine React Router（MIT）；Ant Design、React、React Router、Vite 及图标依赖按 admin/package-lock.json 固定版本各自的许可声明适用。管理台自身代码遵循网站模块的 AGPL-3.0-only 许可。

本文件提供来源索引。各文件和依赖本身的许可声明一并适用。更多记录见 gullix-windows/THIRD_PARTY_NOTICES.md。
