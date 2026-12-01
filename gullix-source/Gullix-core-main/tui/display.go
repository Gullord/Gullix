package tui

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	pb "core/core_grpc"
)

type row struct {
	id, name, info, tone string
	detail               []string
	choices              []choice
}

type choice struct {
	label string
	run   func()
}

func (m *terminal) option(name string, values []string, complete bool) choice {
	return choice{lookupCommand(name).title, func() { m.invoke(name, values, complete) }}
}

func shortKey(key string) string {
	if len(key) <= 16 {
		return key
	}
	return key[:9] + "…" + key[len(key)-5:]
}

func peerName(name, key string) string {
	if name != "" {
		return name
	}
	return shortKey(key)
}

func peerDetails(p *pb.InfoDTO) []string {
	path := "直连"
	if p.GetRelayPublicKey() != "" {
		path = "中继 · " + p.GetRelayPublicKey()
	} else if p.GetMasterName() != "" && p.GetMasterName() != "None" {
		path = "经由 · " + p.GetMasterName()
	}
	return []string{"状态  " + p.GetStatus() + " · " + path, "公钥  " + p.GetPublicKey(), "会话地址  " + p.GetAddr(),
		"TUN 地址  " + value(p.GetTunAddr()), "时延  " + value(p.GetDelay()), "连接时间  " + value(p.GetConnectTime()),
		"会话时长  " + value(p.GetActiveTime()), fmt.Sprintf("活动映射  %d", p.GetForwardNum())}
}

func value(s string) string {
	if s == "" {
		return "—"
	}
	return s
}
func yesNo(b bool) string {
	if b {
		return "开启"
	}
	return "关闭"
}
func onOffValue(b bool) string {
	if b {
		return "on"
	}
	return "off"
}

func natDetails(d *pb.NetworkDiagnosticDTO) []string {
	if d == nil {
		return []string{"暂无 NAT 探测结果"}
	}
	return []string{"NAT 状态  " + value(d.GetState()), "映射行为  " + value(d.GetMapping()), "过滤行为  " + value(d.GetFiltering()),
		"映射地址  " + value(d.GetMappedAddr()), "探测来源  " + value(d.GetScope()), "探测时间  " + value(d.GetCheckedAt()),
		"探测端  " + value(d.GetServer()), value(d.GetDetail())}
}

func formatBytes(b uint64) string {
	if b < 1024 {
		return fmt.Sprintf("%d B", b)
	}
	n := float64(b)
	for _, unit := range []string{"KB", "MB", "GB", "TB", "PB", "EB"} {
		n /= 1024
		if n < 1024 || unit == "EB" {
			return fmt.Sprintf("%.2f %s", n, unit)
		}
	}
	return ""
}
func FormatBytesPerSec(bps uint64) string { return formatBytes(bps) + "/s" }

func tabs(page int) []string {
	switch page {
	case devicesPage:
		return []string{"连接", "历史", "信任", "黑名单", "灯塔"}
	case servicesPage:
		return []string{"本机发布", "活动映射", "远端服务"}
	}
	return nil
}

func (m *terminal) rows() []row {
	var rows []row
	switch m.page {
	case devicesPage:
		rows = m.deviceRows()
	case servicesPage:
		rows = m.serviceRows()
	case topologyPage:
		rows = m.topologyRows()
	case approvalsPage:
		rows = m.approvalRows()
	case activityPage:
		for i, a := range slices.Backward(m.recent) {
			tone := "muted"
			if a.level == "ERROR" || a.level == "WARN" {
				tone = "orange"
			}
			if a.level == "AUTH" {
				tone = "blue"
			}
			rows = append(rows, row{fmt.Sprintf("%v/%d", a.stamp.UnixNano(), i), a.stamp.Format("15:04:05") + "  " + a.level, a.text, tone, []string{a.text}, nil})
		}
	case settingsPage:
		rows = m.settingsRows()
	}
	if f := strings.ToLower(m.filters[m.page]); f != "" {
		rows = slices.DeleteFunc(rows, func(r row) bool {
			return !strings.Contains(strings.ToLower(r.name+"\n"+r.info+"\n"+strings.Join(r.detail, "\n")), f)
		})
	}
	return rows
}

func (m *terminal) deviceRows() []row {
	s := m.snapshot
	if s == nil {
		return nil
	}
	var out []row
	trusted := s.config.GetWhitelist()
	switch m.tabs[devicesPage] {
	case 0:
		for _, p := range s.peers {
			key := p.GetPublicKey()
			if key == "" || discoveryRole(trusted[key]) {
				continue
			}
			name := peerName(p.GetName(), key)
			if m.prefs.Favorites[key] {
				name = "★ " + name
			}
			tone, label := "muted", value(p.GetStatus())
			if p.GetStatus() == "Online" {
				tone, label = "green", "在线"
			}
			if p.GetRelayPublicKey() != "" {
				label += " · 中继"
			}
			out = append(out, row{key, name, label + "  " + value(p.GetDelay()), tone, peerDetails(p), []choice{
				m.option("peer", []string{key}, true), m.option("remote", []string{key}, true), m.option("peers", []string{key}, true),
				m.option("favorite", []string{key}, true), m.option("reconnect", []string{key}, true), m.option("disconnect", []string{key}, true),
				m.option("tun", []string{key}, true), m.option("trust", []string{key, p.GetName()}, false), m.option("pause", []string{key, p.GetName()}, true),
				m.option("block", []string{key, p.GetName()}, true), m.option("remove", []string{key}, true)}})
		}
	case 1:
		for _, p := range s.history {
			if m.prefs.HiddenHistory[p.Key] {
				continue
			}
			name := peerName(p.Name, p.Key)
			if m.prefs.Favorites[p.Key] {
				name = "★ " + name
			}
			stamp := p.Time.Local().Format("2006-01-02 15:04")
			out = append(out, row{p.Key, name, stamp, "muted", []string{"公钥  " + p.Key, "最近连接  " + stamp}, []choice{
				m.option("connect", []string{p.Key, ""}, true), m.option("favorite", []string{p.Key}, true), m.option("hide-history", []string{p.Key}, true)}})
		}
	case 2, 3:
		entries := trusted
		blocked := m.tabs[devicesPage] == 3
		if blocked {
			entries = s.blocked
		}
		for _, key := range slices.Sorted(maps.Keys(entries)) {
			label := entries[key]
			if !blocked && discoveryRole(label) {
				continue
			}
			choices := []choice{m.option("connect", []string{key, ""}, true), m.option("untrust", []string{key}, true), m.option("block", []string{key, label}, true)}
			if blocked {
				choices = []choice{m.option("unblock", []string{key}, true)}
			}
			out = append(out, row{key, peerName(label, key), shortKey(key), "muted", []string{"公钥  " + key, "备注  " + value(label)}, choices})
		}
	case 4:
		return m.beaconRows()
	}
	if m.tabs[devicesPage] <= 1 {
		slices.SortStableFunc(out, func(a, b row) int {
			if m.prefs.Favorites[a.id] != m.prefs.Favorites[b.id] {
				if m.prefs.Favorites[a.id] {
					return -1
				}
				return 1
			}
			return 0
		})
	}
	return out
}

func (m *terminal) beaconRows() []row {
	var out []row
	best := ""
	bestScore := 0.0
	seen := make(map[string]bool)
	for _, p := range m.discovery.results {
		score, rate := beaconScore(m.beaconHistory[p.PublicKey])
		state, tone := value(p.problem), "orange"
		if p.latency > 0 {
			state, tone = fmt.Sprintf("已注册 · %d ms", p.latency.Milliseconds()), "green"
			if best == "" || score < bestScore {
				best, bestScore = p.PublicKey, score
			}
		}
		seen[p.PublicKey] = true
		out = append(out, row{p.PublicKey, p.Name, state, tone, []string{"地址  " + p.Address, "公钥  " + p.PublicKey, "注册状态  " + state,
			fmt.Sprintf("最近探测成功率  %.0f%%", rate), fmt.Sprintf("稳定性代价  %.0f ms", score)}, nil})
	}
	for i := range out {
		if out[i].id == best {
			out[i].name = "★ " + out[i].name
		}
	}
	for _, p := range m.snapshot.peers {
		key := p.GetPublicKey()
		label := m.snapshot.config.GetWhitelist()[key]
		if seen[key] || !discoveryRole(label) {
			continue
		}
		out = append(out, row{key, strings.TrimSpace(strings.TrimPrefix(label, "@lighthouse:")), p.GetStatus(), "muted", peerDetails(p), nil})
	}
	return out
}

func (m *terminal) serviceRows() []row {
	var rows []row
	if m.snapshot == nil {
		return nil
	}
	switch m.tabs[servicesPage] {
	case 0, 2:
		list := m.snapshot.published
		remote := m.tabs[servicesPage] == 2
		if remote {
			if m.inventory == nil {
				return nil
			}
			list = m.inventory.services
		}
		for _, s := range list {
			name, proto, addr := s.GetName(), strings.ToUpper(s.GetProto()), s.GetLAddr()
			choices := []choice{m.option("unpublish", []string{name}, true)}
			if remote {
				choices = []choice{m.option("open", []string{m.inventory.device, name}, false)}
			}
			rows = append(rows, row{name, peerName(s.GetNotice(), name), proto + "  " + addr, "blue", []string{"服务  " + name, "协议  " + proto, "目标  " + addr, "备注  " + value(s.GetNotice())}, choices})
		}
	case 1:
		for _, f := range m.snapshot.forwards {
			device := value(f.GetTargetPublicKey())
			if f.GetTargetPublicKey() == "" {
				device = f.GetTargetName()
			}
			direction := "本机访问"
			if !f.GetMaster() {
				direction = "对端访问"
			}
			rows = append(rows, row{device + "/" + f.GetName(), peerName(f.GetNotice(), f.GetName()), strings.ToUpper(f.GetProto()) + "  " + f.GetLAddr(), "green",
				[]string{direction, "连接  " + device, "映射  " + f.GetName(), "本地端  " + f.GetLAddr(), "远端  " + f.GetRAddr()},
				[]choice{m.option("close-forward", []string{device, f.GetName()}, true)}})
		}
	}
	return rows
}

func (m *terminal) nodeLabel(key string) string {
	if key == m.id.key {
		return peerName(m.id.name, key) + "（本机）"
	}
	if m.snapshot != nil {
		for _, p := range m.snapshot.peers {
			if p.GetPublicKey() == key {
				return peerName(p.GetName(), key)
			}
		}
		if label := m.snapshot.config.GetWhitelist()[key]; label != "" {
			return label
		}
	}
	return shortKey(key)
}

func (m *terminal) topologyRows() []row {
	nodes := m.topology.GetNodes()
	var out []row
	for _, key := range slices.Sorted(maps.Keys(nodes)) {
		node := nodes[key]
		neighbors := slices.Clone(node.GetPeers())
		slices.Sort(neighbors)
		details := append([]string{"公钥  " + key}, natDetails(node.GetDiagnostic())...)
		details = append(details, "", fmt.Sprintf("关联节点 %d", len(neighbors)))
		for i, other := range neighbors {
			branch := "├─ "
			if i == len(neighbors)-1 {
				branch = "└─ "
			}
			via := "直连"
			if relay := node.GetRelay()[other]; relay != "" {
				via = "经 " + m.nodeLabel(relay) + " 中继"
			}
			details = append(details, branch+m.nodeLabel(other)+" · "+via)
		}
		out = append(out, row{key, m.nodeLabel(key), fmt.Sprintf("%d 条链路  %s", len(neighbors), value(node.GetDiagnostic().GetState())), "blue", details, nil})
	}
	slices.SortStableFunc(out, func(a, b row) int {
		if a.id == m.id.key && b.id != m.id.key {
			return -1
		}
		if b.id == m.id.key && a.id != m.id.key {
			return 1
		}
		return 0
	})
	return out
}

func (m *terminal) approvalRows() []row {
	var out []row
	for id, e := range m.pending {
		remaining := time.Until(time.UnixMilli(e.GetExpiresAtUnixMs())).Round(time.Second)
		if remaining < 0 {
			continue
		}
		key := e.GetMeta()["pub_key"]
		details := []string{"来源  " + e.GetRemoteAddr(), "公钥  " + key, "剩余  " + remaining.String()}
		var choices []choice
		for _, label := range []string{"接受一次", "信任并接受", "拒绝", "屏蔽五分钟", "永久拉黑"} {
			choices = append(choices, choice{label, func() {
				if label == "信任并接受" || label == "永久拉黑" {
					m.confirm(label, []string{key}, func() { m.approve(id, label) })
					return
				}
				m.approve(id, label)
			}})
		}
		out = append(out, row{id, peerName(e.GetMeta()["name"], key), remaining.String(), "orange", details, choices})
	}
	slices.SortFunc(out, func(a, b row) int {
		if n := m.pending[a.id].GetExpiresAtUnixMs() - m.pending[b.id].GetExpiresAtUnixMs(); n < 0 {
			return -1
		} else if n > 0 {
			return 1
		}
		return strings.Compare(a.id, b.id)
	})
	return out
}

func (m *terminal) settingsRows() []row {
	var cfg *pb.AppConfigDTO
	var ipv6 bool
	if m.snapshot != nil {
		cfg, ipv6 = m.snapshot.config, m.snapshot.ipv6
	}
	identity := value(m.id.name)
	if cfg.GetName() != "" {
		identity = cfg.GetName()
	}
	individual := []choice{m.option("rename", nil, false)}
	if m.id.key == "" {
		individual = []choice{m.option("init", nil, false)}
	}
	login := "未验证"
	if m.account != nil {
		login = m.account.Username
	}
	coreStatus := "离线"
	coreCommands := []choice{m.option("start", nil, true)}
	if m.client != nil {
		coreStatus = "外部启动"
		coreCommands = nil
		if m.host.owned() {
			coreStatus = "终端管理"
			coreCommands = []choice{m.option("restart", nil, true), m.option("stop", nil, true)}
		}
	}
	discovery := m.prefs.automaticDiscovery(m.host.dir) && !m.id.serve
	if m.prefs.Discovery == nil && !m.host.owned() {
		discovery = false
	}
	return []row{
		{"identity", "本机身份", identity, "blue", []string{"设备名  " + identity, "公钥  " + value(m.id.key), "数据目录  " + m.host.dir}, individual},
		{"core", "核心进程", coreStatus, "blue", []string{"控制接口  " + value(m.id.address), value(m.problem), "核心日志  logs/core.log"}, coreCommands},
		{"account", "账号绑定", login, "blue", []string{"激活 Key 在隐藏输入框录入。", "绑定后可启用官网发现与设备上报。"}, []choice{m.option("activate", nil, false), m.option("account", nil, true)}},
		{"tun", "TUN 虚拟组网", yesNo(cfg.GetTunOn()), "muted", []string{"双方开启并互信后可建立虚拟链路。", "需以管理员身份启动核心，Windows 需要对应架构 Wintun。"}, []choice{m.option("tun-mode", []string{onOffValue(!cfg.GetTunOn())}, true)}},
		{"ipv6", "IPv6 发现优先", yesNo(ipv6), "muted", []string{"优先尝试可用的 IPv6 发现路径。"}, []choice{m.option("ipv6", []string{onOffValue(!ipv6)}, true)}},
		{"discovery", "自动灯塔发现", yesNo(discovery), "muted", []string{"自动探测候选灯塔和本机注册状态。", "设备 → 灯塔可添加固定公钥的自定义灯塔。"}, []choice{m.option("discovery", []string{onOffValue(!discovery)}, true), m.option("lighthouse", nil, false)}},
		{"auto", "启动终端时启动核心", yesNo(m.prefs.AutoStart), "muted", nil, []choice{m.option("autostart", []string{onOffValue(!m.prefs.AutoStart)}, true)}},
		{"overview", "总览布局", m.prefs.Layout, "muted", []string{"切换单双栏、调整卡片尺寸、重新排序和隐藏卡片。"}, []choice{m.option("overview", nil, false), m.option("layout", nil, false), m.option("card-size", nil, false), m.option("overview-reset", nil, true)}},
		{"theme", "界面配色", m.prefs.Theme, "muted", nil, []choice{m.option("theme", nil, false)}},
	}
}
