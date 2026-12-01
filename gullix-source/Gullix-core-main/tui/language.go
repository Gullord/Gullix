package tui

import (
	"fmt"
	"os"
	"path/filepath"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gopkg.in/ini.v1"
)

type language string

const (
	chinese language = "zh-CN"
	english language = "en"
)

func (l language) supported() bool { return l == chinese || l == english }

func (l language) name() string { return l.text("简体中文", "English") }

func (l language) text(zh, en string) string {
	if l == english {
		return en
	}
	return zh
}

func (l language) format(zh, en string, args ...any) string {
	return fmt.Sprintf(l.text(zh, en), args...)
}

// Installer defaults live alongside the executable. A saved profile preference takes precedence.
func installerLanguage() language {
	exe, err := os.Executable()
	if err != nil {
		return chinese
	}
	cfg, err := ini.Load(filepath.Join(filepath.Dir(exe), "gullix-tui.ini"))
	if err == nil {
		l := language(cfg.Section("Terminal").Key("Language").String())
		if l.supported() {
			return l
		}
	}
	return chinese
}

// Messages from background work are rendered in the current language when displayed.
// Keep arguments separate so device names, paths, and core output remain verbatim.
type message struct {
	zh, en string
	args   []any
}

func tr(zh, en string, args ...any) message { return message{zh, en, args} }

func literal(value string) message { return tr(value, value) }

func (m message) render(l language) string {
	if len(m.args) == 0 {
		return l.text(m.zh, m.en)
	}
	args := make([]any, len(m.args))
	for i, arg := range m.args {
		if nested, ok := arg.(message); ok {
			arg = nested.render(l)
		}
		args[i] = arg
	}
	return l.format(m.zh, m.en, args...)
}

func (m message) Error() string { return m.render(chinese) }

func renderLines(lines []message, l language) []string {
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = line.render(l)
	}
	return out
}

type wrappedMessage struct {
	message
	cause error
}

func (e wrappedMessage) Unwrap() error { return e.cause }

func wrapMessage(err error, zh, en string) error {
	return wrappedMessage{tr(zh, en, rpcMessage(err)), err}
}

func rpcMessage(err error) message {
	switch e := err.(type) {
	case nil:
		return message{}
	case message:
		return e
	case wrappedMessage:
		return e.message
	}
	s, ok := status.FromError(err)
	if !ok {
		s = status.FromContextError(err)
	}
	switch s.Code() {
	case codes.Unimplemented:
		return tr("核心版本过旧，请更新到配套的 0.7.3 核心", "Update to the bundled Gullix 0.7.3 core")
	case codes.DeadlineExceeded:
		return tr("操作超时", "Operation timed out")
	case codes.Canceled:
		return tr("操作已取消", "Operation canceled")
	}
	return literal(s.Message())
}
