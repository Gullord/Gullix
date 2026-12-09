package tui

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"core/account"
)

const (
	checkUpdateCommand = "check-update"
	maxChecksumList    = 256 * 1024
)

var releaseVersionPattern = regexp.MustCompile(`^[0-9]{1,6}\.[0-9]{1,6}(\.[0-9]{1,6})?$`)

func (m *terminal) checkUpdate(cmd *command) {
	portal, version := account.PortalURL, m.version
	m.launch(nil, cmd.name, cmd.title, "", func(ctx context.Context) (actionResult, error) {
		return checkTUIRelease(ctx, portal, version, runtime.GOOS, runtime.GOARCH)
	})
}

func checkTUIRelease(ctx context.Context, portal, installed, goos, goarch string) (actionResult, error) {
	result := actionResult{detail: []message{tr("当前版本  %s", "Installed version  %s", installed)}}
	prefix, suffix := tuiPackagePattern(goos, goarch)
	if prefix == "" {
		result.message = tr("当前平台暂无发布包", "No package is published for this platform")
		result.detail = append(result.detail, result.message)
		return result, nil
	}
	localVersion, ok := versionParts(installed)
	if !ok {
		return result, tr("无法识别当前 TUI 版本号", "Could not recognize the installed TUI version")
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	downloads := strings.TrimRight(portal, "/") + "/downloads/"
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, downloads+"SHA256SUMS", nil)
	if err != nil {
		return result, tr("官网下载地址无效", "Invalid official downloads address")
	}
	req.Header.Set("Cache-Control", "no-cache")
	resp, err := client.Do(req)
	if err != nil {
		return result, tr("无法读取官网校验清单，请检查网络", "Could not reach the official checksum list. Check your connection")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return result, tr("官网校验清单暂不可用（HTTP %d）", "The official checksum list is unavailable (HTTP %d)", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxChecksumList+1))
	if err != nil || len(body) > maxChecksumList {
		return result, tr("无法读取官网校验清单", "Could not read the official checksum list")
	}
	latest, err := latestTUIPackage(string(body), prefix, suffix)
	if err != nil {
		return result, err
	}
	if latest.filename == "" {
		result.message = tr("官网暂无当前平台的 TUI 安装包", "No TUI package is published for this platform")
		result.detail = append(result.detail, result.message)
		return result, nil
	}

	download := downloads + latest.filename
	probe, err := http.NewRequestWithContext(ctx, http.MethodHead, download, nil)
	if err != nil {
		return result, tr("TUI 安装包地址无效", "Invalid TUI package address")
	}
	probe.Header.Set("Cache-Control", "no-cache")
	asset, err := client.Do(probe)
	if err != nil {
		return result, tr("无法确认官网 TUI 安装包是否可下载", "Could not reach the published TUI package")
	}
	defer asset.Body.Close()
	if asset.StatusCode != http.StatusOK || strings.HasPrefix(asset.Header.Get("Content-Type"), "text/html") {
		return result, tr("清单中的 TUI 安装包暂不可下载", "The listed TUI package is unavailable for download")
	}

	result.detail = append(result.detail, tr("官网版本  %s", "Published version  %s", latest.version))
	switch slices.Compare(latest.parts[:], localVersion[:]) {
	case 1:
		result.message = tr("发现新版本 %s", "Update available · %s", latest.version)
		result.detail = append(result.detail, result.message, literal(download))
	case 0:
		result.message = tr("已是最新版本", "You have the latest release")
		result.detail = append(result.detail, result.message)
	case -1:
		result.message = tr("当前版本高于官网发布版本", "Installed version is newer than the published release")
		result.detail = append(result.detail, result.message)
	}
	return result, nil
}

func tuiPackagePattern(goos, goarch string) (prefix, suffix string) {
	switch goos {
	case "windows":
		if goarch == "amd64" || goarch == "arm64" {
			return "Gullix-TUI-", "-windows-" + goarch + "-Setup.exe"
		}
	case "linux":
		switch goarch {
		case "arm":
			return "Gullix-node-", "-linux-armv7.tar.gz"
		case "amd64", "arm64":
			return "Gullix-node-", "-linux-" + goarch + ".tar.gz"
		}
	}
	return "", ""
}

func versionParts(version string) (parts [3]int, ok bool) {
	if !releaseVersionPattern.MatchString(version) {
		return parts, false
	}
	for i, part := range strings.Split(version, ".") {
		parts[i], _ = strconv.Atoi(part)
	}
	return parts, true
}

type tuiPackage struct {
	filename, version string
	parts             [3]int
}

func latestTUIPackage(body, prefix, suffix string) (tuiPackage, error) {
	var latest tuiPackage
	validList := false
	for line := range strings.SplitSeq(body, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || len(fields[0]) != 2*sha256.Size {
			continue
		}
		if _, err := hex.DecodeString(fields[0]); err != nil {
			continue
		}
		validList = true
		if len(fields) != 2 {
			continue
		}
		filename := strings.TrimPrefix(fields[1], "*")
		version, found := strings.CutPrefix(filename, prefix)
		if !found {
			continue
		}
		version, found = strings.CutSuffix(version, suffix)
		if !found {
			continue
		}
		parts, ok := versionParts(version)
		if ok && (latest.filename == "" || slices.Compare(parts[:], latest.parts[:]) > 0) {
			latest = tuiPackage{filename, version, parts}
		}
	}
	if !validList {
		return tuiPackage{}, tr("官网校验清单格式无效", "Invalid official checksum list")
	}
	return latest, nil
}
