package common

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/node/install"
)

func TestListenUnixSocketRejectsEmptyPath(t *testing.T) {
	_, err := ListenUnixSocket("")
	if err == nil {
		t.Fatal("ListenUnixSocket(\"\") error = nil, want validation error")
	}

	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error type = %T, want *errors.DomainError: %v", err, err)
	}
	if domainErr.Code != CodeUnixSocketListenFailed {
		t.Fatalf("error code = %q, want %q", domainErr.Code, CodeUnixSocketListenFailed)
	}
	if domainErr.Op != listenUnixSocketOp {
		t.Fatalf("error op = %q, want %q", domainErr.Op, listenUnixSocketOp)
	}
	if got := contextValue(domainErr, "event"); got != EventUnixSocketListen {
		t.Fatalf("error event = %q, want %q", got, EventUnixSocketListen)
	}
	if got := contextValue(domainErr, "phase"); got != phaseValidate {
		t.Fatalf("error phase = %q, want %q", got, phaseValidate)
	}
	if got := contextValue(domainErr, "path"); got != "" {
		t.Fatalf("error path = %q, want empty path", got)
	}
	if got := contextValue(domainErr, "lock_path"); got != ".lock" {
		t.Fatalf("error lock_path = %q, want .lock", got)
	}
	if domainErr.Err == nil {
		t.Fatal("error cause = nil, want validation cause")
	}
}

func TestListenUnixSocketDoesNotCreateMissingParent(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "missing", "agent.sock")

	_, err := ListenUnixSocket(path)
	if err == nil {
		t.Fatal("ListenUnixSocket(missing parent) error = nil, want parent validation error")
	}
	assertListenFailure(t, err, phaseParent, path)

	if _, statErr := os.Lstat(filepath.Dir(path)); !os.IsNotExist(statErr) {
		t.Fatalf("parent stat error = %v, want os.ErrNotExist", statErr)
	}
	if _, statErr := os.Lstat(path + ".lock"); !os.IsNotExist(statErr) {
		t.Fatalf("lock stat error = %v, want os.ErrNotExist", statErr)
	}
}

func TestListenUnixSocketBindsExactOverrideAndCloseRetainsLock(t *testing.T) {
	root := t.TempDir()
	if err := os.Chmod(root, 0700); err != nil {
		t.Fatalf("Chmod(test parent) error = %v", err)
	}
	path := filepath.Join(root, " exact override.sock ")

	listener, err := ListenUnixSocket(path)
	if err != nil {
		t.Fatalf("ListenUnixSocket(%q) error = %v", path, err)
	}
	if listener == nil {
		t.Fatal("ListenUnixSocket returned nil listener")
	}
	if got := listener.Addr().String(); got != path {
		t.Fatalf("listener address = %q, want exact path %q", got, path)
	}
	if addr, ok := listener.Addr().(*net.UnixAddr); !ok || addr.Name != path || addr.Net != "unix" {
		t.Fatalf("listener LocalAddr = %#v, want UnixAddr exact path %q", listener.Addr(), path)
	}
	client, err := net.DialUnix("unix", nil, &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		t.Fatalf("DialUnix(exact listener path) error = %v", err)
	}
	accepted, err := listener.Accept()
	if err != nil {
		_ = client.Close()
		t.Fatalf("listener.Accept() after exact-path dial error = %v", err)
	}
	if err := client.Close(); err != nil {
		t.Fatalf("client.Close() error = %v", err)
	}
	if err := accepted.Close(); err != nil {
		t.Fatalf("accepted.Close() error = %v", err)
	}

	socketInfo, err := os.Lstat(path)
	if err != nil {
		t.Fatalf("Lstat(socket) error = %v", err)
	}
	if socketInfo.Mode()&os.ModeSocket == 0 {
		t.Fatalf("socket mode = %s, want socket", socketInfo.Mode())
	}
	lockPath := path + ".lock"
	lockInfo, err := os.Lstat(lockPath)
	if err != nil {
		t.Fatalf("Lstat(lock) error = %v", err)
	}
	if !lockInfo.Mode().IsRegular() {
		t.Fatalf("lock mode = %s, want regular file", lockInfo.Mode())
	}
	if got := lockInfo.Mode().Perm(); got != 0600 {
		t.Fatalf("lock mode = %#o, want 0600", got)
	}

	if err := listener.Close(); err != nil {
		t.Fatalf("listener.Close() error = %v", err)
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("socket after Close error = %v, want os.ErrNotExist", err)
	}
	retainedLock, err := os.Lstat(lockPath)
	if err != nil {
		t.Fatalf("Lstat(retained lock) error = %v", err)
	}
	if !os.SameFile(lockInfo, retainedLock) {
		t.Fatal("Close replaced lifecycle lock inode")
	}
	if err := listener.Close(); err != nil {
		t.Fatalf("repeated listener.Close() error = %v, want nil", err)
	}
}

func TestDeriveLifecycleLockPathUsesCanonicalAndExactOverride(t *testing.T) {
	cases := []struct {
		name string
		path string
		want string
	}{
		{name: "canonical default", path: install.DefaultAgentUDSSocket, want: "/run/xui/agent.sock.lock"},
		{name: "explicit override", path: "/tmp/ exact agent.sock ", want: "/tmp/ exact agent.sock .lock"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := deriveLifecycleLockPath(testCase.path); got != testCase.want {
				t.Fatalf("deriveLifecycleLockPath(%q) = %q, want %q", testCase.path, got, testCase.want)
			}
		})
	}
}

func TestLexicalParentPreservesDotComponents(t *testing.T) {
	cases := []struct {
		path string
		want string
	}{
		{path: "agent.sock", want: "."},
		{path: "safe/./agent.sock", want: "safe/."},
		{path: "safe/link/../agent.sock", want: "safe/link/.."},
		{path: "/agent.sock", want: "/"},
	}
	for _, testCase := range cases {
		if got := lexicalParent(testCase.path); got != testCase.want {
			t.Fatalf("lexicalParent(%q) = %q, want %q", testCase.path, got, testCase.want)
		}
	}
}

func TestListenUnixSocketRejectsSymlinkDotDotUnsafeParent(t *testing.T) {
	root := t.TempDir()
	safe := filepath.Join(root, "safe")
	unsafe := filepath.Join(root, "unsafe")
	unsafeSubdir := filepath.Join(unsafe, "sub")
	if err := os.Mkdir(safe, 0700); err != nil {
		t.Fatalf("Mkdir(safe) error = %v", err)
	}
	if err := os.MkdirAll(unsafeSubdir, 0700); err != nil {
		t.Fatalf("MkdirAll(unsafe subdir) error = %v", err)
	}
	if err := os.Chmod(unsafe, 0770); err != nil {
		t.Fatalf("Chmod(unsafe parent) error = %v", err)
	}
	if err := os.Symlink("../unsafe/sub", filepath.Join(safe, "link")); err != nil {
		t.Fatalf("Symlink(safe link) error = %v", err)
	}

	path := safe + "/link/../agent.sock"
	_, err := ListenUnixSocket(path)
	if err == nil {
		t.Fatal("ListenUnixSocket(symlink + dot-dot unsafe parent) error = nil")
	}
	assertListenFailure(t, err, phaseParent, path)
	if _, statErr := os.Lstat(filepath.Join(unsafe, "agent.sock.lock")); !os.IsNotExist(statErr) {
		t.Fatalf("effective parent lock after rejected path error = %v, want os.ErrNotExist", statErr)
	}
}

func TestListenUnixSocketRejectsParentReplacementAfterBind(t *testing.T) {
	root := t.TempDir()
	originalParent := filepath.Join(root, "original")
	replacementParent := filepath.Join(root, "replacement")
	oldParent := filepath.Join(root, "old")
	for _, parent := range []string{originalParent, replacementParent} {
		if err := os.Mkdir(parent, 0700); err != nil {
			t.Fatalf("Mkdir(%q) error = %v", parent, err)
		}
	}
	path := filepath.Join(originalParent, "agent.sock")
	replacementSocket := filepath.Join(replacementParent, "agent.sock")
	replacementLock := replacementSocket + ".lock"
	if err := os.WriteFile(replacementSocket, []byte("replacement"), 0600); err != nil {
		t.Fatalf("WriteFile(replacement socket) error = %v", err)
	}

	previousHook := postBindGateHook
	var hookErr error
	postBindGateHook = func() {
		if err := os.Link(path+".lock", replacementLock); err != nil {
			hookErr = fmt.Errorf("link lifecycle lock replacement: %w", err)
			return
		}
		if err := os.Rename(originalParent, oldParent); err != nil {
			hookErr = fmt.Errorf("rename original parent: %w", err)
			return
		}
		if err := os.Rename(replacementParent, originalParent); err != nil {
			hookErr = fmt.Errorf("rename replacement parent: %w", err)
		}
	}
	defer func() { postBindGateHook = previousHook }()

	_, err := ListenUnixSocket(path)
	if hookErr != nil {
		t.Fatalf("post-bind replacement hook error = %v", hookErr)
	}
	if err == nil {
		t.Fatal("ListenUnixSocket(parent replacement after bind) error = nil")
	}
	assertListenFailure(t, err, phaseListen, path)

	contents, readErr := os.ReadFile(path)
	if readErr != nil {
		t.Fatalf("ReadFile(retained replacement socket) error = %v", readErr)
	}
	if string(contents) != "replacement" {
		t.Fatalf("retained replacement socket contents = %q, want replacement", contents)
	}

	_, nextErr := ListenUnixSocket(path)
	if nextErr == nil {
		t.Fatal("ListenUnixSocket(after parent replacement) error = nil")
	}
	assertListenFailure(t, nextErr, phaseInspect, path)
}

func TestListenUnixSocketRejectsLockReplacementAfterBind(t *testing.T) {
	path := filepath.Join(safeSocketParent(t), "lock-replacement-after-bind.sock")
	lockPath := path + ".lock"
	replacementLock := lockPath + ".replacement"
	previousHook := postBindGateHook
	var hookErr error
	postBindGateHook = func() {
		if err := os.Rename(lockPath, replacementLock); err != nil {
			hookErr = fmt.Errorf("rename original lifecycle lock: %w", err)
			return
		}
		if err := os.WriteFile(lockPath, []byte("replacement"), 0600); err != nil {
			hookErr = fmt.Errorf("write replacement lifecycle lock: %w", err)
		}
	}
	defer func() { postBindGateHook = previousHook }()

	_, err := ListenUnixSocket(path)
	if hookErr != nil {
		t.Fatalf("post-bind lock replacement hook error = %v", hookErr)
	}
	if err == nil {
		t.Fatal("ListenUnixSocket(lock replacement after bind) error = nil")
	}
	assertListenFailure(t, err, phaseLockValidate, path)
	socketInfo, socketErr := os.Lstat(path)
	if socketErr != nil {
		t.Fatalf("socket after post-bind lock replacement error = %v, want retained socket", socketErr)
	}
	if socketInfo.Mode()&os.ModeSocket == 0 {
		t.Fatalf("socket after post-bind lock replacement mode = %s, want socket", socketInfo.Mode())
	}
	contents, readErr := os.ReadFile(lockPath)
	if readErr != nil {
		t.Fatalf("ReadFile(retained replacement lock) error = %v", readErr)
	}
	if string(contents) != "replacement" {
		t.Fatalf("retained replacement lock contents = %q, want replacement", contents)
	}
	postBindGateHook = previousHook

	next, nextErr := ListenUnixSocket(path)
	if nextErr != nil {
		t.Fatalf("ListenUnixSocket(after post-bind lock replacement) error = %v", nextErr)
	}
	if err := next.Close(); err != nil {
		t.Fatalf("next.Close() error = %v", err)
	}
}

func TestListenUnixSocketRejectsSocketReplacementAfterBind(t *testing.T) {
	path := filepath.Join(safeSocketParent(t), "socket-replacement.sock")
	oldPath := path + ".old"
	previousHook := postBindGateHook
	var hookErr error
	var replacementInfo os.FileInfo
	postBindGateHook = func() {
		if err := os.Rename(path, oldPath); err != nil {
			hookErr = fmt.Errorf("rename original socket: %w", err)
			return
		}
		replacement, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
		if err != nil {
			hookErr = fmt.Errorf("listen replacement socket: %w", err)
			return
		}
		replacement.SetUnlinkOnClose(false)
		if err := replacement.Close(); err != nil {
			hookErr = fmt.Errorf("close replacement socket: %w", err)
			return
		}
		replacementInfo, err = os.Lstat(path)
		if err != nil {
			hookErr = fmt.Errorf("stat replacement socket: %w", err)
			return
		}
		if err := os.Remove(oldPath); err != nil {
			hookErr = fmt.Errorf("remove moved original socket: %w", err)
		}
	}
	defer func() { postBindGateHook = previousHook }()

	listener, err := ListenUnixSocket(path)
	if hookErr != nil {
		t.Fatalf("post-bind socket replacement hook error = %v", hookErr)
	}
	if err == nil {
		_ = listener.Close()
		t.Fatal("ListenUnixSocket(socket replacement after bind) error = nil")
	}
	assertListenFailure(t, err, phaseListen, path)
	postBindGateHook = previousHook

	current, statErr := os.Lstat(path)
	if statErr != nil {
		t.Fatalf("Lstat(retained replacement socket) error = %v", statErr)
	}
	if current.Mode()&os.ModeSocket == 0 {
		t.Fatalf("retained replacement socket mode = %s, want socket", current.Mode())
	}
	if !os.SameFile(replacementInfo, current) {
		t.Fatal("retained replacement socket inode changed")
	}

	next, nextErr := ListenUnixSocket(path)
	if nextErr != nil {
		t.Fatalf("ListenUnixSocket(after socket replacement) error = %v", nextErr)
	}
	if err := next.Close(); err != nil {
		t.Fatalf("next.Close() error = %v", err)
	}
	if _, statErr := os.Lstat(path); !os.IsNotExist(statErr) {
		t.Fatalf("socket after stale replacement recovery error = %v, want os.ErrNotExist", statErr)
	}
}

func TestListenUnixSocketRejectsSocketReplacementBeforeBoundIdentityCapture(t *testing.T) {
	path := filepath.Join(safeSocketParent(t), "pre.sock")
	previousHook := beforeBoundIdentityCaptureHook
	var hookErr error
	var replacementInfo os.FileInfo
	beforeBoundIdentityCaptureHook = func() {
		replacement, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
		if err != nil {
			hookErr = fmt.Errorf("listen replacement socket: %w", err)
			return
		}
		replacement.SetUnlinkOnClose(false)
		if err := replacement.Close(); err != nil {
			hookErr = fmt.Errorf("close replacement socket: %w", err)
			return
		}
		replacementInfo, err = os.Lstat(path)
		if err != nil {
			hookErr = fmt.Errorf("stat replacement socket: %w", err)
		}
	}
	t.Cleanup(func() {
		beforeBoundIdentityCaptureHook = previousHook
		_ = os.Remove(path)
	})

	_, err := ListenUnixSocket(path)
	if hookErr != nil {
		t.Fatalf("before-bound-identity replacement hook error = %v", hookErr)
	}
	if err == nil {
		t.Fatal("ListenUnixSocket(socket replacement before bound identity capture) error = nil")
	}
	assertListenFailure(t, err, phaseListen, path)
	if !errors.Is(err, syscall.EEXIST) {
		t.Fatalf("errors.Is(err, EEXIST) = false: %v", err)
	}

	current, statErr := os.Lstat(path)
	if statErr != nil {
		t.Fatalf("Lstat(retained replacement socket) error = %v", statErr)
	}
	if current.Mode()&os.ModeSocket == 0 {
		t.Fatalf("retained replacement socket mode = %s, want socket", current.Mode())
	}
	if !os.SameFile(replacementInfo, current) {
		t.Fatal("retained replacement socket inode changed")
	}
	if _, lockErr := os.Lstat(path + ".lock"); lockErr != nil {
		t.Fatalf("Lstat(retained lifecycle lock) error = %v", lockErr)
	}

	beforeBoundIdentityCaptureHook = previousHook
	next, nextErr := ListenUnixSocket(path)
	if nextErr != nil {
		t.Fatalf("ListenUnixSocket(after pre-capture replacement) error = %v", nextErr)
	}
	if err := next.Close(); err != nil {
		t.Fatalf("next.Close() error = %v", err)
	}
	if _, statErr := os.Lstat(path); !os.IsNotExist(statErr) {
		t.Fatalf("socket after stale replacement recovery error = %v, want os.ErrNotExist", statErr)
	}
}

func TestListenUnixSocketRejectsUnsafeParentAndLockEntries(t *testing.T) {
	t.Run("group writable parent", func(t *testing.T) {
		root := t.TempDir()
		if err := os.Chmod(root, 0770); err != nil {
			t.Fatalf("Chmod(parent) error = %v", err)
		}
		path := filepath.Join(root, "agent.sock")

		_, err := ListenUnixSocket(path)
		if err == nil {
			t.Fatal("ListenUnixSocket(group writable parent) error = nil")
		}
		assertListenFailure(t, err, phaseParent, path)
		if _, statErr := os.Lstat(path + ".lock"); !os.IsNotExist(statErr) {
			t.Fatalf("lock stat error = %v, want os.ErrNotExist", statErr)
		}
	})

	t.Run("symlink lock", func(t *testing.T) {
		root := safeSocketParent(t)
		path := filepath.Join(root, "agent.sock")
		if err := os.Symlink("elsewhere", path+".lock"); err != nil {
			t.Fatalf("Symlink(lock) error = %v", err)
		}

		_, err := ListenUnixSocket(path)
		if err == nil {
			t.Fatal("ListenUnixSocket(symlink lock) error = nil")
		}
		assertListenFailure(t, err, phaseLockOpen, path)
		lockInfo, statErr := os.Lstat(path + ".lock")
		if statErr != nil {
			t.Fatalf("Lstat(symlink lock) error = %v", statErr)
		}
		if lockInfo.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("lock mode = %s, want symlink retained", lockInfo.Mode())
		}
	})

	t.Run("directory lock", func(t *testing.T) {
		root := safeSocketParent(t)
		path := filepath.Join(root, "agent.sock")
		if err := os.Mkdir(path+".lock", 0700); err != nil {
			t.Fatalf("Mkdir(lock) error = %v", err)
		}

		_, err := ListenUnixSocket(path)
		if err == nil {
			t.Fatal("ListenUnixSocket(directory lock) error = nil")
		}
		assertListenFailure(t, err, phaseLockOpen, path)
	})

	t.Run("wrong lock mode", func(t *testing.T) {
		root := safeSocketParent(t)
		path := filepath.Join(root, "agent.sock")
		lockPath := path + ".lock"
		file, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0644)
		if err != nil {
			t.Fatalf("OpenFile(lock) error = %v", err)
		}
		if err := file.Close(); err != nil {
			t.Fatalf("Close(lock) error = %v", err)
		}
		if err := os.Chmod(lockPath, 0644); err != nil {
			t.Fatalf("Chmod(lock) error = %v", err)
		}

		_, err = ListenUnixSocket(path)
		if err == nil {
			t.Fatal("ListenUnixSocket(wrong lock mode) error = nil")
		}
		assertListenFailure(t, err, phaseLockValidate, path)
		lockInfo, statErr := os.Lstat(lockPath)
		if statErr != nil {
			t.Fatalf("Lstat(lock) error = %v", statErr)
		}
		if got := lockInfo.Mode().Perm(); got != 0644 {
			t.Fatalf("lock mode after rejection = %#o, want 0644", got)
		}
	})
}

func TestValidationRejectsWrongOwnerParentAndLock(t *testing.T) {
	wrongOwner := uint32(os.Geteuid()) + 1
	if err := validateParentInfo(syntheticFileInfo{mode: os.ModeDir | 0700, uid: wrongOwner}); err == nil {
		t.Fatal("validateParentInfo(wrong owner) error = nil")
	}
	if err := validateLockInfo(syntheticFileInfo{mode: 0600, uid: wrongOwner}); err == nil {
		t.Fatal("validateLockInfo(wrong owner) error = nil")
	}
}

func TestListenUnixSocketActiveListenerFailsClosed(t *testing.T) {
	path := filepath.Join(safeSocketParent(t), "active.sock")
	rawListener, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		t.Fatalf("net.ListenUnix() error = %v", err)
	}
	rawListener.SetUnlinkOnClose(false)
	defer func() {
		_ = rawListener.Close()
		_ = os.Remove(path)
	}()

	_, err = ListenUnixSocket(path)
	if err == nil {
		t.Fatal("ListenUnixSocket(active listener) error = nil")
	}
	assertListenFailure(t, err, phaseProbe, path)
	if !errors.Is(err, syscall.EADDRINUSE) {
		t.Fatalf("errors.Is(err, EADDRINUSE) = false: %v", err)
	}
	if _, statErr := os.Lstat(path); statErr != nil {
		t.Fatalf("active socket after rejected listen error = %v", statErr)
	}
}

func TestListenUnixSocketActiveProbeCloseFailurePreservesCauses(t *testing.T) {
	path := filepath.Join(safeSocketParent(t), "active-close.sock")
	rawListener, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		t.Fatalf("net.ListenUnix() error = %v", err)
	}
	rawListener.SetUnlinkOnClose(false)
	defer func() {
		_ = rawListener.Close()
		_ = os.Remove(path)
	}()

	probeConn, probePeer := net.Pipe()
	defer probePeer.Close()
	closeErr := errors.New("probe connection close failed")
	previousDial := dialUnixSocketProbe
	dialUnixSocketProbe = func(string, time.Duration) (net.Conn, error) {
		return &closeFailConn{Conn: probeConn, err: closeErr}, nil
	}
	t.Cleanup(func() { dialUnixSocketProbe = previousDial })

	_, err = ListenUnixSocket(path)
	if err == nil {
		t.Fatal("ListenUnixSocket(active probe close failure) error = nil")
	}
	assertListenFailure(t, err, phaseProbe, path)
	if !errors.Is(err, syscall.EADDRINUSE) {
		t.Fatalf("errors.Is(err, EADDRINUSE) = false: %v", err)
	}
	if !errors.Is(err, closeErr) {
		t.Fatalf("errors.Is(err, probe close error) = false: %v", err)
	}
}

func TestListenUnixSocketCleansStaleSocketAndBinds(t *testing.T) {
	path := filepath.Join(safeSocketParent(t), "stale.sock")
	rawListener, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		t.Fatalf("net.ListenUnix() error = %v", err)
	}
	rawListener.SetUnlinkOnClose(false)
	if err := rawListener.Close(); err != nil {
		t.Fatalf("rawListener.Close() error = %v", err)
	}
	if _, err := os.Lstat(path); err != nil {
		t.Fatalf("stale socket Lstat error = %v", err)
	}

	listener, err := ListenUnixSocket(path)
	if err != nil {
		t.Fatalf("ListenUnixSocket(stale socket) error = %v", err)
	}
	if err := listener.Close(); err != nil {
		t.Fatalf("listener.Close() error = %v", err)
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("socket after stale replacement Close error = %v, want os.ErrNotExist", err)
	}
	if _, err := os.Lstat(path + ".lock"); err != nil {
		t.Fatalf("retained lock Lstat error = %v", err)
	}
}

func TestListenUnixSocketRejectsSymlinkAndAmbiguousProbe(t *testing.T) {
	t.Run("symlink path", func(t *testing.T) {
		root := safeSocketParent(t)
		path := filepath.Join(root, "agent.sock")
		target := filepath.Join(root, "target")
		if err := os.WriteFile(target, []byte("target"), 0600); err != nil {
			t.Fatalf("WriteFile(target) error = %v", err)
		}
		if err := os.Symlink(target, path); err != nil {
			t.Fatalf("Symlink(socket path) error = %v", err)
		}

		_, err := ListenUnixSocket(path)
		if err == nil {
			t.Fatal("ListenUnixSocket(symlink path) error = nil")
		}
		assertListenFailure(t, err, phaseInspect, path)
		info, statErr := os.Lstat(path)
		if statErr != nil {
			t.Fatalf("Lstat(retained symlink) error = %v", statErr)
		}
		if info.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("retained path mode = %s, want symlink", info.Mode())
		}
	})

	t.Run("permission probe", func(t *testing.T) {
		path := filepath.Join(safeSocketParent(t), "ambiguous.sock")
		rawListener, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
		if err != nil {
			t.Fatalf("net.ListenUnix() error = %v", err)
		}
		rawListener.SetUnlinkOnClose(false)
		if err := rawListener.Close(); err != nil {
			t.Fatalf("rawListener.Close() error = %v", err)
		}
		if err := os.Chmod(path, 0000); err != nil {
			t.Fatalf("Chmod(socket) error = %v", err)
		}

		_, err = ListenUnixSocket(path)
		if err == nil {
			t.Fatal("ListenUnixSocket(permission probe) error = nil")
		}
		assertListenFailure(t, err, phaseProbe, path)
		if _, statErr := os.Lstat(path); statErr != nil {
			t.Fatalf("ambiguous probe path after rejection error = %v", statErr)
		}
	})
}

func TestListenUnixSocketCrossProcessContentionIsImmediate(t *testing.T) {
	path := filepath.Join(safeSocketParent(t), "contended.sock")
	cmd, stdin := startListenHelper(t, path)
	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()

	started := time.Now()
	_, err := ListenUnixSocket(path)
	elapsed := time.Since(started)
	if err == nil {
		t.Fatal("ListenUnixSocket(contended) error = nil")
	}
	assertListenFailure(t, err, phaseLockAcquire, path)
	if !errors.Is(err, syscall.EWOULDBLOCK) && !errors.Is(err, syscall.EAGAIN) {
		t.Fatalf("errors.Is(err, EWOULDBLOCK/EAGAIN) = false: %v", err)
	}
	if elapsed > 500*time.Millisecond {
		t.Fatalf("contention took %s, want immediate non-blocking failure", elapsed)
	}
	if _, statErr := os.Lstat(path); statErr != nil {
		t.Fatalf("socket after contention error = %v", statErr)
	}

	if err := stdin.Close(); err != nil {
		t.Fatalf("close helper stdin error = %v", err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("helper process error = %v", err)
	}
}

func TestListenUnixSocketProcessDeathReleasesFlockAndRetainsLock(t *testing.T) {
	path := filepath.Join(safeSocketParent(t), "dead-process.sock")
	cmd, _ := startListenHelper(t, path)
	if err := cmd.Process.Kill(); err != nil {
		t.Fatalf("kill helper process error = %v", err)
	}
	if err := cmd.Wait(); err == nil {
		t.Fatal("killed helper process error = nil")
	}

	lockPath := path + ".lock"
	if _, err := os.Lstat(lockPath); err != nil {
		t.Fatalf("retained lock after process death error = %v", err)
	}
	if _, err := os.Lstat(path); err != nil {
		t.Fatalf("stale socket after process death error = %v", err)
	}

	listener, err := ListenUnixSocket(path)
	if err != nil {
		t.Fatalf("ListenUnixSocket(after process death) error = %v", err)
	}
	if err := listener.Close(); err != nil {
		t.Fatalf("listener.Close() error = %v", err)
	}
	if _, err := os.Lstat(lockPath); err != nil {
		t.Fatalf("lock after replacement Close error = %v", err)
	}
}

func TestUnixListenerCloseRetainsSocketReplacementAndReleasesLock(t *testing.T) {
	path := filepath.Join(safeSocketParent(t), "replacement.sock")
	listener, err := ListenUnixSocket(path)
	if err != nil {
		t.Fatalf("ListenUnixSocket() error = %v", err)
	}
	lockPath := path + ".lock"
	if err := os.Remove(path); err != nil {
		t.Fatalf("Remove(socket) error = %v", err)
	}
	if err := os.WriteFile(path, []byte("replacement"), 0600); err != nil {
		t.Fatalf("WriteFile(socket replacement) error = %v", err)
	}

	closeErr := listener.Close()
	if closeErr == nil {
		t.Fatal("listener.Close(replaced socket) error = nil")
	}
	assertListenFailure(t, closeErr, phaseCleanup, path)
	if _, acceptErr := listener.listener.Accept(); acceptErr == nil {
		t.Fatal("underlying listener accepted after Close cleanup failure")
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(retained socket replacement) error = %v", err)
	}
	if string(contents) != "replacement" {
		t.Fatalf("retained replacement contents = %q, want replacement", contents)
	}
	if _, err := os.Lstat(lockPath); err != nil {
		t.Fatalf("retained lock after cleanup failure error = %v", err)
	}

	_, nextErr := ListenUnixSocket(path)
	if nextErr == nil {
		t.Fatal("ListenUnixSocket(non-socket replacement) error = nil")
	}
	assertListenFailure(t, nextErr, phaseInspect, path)
}

func TestUnixListenerCloseRetainsLockReplacement(t *testing.T) {
	path := filepath.Join(safeSocketParent(t), "lock-replacement.sock")
	listener, err := ListenUnixSocket(path)
	if err != nil {
		t.Fatalf("ListenUnixSocket() error = %v", err)
	}
	lockPath := path + ".lock"
	if err := os.Remove(lockPath); err != nil {
		t.Fatalf("Remove(lock) error = %v", err)
	}
	if err := os.WriteFile(lockPath, []byte("replacement"), 0600); err != nil {
		t.Fatalf("WriteFile(lock replacement) error = %v", err)
	}

	closeErr := listener.Close()
	if closeErr == nil {
		t.Fatal("listener.Close(replaced lock) error = nil")
	}
	assertListenFailure(t, closeErr, phaseCleanup, path)
	if _, err := os.Lstat(path); err != nil {
		t.Fatalf("socket after lock replacement cleanup refusal error = %v", err)
	}
	contents, err := os.ReadFile(lockPath)
	if err != nil {
		t.Fatalf("ReadFile(retained lock replacement) error = %v", err)
	}
	if string(contents) != "replacement" {
		t.Fatalf("retained lock replacement contents = %q, want replacement", contents)
	}

	next, nextErr := ListenUnixSocket(path)
	if nextErr != nil {
		t.Fatalf("ListenUnixSocket(after lock replacement) error = %v", nextErr)
	}
	if err := next.Close(); err != nil {
		t.Fatalf("next.Close() error = %v", err)
	}
}

func TestUnixListenerCloseFailureRetainsSocketAndReleasesLock(t *testing.T) {
	path := filepath.Join(safeSocketParent(t), "close-failure.sock")
	listener, err := ListenUnixSocket(path)
	if err != nil {
		t.Fatalf("ListenUnixSocket() error = %v", err)
	}

	rawConn, err := listener.listener.SyscallConn()
	if err != nil {
		t.Fatalf("SyscallConn() error = %v", err)
	}
	var fdCloseErr error
	if err := rawConn.Control(func(fd uintptr) { fdCloseErr = syscall.Close(int(fd)) }); err != nil {
		t.Fatalf("SyscallConn().Control() error = %v", err)
	}
	if fdCloseErr != nil {
		t.Fatalf("close listening fd for failure injection error = %v", fdCloseErr)
	}

	closeErr := listener.Close()
	if closeErr == nil {
		t.Fatal("listener.Close(closed listening fd) error = nil")
	}
	assertListenFailure(t, closeErr, phaseClose, path)
	if _, err := os.Lstat(path); err != nil {
		t.Fatalf("socket after listening-fd close failure error = %v", err)
	}
	if _, err := os.Lstat(path + ".lock"); err != nil {
		t.Fatalf("lock after listening-fd close failure error = %v", err)
	}

	next, nextErr := ListenUnixSocket(path)
	if nextErr != nil {
		t.Fatalf("ListenUnixSocket(after listening-fd close failure) error = %v", nextErr)
	}
	if err := next.Close(); err != nil {
		t.Fatalf("next.Close() error = %v", err)
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("socket after stale cleanup error = %v, want os.ErrNotExist", err)
	}
}

func TestFailAfterBindPreservesBoundVerificationAndCloseCauses(t *testing.T) {
	path := filepath.Join(safeSocketParent(t), "bound.sock")
	listener, err := ListenUnixSocket(path)
	if err != nil {
		t.Fatalf("ListenUnixSocket() error = %v", err)
	}

	rawConn, err := listener.listener.SyscallConn()
	if err != nil {
		t.Fatalf("SyscallConn() error = %v", err)
	}
	var fdCloseErr error
	if err := rawConn.Control(func(fd uintptr) { fdCloseErr = syscall.Close(int(fd)) }); err != nil {
		t.Fatalf("SyscallConn().Control() error = %v", err)
	}
	if fdCloseErr != nil {
		t.Fatalf("close listening fd for failure injection error = %v", fdCloseErr)
	}

	primaryCause := errors.New("initial bound verification failure")
	closeErr := failAfterBind(
		listener.listener,
		listener.lockFile,
		path,
		path+".lock",
		listenFailure(phaseListen, path, path+".lock", primaryCause),
	)
	if closeErr == nil {
		t.Fatal("failAfterBind() error = nil")
	}
	assertListenFailure(t, closeErr, phaseListen, path)
	if !errors.Is(closeErr, primaryCause) {
		t.Fatalf("errors.Is(bound verification cause) = false: %v", closeErr)
	}
	if !errors.Is(closeErr, syscall.EBADF) {
		t.Fatalf("errors.Is(listening close cause, EBADF) = false: %v", closeErr)
	}
	if !strings.Contains(closeErr.Error(), "phase=close") {
		t.Fatalf("bound verification failure missing phase=close cause: %v", closeErr)
	}
	if _, statErr := os.Lstat(path); statErr != nil {
		t.Fatalf("socket after failAfterBind error = %v", statErr)
	}

	next, nextErr := ListenUnixSocket(path)
	if nextErr != nil {
		t.Fatalf("ListenUnixSocket(after failAfterBind) error = %v", nextErr)
	}
	if err := next.Close(); err != nil {
		t.Fatalf("next.Close() error = %v", err)
	}
}

func TestUnixListenerConcurrentCloseIsIdempotent(t *testing.T) {
	path := filepath.Join(safeSocketParent(t), "concurrent-close.sock")
	listener, err := ListenUnixSocket(path)
	if err != nil {
		t.Fatalf("ListenUnixSocket() error = %v", err)
	}

	const callers = 32
	results := make(chan error, callers)
	var group sync.WaitGroup
	group.Add(callers)
	for i := 0; i < callers; i++ {
		go func() {
			defer group.Done()
			results <- listener.Close()
		}()
	}
	group.Wait()
	close(results)
	for closeErr := range results {
		if closeErr != nil {
			t.Fatalf("concurrent Close() error = %v, want nil", closeErr)
		}
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("socket after concurrent Close error = %v, want os.ErrNotExist", err)
	}
}

func TestUnixListenerCloseJoinsReleaseCausesAndReturnsTerminalResult(t *testing.T) {
	path := filepath.Join(safeSocketParent(t), "joined-causes.sock")
	listener, err := ListenUnixSocket(path)
	if err != nil {
		t.Fatalf("ListenUnixSocket() error = %v", err)
	}
	if err := syscall.Close(int(listener.lockFile.Fd())); err != nil {
		t.Fatalf("close lock descriptor for failure injection error = %v", err)
	}

	first := listener.Close()
	if first == nil {
		t.Fatal("listener.Close(invalid lock fd) error = nil")
	}
	assertListenFailure(t, first, phaseCleanup, path)
	if !errors.Is(first, syscall.EBADF) {
		t.Fatalf("errors.Is(close error, EBADF) = false: %v", first)
	}
	for _, phase := range []string{"phase=cleanup", "phase=unlock", "phase=lock_close"} {
		if !strings.Contains(first.Error(), phase) {
			t.Fatalf("joined close error missing %q: %v", phase, first)
		}
	}
	second := listener.Close()
	if first != second {
		t.Fatalf("repeated Close() returned a different terminal error: first=%v second=%v", first, second)
	}
}

func TestListenUnixSocketProcessHelper(t *testing.T) {
	if os.Getenv("XUI_LISTEN_UNIX_HELPER") != "1" {
		return
	}
	path := os.Getenv("XUI_LISTEN_UNIX_PATH")
	listener, err := ListenUnixSocket(path)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stdout, "error: %v\n", err)
		os.Exit(2)
	}
	_, _ = fmt.Fprintln(os.Stdout, "ready")
	if _, err := io.ReadAll(os.Stdin); err != nil {
		os.Exit(3)
	}
	if err := listener.Close(); err != nil {
		_, _ = fmt.Fprintf(os.Stdout, "close error: %v\n", err)
		os.Exit(4)
	}
}

func contextValue(err *derrors.DomainError, key string) string {
	for _, pair := range err.Context {
		if pair.Key == key {
			return pair.Value
		}
	}
	return ""
}

type syntheticFileInfo struct {
	mode os.FileMode
	uid  uint32
}

type closeFailConn struct {
	net.Conn
	err error
}

func (c *closeFailConn) Close() error {
	_ = c.Conn.Close()
	return c.err
}

func (i syntheticFileInfo) Name() string       { return "synthetic" }
func (i syntheticFileInfo) Size() int64        { return 0 }
func (i syntheticFileInfo) Mode() os.FileMode  { return i.mode }
func (i syntheticFileInfo) ModTime() time.Time { return time.Time{} }
func (i syntheticFileInfo) IsDir() bool        { return i.mode.IsDir() }
func (i syntheticFileInfo) Sys() any           { return &syscall.Stat_t{Uid: i.uid} }

func assertListenFailure(t *testing.T, err error, phase, path string) *derrors.DomainError {
	t.Helper()
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error type = %T, want *errors.DomainError: %v", err, err)
	}
	if domainErr.Code != CodeUnixSocketListenFailed {
		t.Fatalf("error code = %q, want %q", domainErr.Code, CodeUnixSocketListenFailed)
	}
	if got := contextValue(domainErr, "phase"); got != phase {
		t.Fatalf("error phase = %q, want %q", got, phase)
	}
	if got := contextValue(domainErr, "path"); got != path {
		t.Fatalf("error path = %q, want %q", got, path)
	}
	if got := contextValue(domainErr, "lock_path"); got != path+".lock" {
		t.Fatalf("error lock_path = %q, want %q", got, path+".lock")
	}
	return domainErr
}

func safeSocketParent(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.Chmod(root, 0700); err != nil {
		t.Fatalf("Chmod(test parent) error = %v", err)
	}
	return root
}

func startListenHelper(t *testing.T, path string) (*exec.Cmd, io.WriteCloser) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run", "^TestListenUnixSocketProcessHelper$")
	cmd.Env = append(os.Environ(),
		"XUI_LISTEN_UNIX_HELPER=1",
		"XUI_LISTEN_UNIX_PATH="+path,
	)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("StdoutPipe() error = %v", err)
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatalf("StdinPipe() error = %v", err)
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("start helper process error = %v", err)
	}

	ready := make(chan string, 1)
	go func() {
		line, _ := bufio.NewReader(stdout).ReadString('\n')
		ready <- line
	}()
	select {
	case line := <-ready:
		if line != "ready\n" {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			t.Fatalf("helper readiness line = %q, want ready", line)
		}
	case <-time.After(2 * time.Second):
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		t.Fatal("timed out waiting for helper readiness")
	}
	return cmd, stdin
}
