package tui

import (
	"context"
	"time"
)

func (m *terminal) startSavedAccountCheck() {
	if m.id.serve {
		return
	}
	saved, err := savedAccountCredentials(m.host.dir)
	if err != nil {
		m.accountProblem = rpcMessage(err)
		m.record("WARN", tr("无法读取本机绑定凭据 · %s", "Could not read saved account credentials · %s", m.accountProblem))
		return
	}
	if saved {
		m.startAccountCheck()
	}
}

func (m *terminal) startAccountCheck() {
	if m.accountChecking {
		m.notice = tr("官网账号验证正在进行", "Account verification is already in progress")
		return
	}
	saved, err := savedAccountCredentials(m.host.dir)
	if err != nil {
		m.accountProblem = rpcMessage(err)
		m.inform("ERROR", tr("无法读取本机绑定凭据 · %s", "Could not read saved account credentials · %s", m.accountProblem))
		return
	}
	if !saved {
		m.account = nil
		m.accountProblem = message{}
		m.inform("WARN", tr("此设备尚未激活，请先导入官网控制台中的激活 Key", "This device is not activated. Import an activation key from the portal first"))
		return
	}
	m.account, m.accountProblem, m.accountChecking = nil, message{}, true
	m.notice = tr("官网账号验证 · 处理中…", "Account verification · In progress…")
	m.workers.Go(func() {
		ctx, cancel := context.WithTimeout(m.ctx, 20*time.Second)
		defer cancel()
		status, _, err := m.host.checkAccount(ctx, true)
		post(m.ctx, m.updates, nil, accountCheckDone{status, err})
	})
}
