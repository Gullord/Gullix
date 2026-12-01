package tui

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"core/account"
	pb "core/core_grpc"
	"github.com/gdamore/tcell/v2"
)

const (
	overviewPage = iota
	devicesPage
	servicesPage
	topologyPage
	approvalsPage
	activityPage
	settingsPage
)

var pageNames = []string{"总览", "设备", "服务", "拓扑", "审批", "活动", "设置"}

type terminal struct {
	version                string
	host                   *localCore
	id                     localIdentity
	prefs                  preferences
	ctx                    context.Context
	workers                sync.WaitGroup
	updates                chan update
	refresh                chan struct{}
	client                 *control
	snapshot               *snapshot
	problem                string
	approvalPipe           *approvalPipe
	pending                map[string]*pb.ConnEvent
	topology               *pb.LocalTopology
	topologyNext           time.Time
	topologyLoading        bool
	topologyProblem        string
	discovery              discoveryRound
	discoveryNext          time.Time
	discoveryLoading       bool
	beaconHistory          map[string][]time.Duration
	account                *account.Status
	inventory              *inventory
	recent                 []activityRow
	rate                   rateSample
	samples                []rateSample
	jobs                   map[string]bool
	page                   int
	tabs                   [7]int
	filters                [7]string
	selected               string
	index, offset, visible int
	notice                 string
	overlay                *overlay
	pasting, quit          bool
}

type activityRow struct {
	stamp       time.Time
	level, text string
}
type actionDone struct {
	group, title, approvalID string
	result                   actionResult
	err                      error
}
type topologyDone struct {
	value *pb.LocalTopology
	err   error
}

func Run(ctx context.Context, dir, binary, version string) error {
	s, err := tcell.NewScreen()
	if err != nil {
		return fmt.Errorf("无法打开交互终端: %w", err)
	}
	return runScreen(ctx, s, dir, binary, version)
}

func runScreen(ctx context.Context, s tcell.Screen, dir, binary, version string) error {
	if err := s.Init(); err != nil {
		return fmt.Errorf("无法初始化交互终端: %w", err)
	}
	ctx, cancel := context.WithCancel(ctx)
	m := &terminal{version: version, host: &localCore{dir: dir, binary: binary}, ctx: ctx,
		updates: make(chan update, 128), refresh: make(chan struct{}, 1), pending: make(map[string]*pb.ConnEvent),
		jobs: make(map[string]bool), beaconHistory: make(map[string][]time.Duration), problem: "正在查找本机核心"}
	defer func() {
		m.workers.Wait()
		shutdown, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		_ = m.host.stop(shutdown)
	}()
	defer s.Fini()
	defer cancel()
	var err error
	m.prefs, err = loadPreferences(dir)
	if err != nil {
		m.record("WARN", err.Error())
	}
	m.id, _ = readIdentity(dir)

	events := make(chan tcell.Event, 32)
	go s.ChannelEvents(events, ctx.Done())
	s.EnablePaste()
	m.workers.Go(func() { watchCore(ctx, dir, m.refresh, m.updates) })
	if m.prefs.AutoStart && m.id.key != "" {
		m.invoke("start", nil, false)
	}
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for !m.quit {
		m.draw(s)
		select {
		case <-ctx.Done():
			return nil
		case event, ok := <-events:
			if !ok {
				return nil
			}
			switch e := event.(type) {
			case *tcell.EventKey:
				m.handleKey(e)
			case *tcell.EventPaste:
				m.pasting = e.Start()
			case *tcell.EventResize:
				s.Sync()
			case *tcell.EventError:
				return errors.New(e.Error())
			}
		case change := <-m.updates:
			m.receive(change)
			// Drain this frame's backlog once so bursts of log and speed events draw together.
			for i := 0; i < 64 && len(m.updates) > 0; i++ {
				m.receive(<-m.updates)
			}
		case now := <-tick.C:
			m.tick(now)
		}
	}
	return nil
}

func (m *terminal) tick(now time.Time) {
	for id, req := range m.pending {
		if expired(now, req) {
			delete(m.pending, id)
		}
	}
	if m.client == nil {
		return
	}
	if len(m.samples) == 40 {
		m.samples = m.samples[1:]
	}
	m.samples = append(m.samples, m.rate)
	if m.page == topologyPage && !now.Before(m.topologyNext) {
		m.queryTopology()
	}
	m.probeDiscovery(now)
}

func expired(now time.Time, req *pb.ConnEvent) bool {
	return req == nil || req.GetExpiresAtUnixMs() <= now.UnixMilli()
}

func (m *terminal) receive(change update) {
	if link, ok := change.value.(connectionState); ok {
		previous := m.client
		m.client, m.problem = change.client, link.problem
		if previous != m.client {
			m.approvalPipe, m.topology, m.discovery = nil, nil, discoveryRound{}
			clear(m.pending)
			m.rate, m.samples = rateSample{}, nil
			m.topologyLoading, m.discoveryLoading = false, false
			m.topologyProblem, m.topologyNext, m.discoveryNext = "", time.Time{}, time.Time{}
			m.inventory = nil
			if m.client != nil {
				m.snapshot = nil
				m.id, _ = readIdentity(m.host.dir)
				m.record("CORE", "已连接本机控制接口")
				if m.page == topologyPage {
					m.queryTopology()
				}
			} else {
				m.record("CORE", "本机核心已断开")
			}
		}
		return
	}
	if done, ok := change.value.(actionDone); ok {
		delete(m.jobs, done.group)
		if change.client != nil && change.client != m.client {
			return
		}
		if done.err != nil {
			m.inform("ERROR", done.title+" · "+rpcError(done.err))
			return
		}
		if done.approvalID != "" {
			delete(m.pending, done.approvalID)
		}
		if done.result.account != nil {
			m.account = done.result.account
			m.id, _ = readIdentity(m.host.dir)
		}
		if done.result.remote != nil {
			m.inventory = done.result.remote
			m.navigate(servicesPage)
			m.tabs[servicesPage] = 2
			m.filters[servicesPage] = ""
		}
		if len(done.result.detail) != 0 {
			if m.overlay == nil {
				m.showText(done.title, done.result.detail)
			} else {
				m.record("INFO", strings.Join(done.result.detail, " · "))
			}
		}
		m.inform("OK", done.title+" · "+done.result.message)
		if done.result.refresh {
			m.requestRefresh()
		}
		return
	}
	if change.client != m.client {
		return
	}
	switch v := change.value.(type) {
	case *snapshot:
		m.snapshot = v
	case rateSample:
		m.rate = v
	case activityMessage:
		m.record(v.level, v.text)
	case approvalState:
		if v.event == nil {
			m.approvalPipe = v.pipe
			clear(m.pending)
			return
		}
		if v.pipe != m.approvalPipe {
			return
		}
		if v.event.GetClosed() {
			delete(m.pending, v.event.GetCorrId())
			return
		}
		if key := v.event.GetMeta()["pub_key"]; validKey(key) && !expired(time.Now(), v.event) {
			m.pending[v.event.GetCorrId()] = v.event
			m.inform("AUTH", "收到接入请求 · "+peerName(v.event.GetMeta()["name"], key)+" · 按 5 审批")
		}
	case topologyDone:
		m.topologyLoading, m.topologyProblem = false, rpcError(v.err)
		if v.err == nil {
			m.topology = v.value
		} else if m.topology != nil {
			m.topologyProblem += " · 显示上次结果"
		}
	case discoveryRound:
		m.discoveryLoading, m.discovery = false, v
		for _, probe := range v.results {
			m.beaconHistory[probe.PublicKey] = observe(m.beaconHistory[probe.PublicKey], probe.latency)
		}
		for key := range m.beaconHistory {
			if !slices.ContainsFunc(v.pool, func(l account.Lighthouse) bool { return l.PublicKey == key }) {
				delete(m.beaconHistory, key)
			}
		}
	}
}

func (m *terminal) probeDiscovery(now time.Time) {
	if now.Before(m.discoveryNext) || m.discoveryLoading || m.snapshot == nil || m.snapshot.config == nil || m.id.serve {
		return
	}
	if !m.prefs.automaticDiscovery(m.host.dir) || (m.prefs.Discovery == nil && !m.host.owned()) {
		return
	}
	m.discoveryLoading, m.discoveryNext = true, now.Add(discoveryInterval)
	c, cfg, previous := m.client, m.snapshot.config, m.discovery
	m.workers.Go(func() { post(c.ctx, m.updates, c, checkDiscovery(c.ctx, c, cfg, previous)) })
}

func (m *terminal) queryTopology() {
	if m.client == nil || m.topologyLoading {
		return
	}
	m.topologyLoading, m.topologyNext = true, time.Now().Add(10*time.Second)
	c := m.client
	m.workers.Go(func() {
		ctx, cancel := context.WithTimeout(c.ctx, 6*time.Second)
		defer cancel()
		v, err := c.GetLocalTopology(ctx, &pb.NullRequest{})
		post(c.ctx, m.updates, c, topologyDone{v, err})
	})
}

func (m *terminal) record(level, text string) {
	if len(m.recent) == 200 {
		copy(m.recent, m.recent[1:])
		m.recent = m.recent[:199]
	}
	m.recent = append(m.recent, activityRow{time.Now(), level, text})
}

func (m *terminal) inform(level, text string) { m.notice = text; m.record(level, text) }
func (m *terminal) requestRefresh() {
	m.id, _ = readIdentity(m.host.dir)
	select {
	case m.refresh <- struct{}{}:
	default:
	}
	if m.page == topologyPage {
		m.queryTopology()
	}
}

func (m *terminal) launch(c *control, group, title, approvalID string, work func(context.Context) (actionResult, error)) {
	if m.jobs[group] {
		m.notice = "正在处理此操作"
		return
	}
	m.jobs[group], m.notice = true, title+" · 处理中…"
	m.workers.Go(func() {
		ctx := m.ctx
		if c != nil {
			ctx = c.ctx
		}
		r, err := work(ctx)
		post(m.ctx, m.updates, c, actionDone{group, title, approvalID, r, err})
	})
}

func (m *terminal) invoke(name string, values []string, complete bool) {
	cmd := lookupCommand(name)
	if cmd == nil {
		m.notice = "未知命令 · " + name
		return
	}
	if !complete && len(cmd.fields) > 0 {
		m.form(cmd, values)
		return
	}
	if cmd.confirm {
		m.confirm(cmd.title, values, func() { m.runCommand(cmd, values) })
		return
	}
	m.runCommand(cmd, values)
}

func (m *terminal) runCommand(cmd *command, args []string) {
	next, changed, err := applyPreference(m.prefs, cmd.name, args)
	if changed {
		if err == nil {
			err = next.save(m.host.dir)
		}
		if err != nil {
			m.inform("ERROR", rpcError(err))
			return
		}
		m.prefs = next
		if cmd.name == "discovery" {
			m.discoveryNext = time.Time{}
		}
		m.inform("OK", cmd.title+" · 已保存")
		return
	}
	c, group := m.client, cmd.name
	switch cmd.name {
	case "map":
		m.navigate(topologyPage)
		return
	case "connections":
		m.navigate(devicesPage)
		return
	case "help":
		m.help()
		return
	case "exit":
		m.quit = true
		return
	case "start", "stop", "restart":
		c, group = nil, "lifecycle"
	case "init", "activate", "account":
		c, group = nil, "identity"
	case "rename", "tun-mode", "trust", "untrust", "lighthouse":
		group = "config"
	}
	m.launch(c, group, cmd.title, "", func(ctx context.Context) (actionResult, error) { return execute(ctx, m.host, c, cmd.name, args) })
}

func (m *terminal) approve(id, choice string) {
	req := m.pending[id]
	if expired(time.Now(), req) || m.client == nil || m.approvalPipe == nil {
		m.notice = "这条接入请求已关闭或已过期"
		return
	}
	key, label := req.GetMeta()["pub_key"], req.GetMeta()["name"]
	c, pipe := m.client, m.approvalPipe
	m.launch(c, "approval:"+id, choice, id, func(ctx context.Context) (actionResult, error) {
		ctx, cancel := context.WithDeadline(ctx, time.UnixMilli(req.GetExpiresAtUnixMs()))
		defer cancel()
		result := actionResult{message: "已提交", refresh: true}
		if ctx.Err() != nil {
			return result, errors.New("这条接入请求已过期")
		}
		if choice == "屏蔽五分钟" || choice == "永久拉黑" {
			call, stop := context.WithTimeout(ctx, rpcTimeout)
			defer stop()
			_, err := checked(c.SetPeerBlock(call, &pb.SetPeerBlockRequest{PublicKey: key, Label: label, Temporary: choice == "屏蔽五分钟"}))
			return result, err
		}
		return result, pipe.decide(ctx, &pb.Decision{CorrId: id, Allow: choice != "拒绝", Write: choice == "信任并接受"})
	})
}

func (m *terminal) navigate(page int) {
	if page != m.page {
		m.index, m.offset, m.selected = 0, 0, ""
	}
	m.page = page
	if page == topologyPage && time.Now().After(m.topologyNext) {
		m.queryTopology()
	}
}

func (m *terminal) handleKey(key *tcell.EventKey) {
	if key.Key() == tcell.KeyCtrlC && !m.pasting {
		m.quit = true
		return
	}
	if m.overlay != nil {
		m.handleOverlay(key)
		return
	}
	if m.pasting {
		return
	}
	switch key.Key() {
	case tcell.KeyF1:
		m.help()
	case tcell.KeyEsc:
		m.setFilter("")
	case tcell.KeyTab, tcell.KeyBacktab:
		if n := len(tabs(m.page)); n > 1 {
			diff := 1
			if key.Key() == tcell.KeyBacktab {
				diff = -1
			}
			m.tabs[m.page] = (m.tabs[m.page] + diff + n) % n
			m.index, m.offset, m.selected = 0, 0, ""
		}
	case tcell.KeyUp:
		m.move(-1)
	case tcell.KeyDown:
		m.move(1)
	case tcell.KeyPgUp:
		m.move(-m.visible)
	case tcell.KeyPgDn:
		m.move(m.visible)
	case tcell.KeyHome:
		m.move(-m.index)
	case tcell.KeyEnd:
		m.move(len(m.rows()))
	case tcell.KeyEnter:
		if rows := m.rows(); m.index < len(rows) {
			m.choose(rows[m.index])
		}
	case tcell.KeyCtrlR:
		m.requestRefresh()
	case tcell.KeyRune:
		switch r := key.Rune(); {
		case r >= '1' && r <= '7':
			m.navigate(int(r - '1'))
		case r == '?':
			m.help()
		case r == ':' || r == '/':
			m.commandPalette()
		case r == 'q':
			m.quit = true
		case r == 'r':
			m.requestRefresh()
		case r == 'j':
			m.move(1)
		case r == 'k':
			m.move(-1)
		case r == 'f':
			m.filterBox()
		case r == 'a':
			m.primary()
		}
	}
}

func (m *terminal) primary() {
	switch m.page {
	case devicesPage:
		name := []string{"connect", "connect", "trust", "block", "lighthouse"}[m.tabs[devicesPage]]
		m.invoke(name, nil, false)
	case servicesPage:
		name := "forward"
		if m.tabs[servicesPage] == 2 {
			name = "remote"
		}
		m.invoke(name, nil, false)
	case overviewPage, settingsPage:
		if m.id.key == "" {
			m.invoke("init", nil, false)
		} else if m.client == nil {
			m.invoke("start", nil, true)
		} else {
			m.navigate(settingsPage)
		}
	case topologyPage:
		m.queryTopology()
	case activityPage:
		m.filterBox()
	}
}

func (m *terminal) move(delta int) {
	if m.page == overviewPage {
		m.offset = max(0, m.offset+delta)
		return
	}
	rows := m.rows()
	if len(rows) == 0 {
		return
	}
	m.index = min(max(m.index+delta, 0), len(rows)-1)
	m.selected = rows[m.index].id
}

func (m *terminal) setFilter(text string) {
	m.filters[m.page], m.index, m.offset, m.selected = text, 0, 0, ""
}

func splitCommand(line string) ([]string, error) {
	var values []string
	var word strings.Builder
	var quote rune
	started := false
	for _, r := range line {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				word.WriteRune(r)
			}
		case r == '"' || r == '\'':
			quote, started = r, true
		case unicode.IsSpace(r):
			if started {
				values = append(values, word.String())
				word.Reset()
				started = false
			}
		default:
			word.WriteRune(r)
			started = true
		}
	}
	if quote != 0 {
		return nil, errors.New("引号尚未闭合")
	}
	if started {
		values = append(values, word.String())
	}
	return values, nil
}

func (m *terminal) parseCommand(line string) error {
	words, err := splitCommand(strings.TrimLeft(strings.TrimSpace(line), "/:"))
	if err != nil {
		return err
	}
	if len(words) == 0 {
		return errors.New("输入命令或用 ↑↓ 选择")
	}
	cmd := lookupCommand(words[0])
	if cmd == nil {
		return errors.New("找不到该命令")
	}
	args := words[1:]
	if len(args) == 0 {
		m.invoke(cmd.name, nil, false)
		return nil
	}
	if cmd.name == "activate" {
		return errors.New("请通过隐藏输入框填写激活 Key")
	}
	if len(args) > len(cmd.fields) {
		return errors.New("参数太多，可用引号输入空格")
	}
	for i, f := range cmd.fields {
		if !f.optional && arg(args, i) == "" {
			return fmt.Errorf("缺少参数 · %s", f.label)
		}
	}
	for len(args) < len(cmd.fields) {
		args = append(args, "")
	}
	m.invoke(cmd.name, args, true)
	return nil
}
