package load

import (
	"context"
	"core/account"
	"core/engine"
	JettyNat "core/jetty_nat"
	"core/logger"
	"core/telemetry"
	"fmt"
	"sync"
)

func Load(ctx context.Context, cancel context.CancelFunc) (wge *sync.WaitGroup, err error) {
	appCfg, err := JettyNat.LoadConfig(JettyNat.ConfigPath)
	if err != nil {
		logger.Sugar.Error("加载配置文件失败:", err)
		return nil, err
	}

	m, err := JettyNat.CreatManager(appCfg)
	if err != nil {
		return nil, fmt.Errorf("网络引擎启动失败: %w", err)
	}

	var wg sync.WaitGroup
	engine.SetPassKey(appCfg.Key.PassKey)
	engine.SetShutdown(cancel)
	engine.InitEngine(m)
	if err := engine.StartGRPCServer(ctx, &wg, m, appCfg.Common.CoreGRPCAddr, "./config/control-cert.pem"); err != nil {
		m.Cancel()
		if m.QUICTransport != nil {
			_ = m.QUICTransport.Close()
		}
		JettyNat.SetManager(nil)
		return nil, fmt.Errorf("核心控制接口启动失败: %w", err)
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		account.RunConnectionReports(ctx, ".", func() telemetry.Snapshot { return m.ConnectionSnapshot() })
	}()
	return &wg, nil
}
