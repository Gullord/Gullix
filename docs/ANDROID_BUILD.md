# Gullix Android 构建手册

适用于有 GitHub 仓库访问权限的开发人员。完成本手册后，可以构建 Android APK、用自己的测试密钥签名，并安装到真机或模拟器。

## 1. 获取源码

开发当前版本时，从 [`Gullord/Gullix`](https://github.com/Gullord/Gullix) 的 `main` 克隆。

```powershell
git clone --branch main https://github.com/Gullord/Gullix.git
Set-Location Gullix
```

需要复现 Android `0.7.5` 时，克隆 [`Gullord/Gullix_Backup`](https://github.com/Gullord/Gullix_Backup) 并检出下面的历史提交。备份仓库的 `main` 已移除 Android 客户端和工作流，因此这里使用完整克隆以取得历史记录。

```powershell
git clone https://github.com/Gullord/Gullix_Backup.git
Set-Location Gullix_Backup
git switch --detach 9e0e65a9516915a9ccf9c75edc1043483bc2f5e7
```

这两套源码的构建入口均为 [`gullix-windows/scripts/build-android.ps1`](../gullix-windows/scripts/build-android.ps1)。脚本使用 Go 和 NDK 先编译原生组件，再用 Flutter 打包。Windows 上如遇到工具无法处理路径中的中文，请将仓库克隆到纯 ASCII 路径，例如 `C:\dev\Gullix`。

## 2. 准备编译环境

以下为 `26.1` 和备份 `0.7.5` 所用的工具链。后续版本以所检出提交的 [Android CI 配置](../.github/workflows/release.yml)和 Gradle 配置为准。

| 组件 | 版本或配置 |
| --- | --- |
| Git、PowerShell | Git 和 PowerShell 7 (`pwsh`) |
| Flutter | `3.47.6`，Dart 随 Flutter 安装 |
| Go | `1.27.0` |
| Java | JDK `17`，CI 使用 Temurin |
| Android SDK | Command-line Tools、Platform `36`、Build Tools `36.0.0`、NDK `28.2.13676358` 和 Platform-Tools (`adb`) |
| Gradle | 仓库自带 [Gradle Wrapper](../gullix-windows/android/gradle/wrapper/gradle-wrapper.properties)，版本 `9.3.1` |
| Gradle 插件 | Android Gradle Plugin `9.1.0` 和 Kotlin `2.4.0`，见 [`settings.gradle.kts`](../gullix-windows/android/settings.gradle.kts) |

在 Windows 上可用 Android Studio 的 SDK Manager 安装 Android 组件。先安装 **Android SDK Command-line Tools (latest)**，再打开 PowerShell 7，按实际安装位置设置以下变量。将 Go 和 Flutter 的 `bin` 目录加入 `PATH`。

```powershell
$env:JAVA_HOME = 'C:\path\to\jdk-17'
$env:ANDROID_HOME = "$env:LOCALAPPDATA\Android\Sdk"
$env:ANDROID_SDK_ROOT = $env:ANDROID_HOME
$env:PATH = "$env:JAVA_HOME\bin;$env:ANDROID_HOME\platform-tools;$env:PATH"

$sdkManager = Join-Path $env:ANDROID_HOME 'cmdline-tools\latest\bin\sdkmanager.bat'
& $sdkManager "--sdk_root=$env:ANDROID_HOME" --licenses
& $sdkManager "--sdk_root=$env:ANDROID_HOME" 'platform-tools' 'platforms;android-36' 'build-tools;36.0.0' 'ndk;28.2.13676358'

java -version
go version
flutter --version
flutter doctor -v
```

`JAVA_HOME` 指向 JDK 根目录，`ANDROID_HOME` 指向 Android SDK 根目录。上述环境变量对当前 PowerShell 会话生效。如果 `flutter doctor -v` 的 Android toolchain 一栏显示 Flutter 选中了其他 JDK，可用 `flutter config --jdk-dir "$env:JAVA_HOME"` 指定 JDK 17，再重新检查。首次构建需要下载 Go、Flutter 和 Gradle 依赖。

## 3. 构建未签名 APK

在仓库根目录运行这条命令。

```powershell
./gullix-windows/scripts/build-android.ps1 -AndroidSdk $env:ANDROID_HOME
```

产物位于 `gullix-windows/dist/Gullix-<版本>-android-unsigned.apk`。源码版本见 [`gullix-windows/pubspec.yaml`](../gullix-windows/pubspec.yaml) 的 `version` 字段。`26.1.0+17` 会生成 `Gullix-26.1.0-android-unsigned.apk`，备份版会生成 `Gullix-0.7.5-android-unsigned.apk`。安装目标要求 Android 7.0（API 24）或更新版本，CPU 架构为 `arm64-v8a` 或 `x86_64`。

也可以在 [`Gullord/Gullix` 的 GitHub Actions](https://github.com/Gullord/Gullix/actions/workflows/release.yml) 构建。有工作流运行权限的开发人员可以打开 **Build release packages**，点击 **Run workflow**，选择 `main`，将 `component` 设为 `android`。运行成功后，在该次运行的 **Artifacts** 中下载并解压 `android-unsigned`。备份 `0.7.5` 请按第 1 节检出历史提交后本地构建。

## 4. 签名并安装测试包

正式发布的签名密钥库由发布负责人保管。开发人员可自行生成测试密钥来安装测试包。下面的命令在 Windows PowerShell 7 中运行，`$unsignedApk` 可改成实际构建产物或从 Actions 解压出来的 APK 路径。

首次建立测试密钥时运行一次。`keytool` 会交互式询问密码及证书信息。持续更新自己的测试包时，保留并复用这个密钥。

```powershell
$testKeystore = Join-Path $HOME 'gullix-android-test.jks'
& "$env:JAVA_HOME\bin\keytool.exe" -genkeypair -keystore $testKeystore `
  -storetype JKS -alias gullix-test -keyalg RSA -keysize 2048 -validity 10000
```

先对齐 APK，再签名和验签。每步成功后再继续，并将安装用的 `*-test.apk` 留在本地。

```powershell
$unsignedApk = 'gullix-windows/dist/Gullix-26.1.0-android-unsigned.apk'
$alignedApk = $unsignedApk -replace '-unsigned\.apk$', '-aligned.apk'
$testApk = $unsignedApk -replace '-unsigned\.apk$', '-test.apk'
$buildTools = Join-Path $env:ANDROID_HOME 'build-tools\36.0.0'
$testKeystore = Join-Path $HOME 'gullix-android-test.jks'

& "$buildTools\zipalign.exe" -P 16 -f -v 4 $unsignedApk $alignedApk
& "$buildTools\apksigner.bat" sign --ks $testKeystore --ks-key-alias gullix-test --out $testApk $alignedApk
& "$buildTools\apksigner.bat" verify --verbose --print-certs $testApk
```

启动受支持的模拟器，或在测试手机上启用 USB 调试并接受设备授权。用 `adb devices` 确认设备后安装。

```powershell
adb devices
adb install $testApk
```

应用 ID 默认为 `top.gullix.client`。测试签名与官网签名不同，装有官网版的设备会拒绝覆盖安装。需要两者共存时，在自己的开发分支上把 [`gullix-windows/android/app/build.gradle.kts`](../gullix-windows/android/app/build.gradle.kts) 中的 `applicationId` 改成例如 `top.gullix.client.dev`，重新构建和签名。给已有官网版提供正式更新时，由发布负责人按 [Android 发布文档](MULTIPLATFORM_RELEASES.md#android)使用对应发布密钥签名，并在 `pubspec.yaml` 中递增 `version` 的 `+` 后数字（Android `versionCode`）。

安装后可启动应用确认原生核心能正常启动。如果要测试虚拟组网，请用两台设备建立连接并互相信任，在两端开启虚拟组网、确认 Android VPN 授权，然后验证能通过对端虚拟地址访问所映射的服务。

## 常见问题

| 现象 | 检查方法 |
| --- | --- |
| 找不到脚本或 Android 目录 | 查看 `git log -1 --oneline`。如果克隆的是 `Gullix_Backup`，按第 1 节切换到指定提交。 |
| `Android NDK compiler is missing` | 检查 `$env:ANDROID_HOME` 下是否安装了 `ndk/28.2.13676358`，以及当前构建主机是否有对应的 NDK 工具。 |
| Gradle 报 Java 或 SDK 路径错误 | 检查 `JAVA_HOME`、`ANDROID_HOME`，并用 `flutter doctor -v` 核对 Flutter 使用的 Java 和 Android SDK。 |
| `INSTALL_FAILED_UPDATE_INCOMPATIBLE` | 检查设备上同一应用 ID 的已安装包是否使用了其他签名。可用独立应用 ID 构建测试包。 |
| `INSTALL_FAILED_NO_MATCHING_ABIS` | 用 `adb shell getprop ro.product.cpu.abilist` 确认设备支持 `arm64-v8a` 或 `x86_64`。 |
