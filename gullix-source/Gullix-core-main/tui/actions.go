package tui

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"core/account"
	pb "core/core_grpc"
	"core/desktopinit"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type field struct {
	label, initial   string
	optional, secret bool
}

func input(label string) field         { return field{label: label} }
func preset(label, value string) field { return field{label: label, initial: value} }
func optional(label string) field      { return field{label: label, optional: true} }

type command struct {
	name, title string
	confirm     bool
	fields      []field
}

var commands = []command{
	{"connect", "连接设备", false, []field{input("地址 host:port / [IPv6]:port 或 64 位设备公钥"), optional("指定对端公钥以校验身份并允许发现回退")}},
	{"peer", "查询设备流量、丢包和详情", false, []field{input("设备名称或公钥")}},
	{"reconnect", "重新连接设备", false, []field{input("设备名称或公钥")}},
	{"disconnect", "断开设备", true, []field{input("设备名称或公钥")}},
	{"remove", "断开并移除设备", true, []field{input("设备名称或公钥")}},
	{"trust", "永久信任设备", true, []field{input("64 位设备公钥"), optional("备注")}},
	{"untrust", "移除设备信任", true, []field{input("64 位设备公钥")}},
	{"block", "加入永久黑名单", true, []field{input("64 位设备公钥"), optional("备注")}},
	{"pause", "屏蔽设备五分钟", true, []field{input("64 位设备公钥"), optional("备注")}},
	{"unblock", "解除屏蔽", true, []field{input("64 位设备公钥")}},
	{"favorite", "切换收藏", false, []field{input("64 位设备公钥")}},
	{"hide-history", "从终端隐藏一条设备历史", true, []field{input("64 位设备公钥")}},
	{"restore-history", "恢复全部隐藏的历史", false, nil},
	{"peers", "查询对端相邻节点", false, []field{input("设备名称或公钥")}},
	{"link", "请求两个已知节点建立连接", false, []field{input("源设备名称或公钥"), input("目标设备公钥或地址")}},
	{"tun", "与指定设备建立 TUN 隧道", false, []field{input("设备名称或公钥")}},
	{"remote", "浏览设备发布的服务", false, []field{input("设备名称或公钥")}},
	{"forward", "发布本机 TCP / UDP 服务", false, []field{preset("协议 tcp / udp", "tcp"), preset("目标 IP", "127.0.0.1"), optional("备注"), input("端口，多个端口用 | 分隔")}},
	{"unpublish", "停止发布服务", true, []field{input("服务名称")}},
	{"open", "把远端服务映射到本机", false, []field{input("对端设备名称或公钥"), input("远端服务名称"), preset("本机回环地址和端口", "127.0.0.1:8080")}},
	{"close-forward", "停止服务映射", true, []field{input("对端设备名称或公钥"), input("映射名称")}},
	{"lighthouse", "连接自定义灯塔并校验公钥", true, []field{input("灯塔地址 host:port"), input("64 位灯塔公钥"), input("灯塔名称")}},
	{"discovery", "设定自动灯塔发现", false, []field{preset("on / off", "on")}},
	{"ipv6", "设定 IPv6 发现优先", false, []field{preset("on / off", "on")}},
	{"tun-mode", "设定本机 TUN 开关", false, []field{preset("on / off", "on")}},
	{"rename", "修改设备名称（重启核心后生效）", false, []field{input("新的设备名称")}},
	{"init", "创建本机设备身份", false, []field{input("设备名称")}},
	{"activate", "导入官网激活 Key", false, []field{{label: "GX1- 激活 Key（隐藏输入）", secret: true}}},
	{"account", "验证官网账号和设备绑定", false, nil},
	{"start", "启动核心", false, nil},
	{"stop", "停止此终端启动的核心", true, nil},
	{"restart", "重启此终端管理的核心", true, nil},
	{"autostart", "设定打开终端时启动核心", false, []field{preset("on / off", "on")}},
	{"overview", "调整总览卡片和显示顺序", false, []field{input("core / network / traffic / peers / services / history / activity"), input("up / down / toggle")}},
	{"card-size", "调整总览卡片宽度和高度", false, []field{input("core / network / traffic / peers / services / history / activity"), preset("宽度 half / wide / full", "half"), preset("高度 auto / compact / normal / tall", "auto")}},
	{"overview-reset", "恢复总览默认设置", false, nil},
	{"layout", "设定总览布局", false, []field{preset("auto / stack / grid", "auto")}},
	{"theme", "设定终端配色", false, []field{preset("dark / light", "dark")}},
	{"map", "打开连接拓扑", false, nil},
	{"connections", "打开设备表", false, nil},
	{"help", "显示键盘快捷键", false, nil},
	{"exit", "退出 Gullix TUI", false, nil},
}

func lookupCommand(name string) *command {
	switch name {
	case "pubkey":
		name = "connect"
	case "topology":
		name = "map"
	case "quit", "q":
		name = "exit"
	}
	for i := range commands {
		if commands[i].name == name {
			return &commands[i]
		}
	}
	return nil
}

func rpcError(err error) string {
	if err == nil {
		return ""
	}
	switch status.Code(err) {
	case codes.Unimplemented:
		return "核心版本过旧，请更新到配套的 0.7.3 核心"
	case codes.DeadlineExceeded:
		return "操作超时"
	case codes.Canceled:
		return "操作已取消"
	}
	if s, ok := status.FromError(err); ok {
		return s.Message()
	}
	return err.Error()
}

func checked(r *pb.BaseResponse, err error) (string, error) {
	if err != nil {
		return "", err
	}
	if !r.GetSuccess() {
		if r.GetMessage() == "" {
			return "", errors.New("核心拒绝操作")
		}
		return "", errors.New(r.GetMessage())
	}
	if r.GetMessage() == "" {
		return "操作已完成", nil
	}
	return r.GetMessage(), nil
}

func onOff(value string) (bool, error) {
	switch value {
	case "on":
		return true, nil
	case "off":
		return false, nil
	default:
		return false, errors.New("请输入 on 或 off")
	}
}

type inventory struct {
	device   string
	services []*pb.ForwardServerDTO
}
type actionResult struct {
	message string
	detail  []string
	remote  *inventory
	account *account.Status
	refresh bool
}

func execute(ctx context.Context, host *localCore, c *control, name string, args []string) (actionResult, error) {
	result := actionResult{message: "操作已完成", refresh: true}
	switch name {
	case "init":
		_, err := desktopinit.Create(host.dir, args[0])
		result.message = "设备身份已创建，可启动核心"
		return result, err
	case "start", "stop", "restart":
		var err error
		if name != "start" {
			if name == "stop" && !host.owned() {
				return result, errors.New("此核心的生命周期由启动它的程序管理")
			}
			shutdown, cancel := context.WithTimeout(ctx, 5*time.Second)
			err = host.stop(shutdown)
			cancel()
			if err != nil {
				return result, err
			}
		}
		if name != "stop" {
			err = host.start(ctx)
		}
		return result, err
	case "activate", "account":
		client, err := account.DefaultClient()
		if err != nil {
			return result, err
		}
		if name == "activate" {
			result.account, err = client.Activate(ctx, host.dir, args[0])
		} else {
			result.account, err = client.Check(ctx, host.dir)
		}
		result.message = "官网账号和设备绑定已验证"
		return result, err
	}
	if c == nil {
		return result, errors.New("请先启动或连接本机核心")
	}
	timeout := rpcTimeout
	switch name {
	case "connect", "reconnect", "link", "tun":
		timeout = 90 * time.Second
	case "lighthouse":
		timeout = 22 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	peer := func() *pb.GetInfoByNameRequest { return &pb.GetInfoByNameRequest{Name: args[0]} }
	set := func(r *pb.BaseResponse, err error) (actionResult, error) {
		result.message, err = checked(r, err)
		return result, err
	}
	switch name {
	case "connect":
		target, expected := args[0], strings.ToLower(args[1])
		if validKey(target) {
			target = strings.ToLower(target)
		} else if !validEndpoint(target) {
			return result, errors.New("请输入有效设备公钥或 host:port 地址")
		}
		if expected != "" {
			if !validKey(expected) || !validEndpoint(target) {
				return result, errors.New("固定公钥校验仅用于地址连接")
			}
			view, err := c.GetViewInfo(ctx, &pb.NullRequest{})
			if err != nil {
				return result, err
			}
			if !view.GetSupportsPinnedAddressFallback() {
				return result, errors.New("当前核心不支持地址公钥固定校验，请升级核心")
			}
		}
		return set(c.Connect(ctx, &pb.ConnectRequest{Target: target, ExpectedPeerKey: expected}))
	case "reconnect":
		return set(c.ReconnectInfoByName(ctx, peer()))
	case "disconnect":
		return set(c.DisconnectInfoByName(ctx, peer()))
	case "remove":
		return set(c.RemoveInfoByName(ctx, peer()))
	case "tun":
		return set(c.StartTunMode(ctx, peer()))
	case "link":
		return set(c.JettyConnect(ctx, &pb.JettyConnectRequest{From: args[0], Target: args[1]}))
	case "trust", "untrust":
		return set(c.TrustPeer(ctx, &pb.TrustPeerRequest{PublicKey: strings.ToLower(args[0]), Label: arg(args, 1), Remove: name == "untrust"}))
	case "block", "pause", "unblock":
		return set(c.SetPeerBlock(ctx, &pb.SetPeerBlockRequest{PublicKey: strings.ToLower(args[0]), Label: arg(args, 1), Remove: name == "unblock", Temporary: name == "pause"}))
	case "forward":
		return set(c.SetNewForward(ctx, &pb.SetNewForwardRequest{IP: args[1], Proto: strings.ToLower(args[0]), Notice: args[2], Ports: strings.Split(args[3], "|")}))
	case "unpublish":
		return set(c.DeleteForward(ctx, &pb.DeleteForwardServerRequest{ForwardName: []string{args[0]}}))
	case "open":
		return set(c.OpenForward(ctx, &pb.OpenForwardRequest{TargetName: args[0], ForwardName: args[1], ListenAddr: args[2]}))
	case "close-forward":
		return set(c.StopOnForwardServer(ctx, &pb.StopOnForwardServerRequest{InfoName: args[0], ForwardName: args[1]}))
	case "remote":
		r, err := c.GetInfoForwards(ctx, peer())
		if err != nil {
			return result, err
		}
		if !r.GetSuccess() {
			return result, errors.New("无法读取远端服务")
		}
		result.remote = &inventory{args[0], r.GetList()}
		result.message = fmt.Sprintf("发现 %d 个远端服务", len(r.GetList()))
		return result, nil
	case "peer":
		err := inspectPeer(ctx, c, peer(), &result)
		return result, err
	case "peers":
		v, err := c.GetInfoConnections(ctx, peer())
		if err != nil {
			return result, err
		}
		if !v.GetSuccess() {
			return result, errors.New("无法查询相邻节点")
		}
		result.detail = append([]string{fmt.Sprintf("相邻节点 %d", len(v.GetList()))}, v.GetList()...)
		return result, nil
	case "ipv6":
		enabled, err := onOff(args[0])
		if err != nil {
			return result, err
		}
		return set(c.SetDiscoveryPreferences(ctx, &pb.DiscoveryPreferences{PreferIPv6: enabled}))
	case "rename", "tun-mode", "lighthouse":
		r, err := c.GetCoreConfig(ctx, &pb.GetCoreConfigRequest{})
		cfg := r.GetData()
		if err != nil {
			return result, err
		}
		if cfg == nil {
			return result, errors.New("无法读取核心配置")
		}
		switch name {
		case "rename":
			cfg.Name = args[0]
		case "tun-mode":
			cfg.TunOn, err = onOff(args[0])
			if err != nil {
				return result, err
			}
		case "lighthouse":
			return result, connectLighthouse(ctx, c, cfg, account.Lighthouse{Name: args[2], Address: args[0], PublicKey: strings.ToLower(args[1])})
		}
		return set(c.UpdateConfig(ctx, &pb.UpdateConfigRequest{Data: cfg}))
	}
	return result, errors.New("未知操作")
}

func inspectPeer(ctx context.Context, c *control, peer *pb.GetInfoByNameRequest, result *actionResult) error {
	r, err := c.GetInfoByName(ctx, peer)
	if err != nil {
		return err
	}
	d := r.GetData()
	if d == nil {
		return errors.New("设备不存在")
	}
	result.detail = peerDetails(d)
	traffic, err := c.GetPeerTraffic(ctx, &pb.PeerTrafficRequest{PublicKey: d.GetPublicKey()})
	if err != nil {
		result.detail = append(result.detail, "累计流量 · "+rpcError(err))
		return nil
	}
	result.detail = append(result.detail,
		"累计发送  "+formatBytes(traffic.GetBytesSent()), "累计接收  "+formatBytes(traffic.GetBytesReceived()),
		fmt.Sprintf("丢包估算  %.2f%%", traffic.GetLossRate()*100))
	return nil
}

func applyPreference(current preferences, name string, args []string) (preferences, bool, error) {
	next := current
	switch name {
	case "favorite", "hide-history":
		key := strings.ToLower(args[0])
		if !validKey(key) {
			return current, true, errors.New("需要 64 位设备公钥")
		}
		if name == "favorite" {
			next.Favorites = maps.Clone(current.Favorites)
			if next.Favorites[key] {
				delete(next.Favorites, key)
			} else {
				next.Favorites[key] = true
			}
		} else {
			next.HiddenHistory = maps.Clone(current.HiddenHistory)
			next.HiddenHistory[key] = true
		}
	case "restore-history":
		next.HiddenHistory = make(map[string]bool)
	case "overview-reset":
		next.Cards = slices.Clone(overviewCards)
		next.HiddenCards = make(map[string]bool)
		next.CardSizes = make(map[string]cardSize)
		next.Layout = "auto"
	case "overview":
		idx := slices.Index(next.Cards, args[0])
		if idx < 0 {
			return current, true, errors.New("未知总览卡片")
		}
		if args[1] == "toggle" {
			next.HiddenCards = maps.Clone(current.HiddenCards)
			next.HiddenCards[args[0]] = !next.HiddenCards[args[0]]
		} else {
			offset := 1
			if args[1] == "up" {
				offset = -1
			} else if args[1] != "down" {
				return current, true, errors.New("请输入 up、down 或 toggle")
			}
			other := idx + offset
			if other >= 0 && other < len(next.Cards) {
				next.Cards = slices.Clone(current.Cards)
				next.Cards[idx], next.Cards[other] = next.Cards[other], next.Cards[idx]
			}
		}
	case "card-size":
		if !slices.Contains(current.Cards, args[0]) {
			return current, true, errors.New("未知总览卡片")
		}
		if !slices.Contains([]string{"half", "wide", "full"}, args[1]) || !slices.Contains([]string{"auto", "compact", "normal", "tall"}, args[2]) {
			return current, true, errors.New("请输入有效的卡片宽度和高度")
		}
		next.CardSizes = maps.Clone(current.CardSizes)
		next.CardSizes[args[0]] = cardSize{args[1], args[2]}
	case "layout":
		if !slices.Contains([]string{"auto", "stack", "grid"}, args[0]) {
			return current, true, errors.New("请输入 auto、stack 或 grid")
		}
		next.Layout = args[0]
	case "theme":
		if args[0] != "dark" && args[0] != "light" {
			return current, true, errors.New("请输入 dark 或 light")
		}
		next.Theme = args[0]
	case "autostart", "discovery":
		v, err := onOff(args[0])
		if err != nil {
			return current, true, err
		}
		if name == "autostart" {
			next.AutoStart = v
		} else {
			next.Discovery = &v
		}
	default:
		return current, false, nil
	}
	return next, true, nil
}

func arg(args []string, i int) string {
	if i < len(args) {
		return args[i]
	}
	return ""
}
