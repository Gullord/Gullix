package JettyNat

import (
	"encoding/json"
	"net"
	"net/netip"
	"os"
	"strconv"
	"strings"
)

// ForwardListenAddress validates the address requested on the consuming device.
// Resolve localhost locally so peers using the IP-only forwarding protocol
// receive an IP literal regardless of their own hostname configuration.
func ForwardListenAddress(addr string) (string, bool) {
	addr = strings.TrimSpace(addr)
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "", false
	}
	number, err := strconv.ParseUint(port, 10, 16)
	if err != nil || number == 0 {
		return "", false
	}
	if strings.EqualFold(host, "localhost") && !strings.HasPrefix(addr, "[") {
		host = "127.0.0.1"
	}
	ip, err := netip.ParseAddr(host)
	if err != nil || ip.Zone() != "" || strings.HasPrefix(addr, "[") != ip.Is6() {
		return "", false
	}
	return net.JoinHostPort(ip.String(), strconv.FormatUint(number, 10)), true
}

func loadForwardRules(path string) (map[string]*ForwardServer, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, &ConfigError{Code: "CONFIG_READ", Path: path, Field: "ForwardConfig.ForwardPath", Message: "转发规则无法读取；请先初始化或恢复规则文件", Cause: err}
	}
	rules := make(map[string]*ForwardServer)
	if len(data) == 0 {
		return rules, nil
	}
	if err := json.Unmarshal(data, &rules); err != nil || rules == nil {
		return nil, &ConfigError{Code: "CONFIG_PARSE", Path: path, Field: "ForwardConfig.ForwardPath", Message: "转发规则必须是 JSON 对象"}
	}
	if len(rules) > MaxForward {
		return nil, &ConfigError{Code: "CONFIG_INVALID", Path: path, Field: "ForwardConfig.ForwardPath", Message: "转发规则数量超出限制"}
	}
	for name, rule := range rules {
		if name == "" || rule == nil || !IsValidIPPort(rule.LAddr) || (rule.Proto != "tcp" && rule.Proto != "udp") {
			return nil, &ConfigError{Code: "CONFIG_INVALID", Path: path, Field: "ForwardConfig.ForwardPath", Message: "转发规则包含空项、非法地址或不支持的协议"}
		}
	}
	return rules, nil
}
