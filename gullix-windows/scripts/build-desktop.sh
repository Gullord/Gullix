#!/usr/bin/env bash
set -euo pipefail
cd "${1:-$(dirname "$0")/..}"
version=$(sed -n 's/^version: *\([^+]*\).*/\1/p' pubspec.yaml)
if [[ -n "${GULLIX_RELEASE_VERSION:-}" ]]; then
  if [[ "$GULLIX_RELEASE_VERSION" != "$version" && "$GULLIX_RELEASE_VERSION.0" != "$version" ]]; then
    echo "Release version does not match pubspec.yaml: $GULLIX_RELEASE_VERSION vs $version" >&2
    exit 1
  fi
  version=$GULLIX_RELEASE_VERSION
fi
core=../gullix-source/Gullix-core-main
mkdir -p dist runtime
flutter pub get
dart analyze --fatal-infos
flutter test --no-pub
case "$(uname -s)" in
  Linux)
    case "$(uname -m)" in x86_64) arch=amd64; flutter_arch=x64;; aarch64) arch=arm64; flutter_arch=arm64;; *) exit 1;; esac
    for target in gullix-core gullix-init; do
      package=.; [ "$target" != gullix-init ] || package=./cmd/init
      (cd "$core" && CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o "../../gullix-windows/runtime/$target" "$package")
    done
    GULLIX_NATIVE_SMOKE=1 flutter test --no-pub test/native_gateway_test.dart
    flutter build linux --release --no-pub --dart-define="GULLIX_VERSION=$version"
    bundle="build/linux/$flutter_arch/release/bundle"
    mkdir -p "$bundle/runtime"
    cp runtime/gullix-core runtime/gullix-init "$bundle/runtime/"
    cp LICENSE THIRD_PARTY_NOTICES.md "$bundle/"
    tar -czf "dist/Gullix-$version-linux-$arch.tar.gz" -C "$bundle" .
    ;;
  Darwin)
    flutter config --no-enable-macos-arm64-only
    flutter build macos --release --no-pub --dart-define="GULLIX_VERSION=$version"
    app=build/macos/Build/Products/Release/Gullix.app
    mkdir -p "$app/Contents/Resources/runtime"
    for target in gullix-core gullix-init; do
      package=.; [ "$target" != gullix-init ] || package=./cmd/init
      for arch in amd64 arm64; do
        (cd "$core" && CGO_ENABLED=0 GOOS=darwin GOARCH="$arch" go build -trimpath -ldflags='-s -w' -o "../../gullix-windows/runtime/$target-$arch" "$package")
      done
      lipo -create "runtime/$target-amd64" "runtime/$target-arm64" -output "$app/Contents/Resources/runtime/$target"
      chmod 755 "$app/Contents/Resources/runtime/$target"
      cp "$app/Contents/Resources/runtime/$target" "runtime/$target"
    done
    GULLIX_NATIVE_SMOKE=1 flutter test --no-pub test/native_gateway_test.dart
    cp LICENSE THIRD_PARTY_NOTICES.md "$app/Contents/Resources/"
    codesign --force --deep --sign - "$app"
    codesign --verify --deep --strict "$app"
    mkdir -p build/dmg
    cp -R "$app" build/dmg/
    ln -s /Applications build/dmg/Applications
    hdiutil create -volname Gullix -srcfolder build/dmg -ov -format UDZO "dist/Gullix-$version-macos-universal.dmg"
    ;;
  *) echo 'Run on Linux or macOS' >&2; exit 1 ;;
esac
