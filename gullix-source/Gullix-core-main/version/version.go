/*
   Copyright (C) 2026  X140J

   This program is free software: you can redistribute it and/or modify
   it under the terms of the GNU Affero General Public License as published by
   the Free Software Foundation, either version 3 of the License, or
   (at your option) any later version.

   This program is distributed in the hope that it will be useful,
   but WITHOUT ANY WARRANTY; without even the implied warranty of
   MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
   GNU Affero General Public License for more details.

   You should have received a copy of the GNU Affero General Public License
   along with this program.  If not, see <https://www.gnu.org/licenses/>.
*/

// Package version 汇总 Gullix 核心的构建版本信息。
//
// 发布版本来自 Gullix-app 的 core-vX.Y.Z 标签，由构建脚本通过
//
//	-ldflags "-X core/version.version=v1.2.3 \
//	          -X core/version.commit=abcdef1 \
//	          -X core/version.date=2026-12-07T04:00:00Z"
//
// 注入；未注入时（本地 go build / go test）提交号、提交时间与是否有未提交改动
// 由 Go 工具链自动写入的 VCS 构建信息（debug.ReadBuildInfo）提供。也就是说本地
// 编译不需要任何额外参数，也不会出现「同一份代码两次编译版本号不同」的问题。
package version

import (
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"strings"
)

// Base 是定制核心的开发线基线。发布版本由 core-v* 标签决定。
const Base = "0.1.0"

// 以下变量由 -ldflags -X 注入。
var (
	version string // 完整版本号，如 v1.2.3 或 v0.1.0-dev.128+g18e6c29
	commit  string // 提交哈希（短）
	date    string // 构建时间（UTC，RFC3339）
	dirty   string // 显式记录构建源码是否包含未提交的核心改动
)

// Info 描述一次构建的版本信息。
type Info struct {
	Version  string `json:"version"`
	Commit   string `json:"commit"`
	Date     string `json:"date"`
	Go       string `json:"go"`
	Platform string `json:"platform"`
	Dirty    bool   `json:"dirty"`
	// Injected 为真表示版本号来自 -ldflags 注入（发布构建），
	// 为假表示是按本地 VCS 信息推导出来的开发版本。
	Injected bool `json:"injected"`
}

// Current 返回当前二进制的版本信息。
func Current() Info {
	info := Info{
		Version:  strings.TrimSpace(version),
		Commit:   shortSHA(commit),
		Date:     strings.TrimSpace(date),
		Go:       runtime.Version(),
		Platform: runtime.GOOS + "/" + runtime.GOARCH,
	}

	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, s := range bi.Settings {
			switch s.Key {
			case "vcs.revision":
				if info.Commit == "" {
					info.Commit = shortSHA(s.Value)
				}
			case "vcs.time":
				if info.Date == "" {
					info.Date = s.Value
				}
			case "vcs.modified":
				info.Dirty = s.Value == "true"
			}
		}
	}
	if dirty != "" {
		info.Dirty = dirty == "true"
	}

	if info.Version != "" {
		// 已注入：以注入值作为唯一真相，不再拼接任何后缀。
		info.Injected = true
		return info
	}

	info.Version = "v" + Base + "-dev"
	if info.Dirty {
		info.Version += "-dirty"
	}
	if info.Commit != "" {
		info.Version += "+g" + info.Commit
	}
	return info
}

// Version 返回完整版本号，例如 v0.1.0-dev.128+g18e6c29。
func Version() string { return Current().Version }

// Short 返回不含构建元数据的版本号，例如 v0.1.0-dev.128。
func Short() string { return Current().Short() }

// Full 返回一行可直接写入日志的完整描述。
func Full() string { return Current().Full() }

// Short 去掉 +g<提交号> 之类的构建元数据，便于展示与比较。
func (i Info) Short() string {
	if idx := strings.IndexByte(i.Version, '+'); idx >= 0 {
		return i.Version[:idx]
	}
	return i.Version
}

// String 实现 fmt.Stringer，返回完整版本号。
func (i Info) String() string { return i.Version }

// Full 返回一行完整描述，包含提交号、构建时间与运行平台。
func (i Info) Full() string {
	meta := make([]string, 0, 4)
	if i.Commit != "" {
		meta = append(meta, "commit "+i.Commit)
	}
	if i.Date != "" {
		meta = append(meta, "built "+i.Date)
	}
	meta = append(meta, i.Go, i.Platform)
	return fmt.Sprintf("Gullix-core %s (%s)", i.Version, strings.Join(meta, ", "))
}

// PrintIfRequested 在命令行请求版本信息时打印一行完整描述并返回 true。
// 必须在初始化日志与配置之前调用，这样在缺少 config/ 的机器上也能查询版本。
func PrintIfRequested(args []string) bool {
	if len(args) == 0 {
		return false
	}
	switch args[0] {
	case "-v", "--version", "-version", "version":
		_, _ = fmt.Fprintln(os.Stdout, Full())
		return true
	default:
		return false
	}
}

// shortSHA 把提交哈希截断到 7 位，与 git rev-parse --short=7 保持一致。
func shortSHA(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 7 {
		return s[:7]
	}
	return s
}
