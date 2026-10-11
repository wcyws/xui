package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// SSH and isolated service-manager helpers reuse the accepted production chain
// in internal/controller/app/center_push_integration_test.go at 4c30039b.
// Only command stdout capture/logging is added; all Node commands remain real.
func pushWait(t *proofT, ready func() bool) {
	t.Helper()
	deadline := time.Now().Add(12 * time.Second)
	for time.Now().Before(deadline) {
		if ready() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("expected actual execution fact did not arrive")
}
func pushPort(t *proofT) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port
}
func pushWriteDir(t *proofT, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o700); err != nil {
		t.Fatal(err)
	}
}
func pushWriteFile(t *proofT, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

const pushSSHPassword = "private-test-ssh-input"

type pushSSHServer struct {
	listener                    net.Listener
	config                      *ssh.ServerConfig
	hostKey                     ssh.PublicKey
	root                        string
	mu                          sync.Mutex
	conns                       []net.Conn
	applies, snapshots, uploads int
	dropNext                    bool
	afterApply                  chan struct{}
	releaseApply                chan struct{}
	wg                          sync.WaitGroup
}

func pushStartSSH(t *proofT, root string) *pushSSHServer {
	t.Helper()
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(key)
	if err != nil {
		t.Fatal(err)
	}
	config := &ssh.ServerConfig{PasswordCallback: func(meta ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
		if meta.User() != "root" || !bytes.Equal(password, []byte(pushSSHPassword)) {
			return nil, errors.New("authentication rejected")
		}
		return nil, nil
	}}
	config.AddHostKey(signer)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := &pushSSHServer{listener: listener, config: config, hostKey: signer.PublicKey(), root: root}
	server.wg.Add(1)
	go func() {
		defer server.wg.Done()
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			server.mu.Lock()
			server.conns = append(server.conns, conn)
			server.mu.Unlock()
			server.wg.Add(1)
			go func() { defer server.wg.Done(); server.serve(conn) }()
		}
	}()
	return server
}
func (s *pushSSHServer) serve(conn net.Conn) {
	defer conn.Close()
	_, channels, requests, err := ssh.NewServerConn(conn, s.config)
	if err != nil {
		return
	}
	go ssh.DiscardRequests(requests)
	for next := range channels {
		if next.ChannelType() != "session" {
			_ = next.Reject(ssh.UnknownChannelType, "session required")
			continue
		}
		channel, requests, err := next.Accept()
		if err != nil {
			continue
		}
		s.wg.Add(1)
		go func() { defer s.wg.Done(); s.session(channel, requests) }()
	}
}
func (s *pushSSHServer) session(channel ssh.Channel, requests <-chan *ssh.Request) {
	defer channel.Close()
	for request := range requests {
		if request.Type == "subsystem" {
			var payload struct{ Name string }
			if ssh.Unmarshal(request.Payload, &payload) != nil || payload.Name != "sftp" {
				_ = request.Reply(false, nil)
				return
			}
			_ = request.Reply(true, nil)
			server := sftp.NewRequestServer(channel, sftp.Handlers{FilePut: pushDisk{s}})
			_ = server.Serve()
			_ = server.Close()
			return
		}
		if request.Type != "exec" {
			_ = request.Reply(false, nil)
			continue
		}
		var payload struct{ Command string }
		if ssh.Unmarshal(request.Payload, &payload) != nil {
			return
		}
		_ = request.Reply(true, nil)
		var process *exec.Cmd
		drop := false
		var afterApply, releaseApply chan struct{}
		switch {
		case payload.Command == "mkdir -p -- /var/lib/xui/inbox":
			process = exec.Command("mkdir", "-p", "--", filepath.Join(s.root, "var/lib/xui/inbox"))
		case payload.Command == "xnode snapshot --json":
			s.mu.Lock()
			s.snapshots++
			s.mu.Unlock()
			process = exec.Command("chroot", s.root, "/usr/local/bin/xnode", "snapshot", "--json")
		case payload.Command == "xnode traffic eligibility apply --json":
			process = exec.Command("chroot", s.root, "/usr/local/bin/xnode", "traffic", "eligibility", "apply", "--json")
			process.Stdin = channel
		case payload.Command == "xnode traffic policy apply --json":
			process = exec.Command("chroot", s.root, "/usr/local/bin/xnode", "traffic", "policy", "apply", "--json")
			process.Stdin = channel
		case strings.HasPrefix(payload.Command, "xnode deploy apply --json --bundle '"):
			s.mu.Lock()
			s.applies++
			drop = s.dropNext
			s.dropNext = false
			afterApply, releaseApply = s.afterApply, s.releaseApply
			s.afterApply, s.releaseApply = nil, nil
			s.mu.Unlock()
			path := strings.TrimSuffix(strings.TrimPrefix(payload.Command, "xnode deploy apply --json --bundle '"), "'")
			// SFTP and the SSH command use the canonical Node path. RunAgent
			// runs outside the private CLI chroot, so forward that uploaded
			// file's physical fixture path to the actual Agent handler.
			path = filepath.Join(s.root, strings.TrimPrefix(path, "/"))
			process = exec.Command("chroot", s.root, "/usr/local/bin/xnode", "deploy", "apply", "--json", "--bundle", path)
		default:
			return
		}
		var stdout, stderr bytes.Buffer
		process.Stdout, process.Stderr = &stdout, &stderr
		err := process.Run()
		if payload.Command == "xnode snapshot --json" {
			sum := fmt.Sprintf("%06d", s.snapshots)
			_ = os.WriteFile(filepath.Join(filepath.Dir(s.root), "raw-"+sum+".json"), stdout.Bytes(), 0600)
		}
		log, logErr := os.OpenFile(filepath.Join(filepath.Dir(s.root), "ssh-commands.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		if logErr == nil {
			fmt.Fprintln(log, time.Now().UTC().Format(time.RFC3339Nano), payload.Command, err)
			log.Close()
		}
		if drop {
			if afterApply != nil {
				close(afterApply)
				<-releaseApply
			}
			return
		} // completed actual execution; no response or exit-status
		_, _ = channel.Write(stdout.Bytes())
		_, _ = channel.Stderr().Write(stderr.Bytes())
		status := uint32(0)
		if err != nil {
			var exit *exec.ExitError
			if errors.As(err, &exit) {
				status = uint32(exit.ExitCode())
			} else {
				status = 127
			}
		}
		var raw [4]byte
		binary.BigEndian.PutUint32(raw[:], status)
		_, _ = channel.SendRequest("exit-status", false, raw[:])
		return
	}
}

type pushDisk struct{ server *pushSSHServer }

func (d pushDisk) Filewrite(request *sftp.Request) (io.WriterAt, error) {
	path := filepath.Join(d.server.root, strings.TrimPrefix(request.Filepath, "/"))
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err == nil {
		d.server.mu.Lock()
		d.server.uploads++
		d.server.mu.Unlock()
	}
	return file, err
}
func (s *pushSSHServer) close() {
	_ = s.listener.Close()
	s.mu.Lock()
	for _, conn := range s.conns {
		_ = conn.Close()
	}
	s.mu.Unlock()
	s.wg.Wait()
}

func pushServiceTools(t *proofT, root, binaryPath, configPath, apiAddress string) {
	t.Helper()
	argv := []string{"/usr/bin/env", "-u", "xray.location.confdir", "-u", "XRAY_LOCATION_CONFDIR", "--", binaryPath, "run", "-config", configPath}
	loaded, err := json.Marshal(argv)
	if err != nil {
		t.Fatal(err)
	}
	pushWriteFile(t, filepath.Join(root, "loaded.json"), loaded)
	const script = `#!/usr/bin/python3
import json,os,shlex,signal,socket,subprocess,sys,time
from pathlib import Path
r=Path(os.environ['XUI_PUSH_SERVICE_ROOT']);a=sys.argv[1:]
def pid(): return int((r/'pid').read_text()) if (r/'pid').exists() else 0
if Path(sys.argv[0]).name=='busctl':
 if 'call' in a: print(json.dumps({'type':'o','data':['/org/freedesktop/systemd1/unit/xray_2eservice']}))
 elif 'get-property' in a and a[-1]=='ExecStart':
  argv=json.loads((r/'loaded.json').read_text());print(json.dumps({'type':'a(sasbttttuii)','data':[[argv[0],argv,False,0,0,0,0,pid(),0,0]]}))
 else: sys.exit(11)
 sys.exit(0)
cmd=a[0]
if cmd=='restart':
 subprocess.run([sys.argv[0],'stop'],check=True)
 sys.exit(subprocess.call([sys.argv[0],'start']))
if cmd=='daemon-reload':
 unit=Path('/etc/systemd/system/xray.service').read_text()
 argv=shlex.split(next(line.removeprefix('ExecStart=') for line in unit.splitlines() if line.startswith('ExecStart=')))
 (r/'loaded.json').write_text(json.dumps(argv))
elif cmd=='show':
 if '--property=FragmentPath' in a: print('FragmentPath=/etc/systemd/system/xray.service\nDropInPaths=')
 else: print('MainPID=%d\nExecMainStartTimestamp=n/a\nExecMainStatus=0'%pid())
elif cmd=='is-active':
 print('active' if pid() else 'inactive');sys.exit(0 if pid() else 3)
elif cmd=='stop':
 with (r/'service.log').open('a') as f: f.write('stop\n')
 if (r/'hold-stop').exists():
  (r/'stop-entered').touch()
  while (r/'hold-stop').exists(): time.sleep(.01)
 old=pid()
 if old:
  os.kill(old,signal.SIGTERM)
  for n in range(200):
   p=Path('/proc/%d/stat'%old)
   if not p.exists() or p.read_text().split(') ')[1].startswith('Z'): break
   time.sleep(.01)
 (r/'pid').write_text('0')
elif cmd=='start':
 with (r/'service.log').open('a') as f: f.write('start\n')
 argv=json.loads((r/'loaded.json').read_text());log=(r/'core.log').open('ab')
 process=subprocess.Popen(argv,stdout=log,stderr=log,start_new_session=True)
 host,port=os.environ['XUI_PUSH_API'].rsplit(':',1)
 for n in range(300):
  if process.poll() is not None: sys.exit(9)
  try:
   s=socket.create_connection((host,int(port)),.05);s.close();(r/'pid').write_text(str(process.pid));sys.exit(0)
  except OSError: time.sleep(.01)
 process.kill();sys.exit(9)
else: sys.exit(11)
`
	for _, tool := range []string{"systemctl", "busctl"} {
		if err := os.WriteFile(filepath.Join(root, tool), []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", root+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("XUI_PUSH_SERVICE_ROOT", root)
	t.Setenv("XUI_PUSH_API", apiAddress)
	t.Cleanup(func() {
		raw, _ := os.ReadFile(filepath.Join(root, "pid"))
		pid, _ := strconv.Atoi(string(raw))
		if pid > 0 {
			_ = syscall.Kill(pid, syscall.SIGKILL)
		}
	})
}

type proofT struct{ cleanups []func() }

func (t *proofT) Helper()                      {}
func (t *proofT) Fatal(args ...any)            { panic(fmt.Sprint(args...)) }
func (t *proofT) Fatalf(s string, args ...any) { panic(fmt.Sprintf(s, args...)) }
func (t *proofT) Error(args ...any)            { panic(fmt.Sprint(args...)) }
func (t *proofT) Cleanup(f func())             { t.cleanups = append(t.cleanups, f) }
func (t *proofT) Setenv(k, v string) {
	old, ok := os.LookupEnv(k)
	os.Setenv(k, v)
	t.Cleanup(func() {
		if ok {
			os.Setenv(k, old)
		} else {
			os.Unsetenv(k)
		}
	})
}
func (t *proofT) close() {
	for i := len(t.cleanups) - 1; i >= 0; i-- {
		t.cleanups[i]()
	}
}
