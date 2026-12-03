package tui

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"core/account"
	pb "core/core_grpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"gopkg.in/ini.v1"
)

const rpcTimeout = 4 * time.Second

func DataDirectory(override string) (string, error) {
	if override != "" {
		return filepath.Abs(override)
	}
	// Existing node deployments invoked the console from the identity directory.
	if _, err := os.Stat(filepath.Join("config", "core.ini")); err == nil {
		return os.Getwd()
	}
	if runtime.GOOS == "windows" {
		if dir := os.Getenv("LOCALAPPDATA"); dir != "" {
			return filepath.Join(dir, "Gullix", "Terminal"), nil
		}
	} else if dir := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(dir) {
		return filepath.Join(dir, "gullix"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", "gullix"), nil
}

type localIdentity struct {
	name, key, address, pass string
	serve                    bool
}

func readIdentity(dir string) (localIdentity, error) {
	cfg, err := ini.Load(filepath.Join(dir, "config", "core.ini"))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return localIdentity{}, tr("尚未初始化数据目录 %s", "No identity has been created in %s", dir)
		}
		// INI parsing errors can include the original line, which may contain secrets.
		return localIdentity{}, tr("无法读取 config/core.ini，请检查文件和格式", "Could not read config/core.ini. Check the file and its format")
	}
	common, keys := cfg.Section("CommonConfig"), cfg.Section("KeyConfig")
	id := localIdentity{name: common.Key("name").String(), key: keys.Key("PublicKey").String(),
		address: common.Key("CoreGRPCAddr").MustString("127.0.0.1:9000"), pass: keys.Key("PassKey").String(),
		serve: cfg.Section("LighthouseConfig").Key("Serve").MustBool(false)}
	host, port, err := net.SplitHostPort(id.address)
	n, portErr := strconv.Atoi(port)
	if err != nil || portErr != nil || n < 1 || n > 65535 ||
		(!strings.EqualFold(host, "localhost") && !net.ParseIP(host).IsLoopback()) {
		return id, tr("控制接口必须使用本机回环地址和有效端口", "The control interface requires a loopback address and valid port")
	}
	if id.pass == "" || !validKey(id.key) {
		return id, tr("本机公钥或控制密钥无效", "Invalid local public key or control secret")
	}
	return id, nil
}

type localAuth string

func (key localAuth) GetRequestMetadata(context.Context, ...string) (map[string]string, error) {
	return map[string]string{"x-gullix-key": string(key)}, nil
}
func (localAuth) RequireTransportSecurity() bool { return true }

type control struct {
	pb.CoreEngineClient
	conn *grpc.ClientConn
	ctx  context.Context
}

func openControl(ctx context.Context, dir string) (*control, *pb.GetViewInfoResponse, error) {
	id, err := readIdentity(dir)
	if err != nil {
		return nil, nil, err
	}
	cert, err := os.ReadFile(filepath.Join(dir, "config", "control-cert.pem"))
	if err != nil {
		return nil, nil, tr("核心未运行或控制证书不可读", "The core is offline or the control certificate is unreadable")
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(cert) {
		return nil, nil, tr("本机控制证书格式无效", "Invalid local control certificate format")
	}
	conn, err := grpc.NewClient("passthrough:///"+id.address, grpc.WithNoProxy(),
		grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{
			RootCAs: roots, ServerName: "localhost", MinVersion: tls.VersionTLS12,
		})), grpc.WithPerRPCCredentials(localAuth(id.pass)))
	if err != nil {
		return nil, nil, err
	}
	client := &control{CoreEngineClient: pb.NewCoreEngineClient(conn), conn: conn, ctx: ctx}
	call, cancel := context.WithTimeout(ctx, 1200*time.Millisecond)
	defer cancel()
	view, err := client.GetViewInfo(call, &pb.NullRequest{}, grpc.WaitForReady(true))
	if err != nil {
		_ = conn.Close()
		return nil, nil, wrapMessage(err, "核心离线或本机证书、控制密钥不匹配: %s", "The core is offline or the local certificate or control key does not match: %s")
	}
	return client, view, nil
}

func WriteStatus(ctx context.Context, dir string, w io.Writer) (err error) {
	defer func() {
		if err != nil {
			prefs, _ := loadPreferences(dir, installerLanguage())
			err = wrappedMessage{literal(rpcMessage(err).render(prefs.Language)), err}
		}
	}()
	client, view, err := openControl(ctx, dir)
	if err != nil {
		return err
	}
	defer client.conn.Close()
	id, err := readIdentity(dir)
	if err != nil {
		return err
	}
	return json.NewEncoder(w).Encode(map[string]any{
		"state": "online", "publicKey": id.key, "dataDirectory": dir,
		"network": view.GetNetworkDiagnostic(), "peers": view.GetConnectionNum(), "forwards": view.GetOnForwardNum(),
	})
}

type childCore struct {
	cmd   *exec.Cmd
	done  chan struct{}
	owner *os.File
	err   error // Published by closing done.
}

func (p *childCore) running() bool {
	if p == nil {
		return false
	}
	select {
	case <-p.done:
		return false
	default:
		return true
	}
}

type localCore struct {
	dir, binary string
	mu          sync.Mutex
	child       atomic.Pointer[childCore]
	accountMu   sync.Mutex
	account     *account.Status
	accountAt   time.Time
}

func (l *localCore) executable() (string, error) {
	if l.binary != "" {
		return filepath.Abs(l.binary)
	}
	name := "gullix-core"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if self, err := os.Executable(); err == nil {
		if resolved, err := filepath.EvalSymlinks(self); err == nil {
			self = resolved
		}
		binary := filepath.Join(filepath.Dir(self), name)
		if fi, err := os.Stat(binary); err == nil && fi.Mode().IsRegular() {
			return binary, nil
		}
	}
	if binary, err := exec.LookPath(name); err == nil {
		return binary, nil
	}
	return "", tr("未找到 gullix-core，请使用完整节点包或通过 --core 指定路径", "Could not find gullix-core. Use the full node package or pass its path with --core")
}

func savedAccountCredentials(dir string) (bool, error) {
	_, err := os.Stat(filepath.Join(dir, "config", "account.json"))
	if os.IsNotExist(err) {
		return false, nil
	}
	return err == nil, err
}

func (l *localCore) checkAccount(ctx context.Context, force bool) (*account.Status, bool, error) {
	saved, err := savedAccountCredentials(l.dir)
	if err != nil {
		return nil, true, err
	}
	if !saved {
		return nil, false, nil
	}
	l.accountMu.Lock()
	defer l.accountMu.Unlock()
	if !force && l.account != nil && time.Since(l.accountAt) < 30*time.Second {
		return l.account, true, nil
	}
	portal, err := account.DefaultClient()
	if err != nil {
		l.account, l.accountAt = nil, time.Time{}
		return nil, true, err
	}
	status, err := portal.Check(ctx, l.dir)
	if err != nil {
		l.account, l.accountAt = nil, time.Time{}
		return nil, true, err
	}
	l.account, l.accountAt = status, time.Now()
	return status, true, nil
}

func (l *localCore) rememberAccountCheck(status *account.Status) {
	if status == nil {
		return
	}
	l.accountMu.Lock()
	l.account, l.accountAt = status, time.Now()
	l.accountMu.Unlock()
}

func (l *localCore) start(ctx context.Context) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.child.Load().running() {
		return tr("本终端已启动核心", "This terminal has already started the core")
	}
	id, err := readIdentity(l.dir)
	if err != nil {
		return err
	}
	// An existing service (including one still handshaking) belongs to its launcher.
	if occupied, err := net.DialTimeout("tcp", id.address, 300*time.Millisecond); err == nil {
		_ = occupied.Close()
		return tr("控制端口已使用；若为 Gullix 核心，终端会自动附加", "The control port is in use. The terminal will attach if it is a Gullix core")
	}
	binary, err := l.executable()
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	reader, owner, err := os.Pipe()
	if err != nil {
		return err
	}
	defer reader.Close()
	ready, writer, err := os.Pipe()
	if err != nil {
		_ = owner.Close()
		return err
	}
	defer ready.Close()
	cmd := exec.Command(binary, "--data-dir", l.dir, "--no-pause", "--managed")
	cmd.Stdin, cmd.Stdout = reader, writer
	// Keep crash diagnostics out of the readiness pipe and the interactive screen.
	logDir := filepath.Join(l.dir, "logs")
	if os.MkdirAll(logDir, 0o700) == nil {
		if stderr, err := os.OpenFile(filepath.Join(logDir, "core.stderr.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600); err == nil {
			defer stderr.Close()
			cmd.Stderr = stderr
		}
	}
	prepareCoreProcess(cmd)
	err = cmd.Start()
	_ = writer.Close()
	if err != nil {
		_ = owner.Close()
		return err
	}
	_ = reader.Close()
	child := &childCore{cmd: cmd, done: make(chan struct{}), owner: owner}
	l.child.Store(child)
	go func() {
		child.err = cmd.Wait()
		_ = owner.Close()
		close(child.done)
	}()

	startupWait := 12 * time.Second
	if runtime.GOARCH == "arm" {
		// ARMv7 boards can take longer to generate ephemeral TLS certificates.
		startupWait = 45 * time.Second
	}
	deadline, cancel := context.WithTimeout(ctx, startupWait)
	defer cancel()
	reported := make(chan string, 1)
	go func() {
		line, _ := bufio.NewReader(ready).ReadString('\n')
		reported <- strings.TrimSpace(line)
	}()
	select {
	case <-child.done:
		return tr("核心在接受控制连接前退出 (%v)，请查看 logs/core.log", "The core exited before accepting control connections (%v). See logs/core.log", child.err)
	case <-deadline.Done():
		_ = owner.Close()
		return tr("核心启动超时，请查看 logs/core.log", "Core startup timed out. See logs/core.log")
	case line := <-reported:
		if line != "GULLIX_CORE_READY" {
			_ = owner.Close()
			return tr("核心启动失败，请查看 logs/core.log 或使用配套版本", "Core startup failed. See logs/core.log or use the bundled core")
		}
	}
	client, _, err := openControl(deadline, l.dir)
	if err != nil {
		_ = owner.Close()
		return err
	}
	return client.conn.Close()
}

func (l *localCore) stop(ctx context.Context) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	child := l.child.Load()
	if !child.running() {
		return nil
	}
	_ = child.owner.Close()
	select {
	case <-child.done:
		return child.err
	case <-ctx.Done():
		_ = child.cmd.Process.Kill()
	}
	select {
	case <-child.done:
		return tr("核心未能正常退出，已终止进程", "The core did not exit cleanly. The process was terminated")
	case <-time.After(2 * time.Second):
		return tr("等待终端启动的核心退出超时", "Timed out waiting for the managed core to exit")
	}
}

func (l *localCore) owned() bool {
	return l.child.Load().running()
}
