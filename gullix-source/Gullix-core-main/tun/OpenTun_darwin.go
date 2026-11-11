//go:build darwin

package tun

import (
	"context"
	"fmt"
	"net"
	"os/exec"
	"sync"

	"github.com/songgao/water"
)

type macTunDevice struct {
	ifce *water.Interface
	once sync.Once
	done chan struct{}
}

func (d *macTunDevice) Read(p []byte) (int, error)  { return d.ifce.Read(p) }
func (d *macTunDevice) Write(p []byte) (int, error) { return d.ifce.Write(p) }
func (d *macTunDevice) Name() string                { return d.ifce.Name() }
func (d *macTunDevice) Close() error {
	var err error
	d.once.Do(func() { err = d.ifce.Close(); close(d.done) })
	return err
}

// macOS allocates an utun interface; the Windows/Linux interface name is ignored.
func OpenTun(ctx context.Context, name, virtualIP, cidr string) (Device, error) {
	ip := net.ParseIP(virtualIP)
	_, network, err := net.ParseCIDR(cidr)
	if err != nil || ip == nil || ip.To4() == nil || network == nil || !network.Contains(ip) {
		return nil, fmt.Errorf("invalid IPv4 TUN address or network")
	}
	ifce, err := water.New(water.Config{DeviceType: water.TUN})
	if err != nil {
		return nil, fmt.Errorf("create macOS utun (requires administrator privileges): %w", err)
	}
	device := &macTunDevice{ifce: ifce, done: make(chan struct{})}
	mask := net.IP(network.Mask).String()
	if out, err := exec.Command("/sbin/ifconfig", ifce.Name(), "inet", ip.String(), ip.String(), "netmask", mask, "mtu", "1400", "up").CombinedOutput(); err != nil {
		device.Close()
		return nil, fmt.Errorf("configure utun: %w: %s", err, out)
	}
	if out, err := exec.Command("/sbin/route", "-n", "add", "-net", network.String(), "-interface", ifce.Name()).CombinedOutput(); err != nil {
		device.Close()
		return nil, fmt.Errorf("add utun route: %w: %s", err, out)
	}
	go func() {
		select {
		case <-ctx.Done():
			device.Close()
		case <-device.done:
		}
	}()
	return device, nil
}
