package tui

import (
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

type colors struct{ base, panel, popup, selected, muted, accent, good, warning tcell.Style }

func palette(theme string) colors {
	bg, panel, popup, selected := int32(0x101621), int32(0x172235), int32(0x25334a), int32(0x24496a)
	text, muted, accent, good, warning := int32(0xe2ecfa), int32(0x9cabbd), int32(0x76cbff), int32(0x79e2b3), int32(0xffc180)
	if theme == "light" {
		bg, panel, popup, selected = 0xecf2f7, 0xffffff, 0xf2f8ff, 0xc9e5fc
		text, muted, accent, good, warning = 0x192a3c, 0x496078, 0x124b83, 0x11714b, 0x8b4909
	}
	style := func(f, b int32) tcell.Style {
		return tcell.StyleDefault.Foreground(tcell.NewHexColor(f)).Background(tcell.NewHexColor(b))
	}
	return colors{style(text, bg), style(text, panel), style(text, popup), style(text, selected), style(muted, bg), style(accent, bg), style(good, bg), style(warning, bg)}
}

type canvas struct {
	s    tcell.Screen
	w, h int
	p    colors
}
type rect struct{ x, y, w, h int }

func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
}
func crop(s string, n int) string {
	if n <= 0 {
		return ""
	}
	if uniseg.StringWidth(s) <= n {
		return s
	}
	return take(s, n-1) + "…"
}
func take(s string, n int) string {
	clusters := uniseg.NewGraphemes(s)
	to := 0
	for clusters.Next() && clusters.Width() <= n {
		n -= clusters.Width()
		_, to = clusters.Positions()
	}
	return s[:to]
}
func (c canvas) text(x, y, w int, style tcell.Style, s string) {
	if x < 0 || y < 0 || y >= c.h || x >= c.w || w <= 0 {
		return
	}
	c.s.PutStrStyled(x, y, crop(clean(s), min(w, c.w-x)), style)
}
func (c canvas) fill(r rect, style tcell.Style) {
	if r.w <= 0 || r.h <= 0 {
		return
	}
	s := strings.Repeat(" ", r.w)
	for y := r.y; y < r.y+r.h; y++ {
		c.text(r.x, y, r.w, style, s)
	}
}
func (c canvas) input(x, y, w int, text string, cursor int) {
	if w < 4 {
		return
	}
	runes := []rune(text)
	cursor = min(cursor, len(runes))
	start := 0
	for uniseg.StringWidth(string(runes[start:cursor])) > w-3 {
		start++
	}
	c.fill(rect{x, y, w, 1}, c.p.selected)
	c.text(x+1, y, w-2, c.p.selected, string(runes[start:]))
	c.s.ShowCursor(x+1+uniseg.StringWidth(string(runes[start:cursor])), y)
}

func (c canvas) paragraphs(b rect, lines []string, style tcell.Style, skip int) int {
	if b.w < 2 {
		return 0
	}
	count := 0
	for _, raw := range lines {
		line := clean(raw)
		for {
			part := take(line, b.w)
			if count >= skip && count < skip+b.h {
				c.text(b.x, b.y+count-skip, b.w, style, part)
			}
			count++
			if len(part) == len(line) {
				break
			}
			line = line[len(part):]
		}
	}
	return count
}

func (m *terminal) draw(s tcell.Screen) {
	w, h := s.Size()
	c := canvas{s, w, h, palette(m.prefs.Theme)}
	s.SetStyle(c.p.base)
	s.Clear()
	s.HideCursor()
	defer s.Show()
	if w < 42 || h < 16 {
		c.text(1, 1, w-2, c.p.accent, "Gullix  "+m.version)
		c.text(1, 3, w-2, c.p.muted, "请放大终端至 42 × 16")
		c.text(1, 4, w-2, c.p.muted, "Ctrl+C 退出")
		return
	}
	m.header(c)
	body := rect{2, 6, w - 4, h - 10}
	if m.page == overviewPage {
		m.drawOverview(c, body)
	} else {
		m.drawRows(c, body)
	}
	footer := m.keyboardHints()
	c.text(2, h-3, w-4, c.p.muted, strings.Repeat("─", w-4))
	c.text(2, h-2, w-4, c.p.base, footer)
	if m.notice != "" {
		c.text(2, h-1, w-4, c.p.accent, m.notice)
	}
	if m.overlay != nil {
		m.overlay.draw(c)
	}
}

func (m *terminal) header(c canvas) {
	c.text(2, 1, c.w-4, c.p.accent.Bold(true), "GULLIX  /  TUI   v"+m.version)
	state, style := "○ 核心离线", c.p.warning
	if m.client != nil {
		state, style = "● 核心在线", c.p.good
	}
	if len(m.pending) > 0 {
		state, style = fmt.Sprintf("%d 条接入请求  [5]", len(m.pending)), c.p.warning.Bold(true)
	}
	c.text(c.w-2-uniseg.StringWidth(state), 1, uniseg.StringWidth(state), style, state)
	profile := m.id.name
	if profile == "" {
		profile = "尚未创建身份"
	}
	network := ""
	if m.client != nil && m.snapshot != nil {
		network = "   ·   " + m.snapshot.view.GetNetwork()
	}
	c.text(2, 2, c.w-4, c.p.muted, profile+network)
	if c.w < 68 {
		c.text(2, 4, c.w-4, c.p.accent, fmt.Sprintf("[%d %s]    1–7 换页   ? 帮助", m.page+1, pageNames[m.page]))
		return
	}
	x := 2
	for i, name := range pageNames {
		label := fmt.Sprintf(" %d %s ", i+1, name)
		style := c.p.muted
		if i == m.page {
			style = c.p.selected.Bold(true)
		}
		c.text(x, 4, uniseg.StringWidth(label), style, label)
		x += uniseg.StringWidth(label) + 1
	}
}

func (m *terminal) keyboardHints() string {
	if m.page == overviewPage && m.id.key == "" {
		return "a  创建身份   :  命令   ?  帮助   q  退出"
	}
	if m.page == overviewPage && m.client == nil {
		return "a  启动核心   :  命令   ?  帮助   q  退出"
	}
	if len(tabs(m.page)) > 0 {
		return "↑↓ 移动   Enter 操作   Tab 子页   a 新建   f 筛选   : 命令   ? 帮助"
	}
	return "↑↓ 移动   Enter 详情   r 刷新   f 筛选   : 命令   ? 帮助   q 退出"
}

func (m *terminal) drawRows(c canvas, b rect) {
	x := b.x
	if items := tabs(m.page); len(items) > 0 {
		for i, title := range items {
			style := c.p.muted
			if i == m.tabs[m.page] {
				style = c.p.selected
			}
			label := " " + title + " "
			cols := uniseg.StringWidth(label)
			c.text(x, b.y, cols, style, label)
			x += cols + 1
		}
	} else {
		c.text(x, b.y, b.w, c.p.accent.Bold(true), pageNames[m.page]+"  ·  "+m.pageInfo())
	}
	if m.filters[m.page] != "" {
		c.text(b.x, b.y+1, b.w, c.p.accent, "筛选  "+m.filters[m.page]+"   Esc 清除")
	}
	rows := m.rows()
	if len(rows) == 0 {
		c.text(b.x+1, b.y+3, b.w-2, c.p.muted, m.emptyHint())
		m.index, m.offset, m.selected = 0, 0, ""
		return
	}
	details := b.w >= 100 && m.page != activityPage
	listWidth := b.w
	if details {
		listWidth = b.w * 56 / 100
	}
	m.visible = max(1, b.h-2)
	if i := indexRow(rows, m.selected); i >= 0 {
		m.index = i
	}
	m.index = min(m.index, len(rows)-1)
	m.selected = rows[m.index].id
	m.offset = min(max(0, len(rows)-m.visible), min(m.index, max(m.offset, m.index-m.visible+1)))
	for i := m.offset; i < min(len(rows), m.offset+m.visible); i++ {
		r, y := rows[i], b.y+2+i-m.offset
		style := c.p.base
		if i%2 == 0 {
			style = c.p.panel
		}
		if i == m.index {
			style = c.p.selected
		}
		c.fill(rect{b.x, y, listWidth, 1}, style)
		_, bg, _ := style.Decompose()
		tone := c.p.muted
		switch r.tone {
		case "blue":
			tone = c.p.accent
		case "green":
			tone = c.p.good
		case "orange":
			tone = c.p.warning
		}
		left := min(32, listWidth/2)
		if m.page == activityPage {
			left = 17
		}
		c.text(b.x+1, y, left-1, style, r.name)
		c.text(b.x+left+1, y, listWidth-left-2, tone.Background(bg), r.info)
	}
	if details {
		x := b.x + listWidth + 2
		c.fill(rect{x, b.y + 2, b.w - listWidth - 2, b.h - 2}, c.p.panel)
		c.text(x+1, b.y+3, b.w-listWidth-4, c.p.panel.Bold(true), rows[m.index].name)
		c.paragraphs(rect{x + 1, b.y + 5, b.w - listWidth - 4, b.h - 5}, rows[m.index].detail, c.p.panel, 0)
	}
	c.text(b.x, b.y+b.h, b.w, c.p.muted, fmt.Sprintf("%d / %d   %s", m.index+1, len(rows), m.pageInfo()))
}

func indexRow(rows []row, id string) int {
	for i, r := range rows {
		if r.id == id {
			return i
		}
	}
	return -1
}

func (m *terminal) pageInfo() string {
	switch m.page {
	case topologyPage:
		if m.topologyLoading {
			return "正在探测"
		}
		if m.topologyProblem != "" {
			return m.topologyProblem
		}
		if m.topology.GetPartial() {
			return "部分结果"
		}
		return "按 r 刷新"
	case approvalsPage:
		if m.approvalPipe == nil {
			return "审批通道未就绪"
		}
		return fmt.Sprintf("%d 条待处理", len(m.pending))
	case activityPage:
		return "最近 200 条活动"
	case servicesPage:
		if m.tabs[servicesPage] == 2 && m.inventory != nil {
			return "远端设备  " + m.nodeLabel(m.inventory.device)
		}
	case devicesPage:
		if m.tabs[devicesPage] == 4 && m.discoveryLoading {
			return "正在探测候选灯塔"
		}
	}
	if m.client == nil && m.snapshot != nil {
		return "已缓存 · 核心离线"
	}
	return ""
}

func (m *terminal) emptyHint() string {
	if m.filters[m.page] != "" {
		return "没有符合筛选的结果"
	}
	if m.client == nil && m.page != activityPage && m.page != settingsPage {
		return value(m.problem)
	}
	switch m.page {
	case devicesPage:
		return []string{"暂无设备 · 按 a 连接", "暂无近期连接", "暂无信任设备 · 按 a 添加", "永久黑名单为空", "暂无灯塔 · 按 a 添加固定公钥的灯塔"}[m.tabs[m.page]]
	case servicesPage:
		return []string{"暂无本机发布 · 按 a 添加", "暂无活动映射", "按 a 查询设备发布的服务"}[m.tabs[m.page]]
	case approvalsPage:
		return "当前没有接入请求"
	case topologyPage:
		return "暂无拓扑 · 按 r 查询"
	}
	return "暂无记录"
}

func (m *terminal) drawOverview(c canvas, b rect) {
	if m.client == nil {
		c.text(b.x, b.y, b.w, c.p.warning, m.problem)
		if m.id.key == "" {
			c.text(b.x, b.y+1, b.w, c.p.muted, "按 a 创建身份，或用 --data-dir 选择已有身份。")
		}
	} else if m.snapshot != nil {
		line := "快照  " + m.snapshot.at.Format("15:04:05") + fmt.Sprintf("   ·   %d 项操作处理中", len(m.jobs))
		if len(m.snapshot.issues) > 0 {
			line += "   ·   " + strings.Join(m.snapshot.issues, " / ")
		}
		c.text(b.x, b.y, b.w, c.p.muted, line)
	}
	var cards []string
	for _, card := range m.prefs.Cards {
		if !m.prefs.HiddenCards[card] {
			cards = append(cards, card)
		}
	}
	if len(cards) == 0 {
		c.text(b.x, b.y+3, b.w, c.p.muted, "总览无可见卡片 · 在设置中恢复布局")
		return
	}
	grid := b.w >= 62 && (m.prefs.Layout == "grid" || (m.prefs.Layout == "auto" && b.w >= 86))
	m.offset = min(max(0, m.offset), len(cards)-1)
	x, y, lineHeight := 0, b.y+2, 0
	m.visible = 0
	for _, card := range cards[m.offset:] {
		size := m.prefs.CardSizes[card]
		width, height := b.w, 5
		if grid {
			switch size.Width {
			case "wide":
				width = (b.w - 2) * 3 / 4
			case "full":
			default:
				width = (b.w - 2) / 2
			}
		}
		switch size.Height {
		case "compact":
			height = 4
		case "normal":
			height = 6
		case "tall":
			height = 8
		}
		if x > 0 && x+width > b.w {
			x, y, lineHeight = 0, y+lineHeight, 0
		}
		remaining := b.y + b.h - y
		if remaining <= 0 || (remaining < height && m.visible > 0) {
			break
		}
		r := rect{b.x + x, y, width, min(height, remaining)}
		title, lines := m.card(card)
		c.fill(r, c.p.panel)
		c.text(r.x+1, r.y, r.w-2, c.p.panel.Bold(true), title)
		for j, line := range lines {
			if j+1 >= r.h {
				break
			}
			c.text(r.x+1, r.y+1+j, r.w-2, c.p.panel, line)
		}
		m.visible++
		x += width + 2
		lineHeight = max(lineHeight, height+1)
	}
	if len(cards) > m.visible {
		c.text(b.x, b.y+b.h, b.w, c.p.muted, fmt.Sprintf("%d–%d / %d   ↑↓ 滚动   PgUp PgDn 翻页", m.offset+1, m.offset+m.visible, len(cards)))
	}
}

func (m *terminal) card(name string) (string, []string) {
	s := m.snapshot
	switch name {
	case "core":
		state := "离线"
		if m.client != nil {
			state = "在线 · 外部管理"
			if m.host.owned() {
				state = "在线 · 终端管理"
			}
		}
		return "核心状态", []string{state, "设备  " + value(m.id.name), "控制  " + value(m.id.address), "按 7 查看设置与生命周期"}
	case "history":
		if s == nil {
			return "近期连接", []string{"等待核心连接"}
		}
		var lines []string
		for _, h := range s.history {
			if m.prefs.HiddenHistory[h.Key] {
				continue
			}
			lines = append(lines, h.Time.Local().Format("01-02 15:04")+"  "+peerName(h.Name, h.Key))
			if len(lines) == 4 {
				break
			}
		}
		if len(lines) == 0 {
			lines = []string{"暂无近期连接"}
		}
		return "近期连接", lines
	case "traffic":
		if m.client == nil {
			return "实时 UDP 流量", []string{"等待核心连接"}
		}
		return "实时 UDP 流量", []string{"↑  " + FormatBytesPerSec(m.rate.up) + "   " + spark(m.samples, true), "↓  " + FormatBytesPerSec(m.rate.down) + "   " + spark(m.samples, false), "最近 40 秒"}
	case "network":
		if s == nil {
			return "网络诊断", []string{"等待首次探测"}
		}
		d := s.view.GetNetworkDiagnostic()
		return "网络诊断", []string{value(s.view.GetNetwork()), "映射  " + value(d.GetMapping()) + "  ·  过滤  " + value(d.GetFiltering()), "公共端点  " + value(d.GetMappedAddr()), "按 4 查看拓扑"}
	case "peers":
		online, total := 0, 0
		if s != nil {
			for _, p := range s.peers {
				if !discoveryRole(s.config.GetWhitelist()[p.GetPublicKey()]) {
					total++
					if p.GetStatus() == "Online" {
						online++
					}
				}
			}
		}
		return "设备与信任", []string{fmt.Sprintf("在线 %d / %d   ·   待审批 %d", online, total, len(m.pending)), "按 2  查看设备   ·   按 5  查看审批"}
	case "services":
		published, forwards := 0, 0
		if s != nil {
			published, forwards = len(s.published), len(s.forwards)
		}
		return "TCP / UDP 服务", []string{fmt.Sprintf("本机发布 %d   ·   活动映射 %d", published, forwards), "按 3  查看和管理服务"}
	default:
		var lines []string
		for _, a := range slicesRecent(m.recent, 3) {
			lines = append(lines, a.stamp.Format(time.TimeOnly)+"  "+a.text)
		}
		if len(lines) == 0 {
			lines = []string{"暂无记录"}
		}
		return "最近活动", lines
	}
}
func slicesRecent(events []activityRow, n int) []activityRow {
	return events[max(0, len(events)-n):]
}

func spark(samples []rateSample, up bool) string {
	if len(samples) == 0 {
		return ""
	}
	levels := []rune("▁▂▃▄▅▆▇█")
	var peak uint64
	for _, s := range samples {
		v := s.down
		if up {
			v = s.up
		}
		peak = max(peak, v)
	}
	var out strings.Builder
	for _, s := range samples {
		v := s.down
		if up {
			v = s.up
		}
		idx := 0
		if peak > 0 {
			idx = int(float64(v) / float64(peak) * 7)
		}
		out.WriteRune(levels[idx])
	}
	return out.String()
}
