package common

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"golang.org/x/sys/unix"
)

const (
	EventUnixSocketListen                   = "NODE_IPC_LISTEN"
	CodeUnixSocketListenFailed derrors.Code = "node.ipc_listen_failed"

	listenUnixSocketOp  = "ipc.ListenUnixSocket"
	unixListenerCloseOp = "ipc.UnixListener.Close"

	phaseValidate     = "validate"
	phaseParent       = "parent"
	phaseLockOpen     = "lock_open"
	phaseLockValidate = "lock_validate"
	phaseLockAcquire  = "lock_acquire"
	phaseInspect      = "inspect"
	phaseProbe        = "probe"
	phaseRemove       = "remove"
	phaseListen       = "listen"
	phaseClose        = "close"
	phaseCleanup      = "cleanup"
	phaseUnlock       = "unlock"
	phaseLockClose    = "lock_close"
)

const unixSocketProbeTimeout = 250 * time.Millisecond

// postBindGateHook is a package-private seam for the bind-to-gate race proof.
var postBindGateHook = func() {}

// beforeBoundIdentityCaptureHook is a package-private seam for the bind-to-first-identity proof.
var beforeBoundIdentityCaptureHook = func() {}

// dialUnixSocketProbe is a package-private seam for the probe close-failure proof.
var dialUnixSocketProbe = func(path string, timeout time.Duration) (net.Conn, error) {
	return net.DialTimeout("unix", path, timeout)
}

// UnixListener owns a Unix-domain listener and its lifecycle lock.
type UnixListener struct {
	listener   *net.UnixListener
	path       string
	lockPath   string
	parentPath string
	parentInfo os.FileInfo
	lockFile   *os.File
	lockInfo   os.FileInfo
	socketInfo os.FileInfo
	closeOnce  sync.Once
	closeErr   error
}

// ListenUnixSocket binds an owned Unix-domain listener at the exact caller
// supplied filesystem pathname.
func ListenUnixSocket(path string) (*UnixListener, error) {
	lockPath := deriveLifecycleLockPath(path)
	if path == "" {
		return nil, listenFailure(phaseValidate, path, lockPath, errors.New("socket path must not be empty"))
	}
	if strings.HasPrefix(path, "@") {
		return nil, listenFailure(phaseValidate, path, lockPath, errors.New("abstract Unix socket names are not supported"))
	}

	parentPath := lexicalParent(path)
	parentInfo, err := validateParent(parentPath)
	if err != nil {
		return nil, listenFailure(phaseParent, path, lockPath, err)
	}

	lockFile, err := openLifecycleLock(lockPath)
	if err != nil {
		return nil, listenFailure(phaseLockOpen, path, lockPath, err)
	}

	lockInfo, err := validateLifecycleLock(lockFile, lockPath)
	if err != nil {
		return nil, closeUnheldLock(lockFile, path, lockPath, listenFailure(phaseLockValidate, path, lockPath, err))
	}

	if err := syscall.Flock(int(lockFile.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return nil, closeUnheldLock(lockFile, path, lockPath, listenFailure(phaseLockAcquire, path, lockPath, err))
	}

	if err := ensureLockStable(lockFile, lockPath, lockInfo); err != nil {
		return nil, releaseLockedLock(lockFile, path, lockPath, listenFailure(phaseLockValidate, path, lockPath, err))
	}
	if err := ensureParentStable(parentPath, parentInfo); err != nil {
		return nil, releaseLockedLock(lockFile, path, lockPath, listenFailure(phaseParent, path, lockPath, err))
	}

	existing, err := inspectSocketPath(path)
	if err != nil {
		return nil, releaseLockedLock(lockFile, path, lockPath, listenFailure(phaseInspect, path, lockPath, err))
	}
	if existing != nil {
		probe, probeErr := probeSocket(path)
		if probeErr != nil {
			if probe == socketProbeActive {
				probeErr = errors.Join(syscall.EADDRINUSE, probeErr)
			}
			return nil, releaseLockedLock(lockFile, path, lockPath, listenFailure(phaseProbe, path, lockPath, probeErr))
		}
		if probe == socketProbeActive {
			return nil, releaseLockedLock(lockFile, path, lockPath, listenFailure(phaseProbe, path, lockPath, syscall.EADDRINUSE))
		}
		if probe != socketProbeStale {
			return nil, releaseLockedLock(lockFile, path, lockPath, listenFailure(phaseProbe, path, lockPath, errors.New("Unix socket probe was inconclusive")))
		}
		if err := removeStaleSocket(path, existing, lockFile, lockPath, parentPath, parentInfo); err != nil {
			return nil, releaseLockedLock(lockFile, path, lockPath, listenFailure(phaseRemove, path, lockPath, err))
		}
	}

	if err := ensureLockStable(lockFile, lockPath, lockInfo); err != nil {
		return nil, releaseLockedLock(lockFile, path, lockPath, listenFailure(phaseLockValidate, path, lockPath, err))
	}
	if err := ensureParentStable(parentPath, parentInfo); err != nil {
		return nil, releaseLockedLock(lockFile, path, lockPath, listenFailure(phaseParent, path, lockPath, err))
	}

	temporaryPath, err := reserveBindPath(path)
	if err != nil {
		return nil, releaseLockedLock(lockFile, path, lockPath, listenFailure(phaseListen, path, lockPath, err))
	}

	netListener, err := net.ListenUnix("unix", &net.UnixAddr{Name: temporaryPath, Net: "unix"})
	if err != nil {
		return nil, releaseLockedLock(lockFile, path, lockPath, listenFailure(phaseListen, path, lockPath, err))
	}
	netListener.SetUnlinkOnClose(false)
	beforeBoundIdentityCaptureHook()

	temporaryInfo, err := os.Lstat(temporaryPath)
	if err != nil {
		return nil, failAfterBind(netListener, lockFile, path, lockPath, listenFailure(phaseListen, path, lockPath, err))
	}
	if temporaryInfo.Mode()&os.ModeSocket == 0 {
		return nil, failAfterBind(netListener, lockFile, path, lockPath, listenFailure(phaseListen, path, lockPath, errors.New("bound temporary path is not a Unix socket")))
	}
	if err := renameNoReplace(temporaryPath, path); err != nil {
		primary := listenFailure(phaseListen, path, lockPath, err)
		return nil, failAfterBindWithOwnedPath(netListener, lockFile, temporaryPath, temporaryInfo, path, lockPath, primary)
	}

	boundInfo, err := os.Lstat(path)
	if err != nil {
		return nil, failAfterBind(netListener, lockFile, path, lockPath, listenFailure(phaseListen, path, lockPath, err))
	}
	if boundInfo.Mode()&os.ModeSocket == 0 {
		return nil, failAfterBind(netListener, lockFile, path, lockPath, listenFailure(phaseListen, path, lockPath, errors.New("bound path is not a Unix socket")))
	}
	if !os.SameFile(temporaryInfo, boundInfo) {
		return nil, failAfterBind(netListener, lockFile, path, lockPath, listenFailure(phaseListen, path, lockPath, errors.New("bound socket pathname changed inode")))
	}

	postBindGateHook()
	currentBoundInfo, err := os.Lstat(path)
	if err != nil {
		return nil, failAfterBind(netListener, lockFile, path, lockPath, listenFailure(phaseListen, path, lockPath, err))
	}
	if currentBoundInfo.Mode()&os.ModeSocket == 0 {
		return nil, failAfterBind(netListener, lockFile, path, lockPath, listenFailure(phaseListen, path, lockPath, errors.New("bound socket pathname changed to a non-socket")))
	}
	if !os.SameFile(boundInfo, currentBoundInfo) {
		return nil, failAfterBind(netListener, lockFile, path, lockPath, listenFailure(phaseListen, path, lockPath, errors.New("bound socket pathname changed inode")))
	}
	if err := ensureLockStable(lockFile, lockPath, lockInfo); err != nil {
		return nil, failAfterBind(netListener, lockFile, path, lockPath, listenFailure(phaseLockValidate, path, lockPath, err))
	}
	if err := ensureParentStable(parentPath, parentInfo); err != nil {
		return nil, failAfterBind(netListener, lockFile, path, lockPath, listenFailure(phaseParent, path, lockPath, err))
	}

	return &UnixListener{
		listener:   netListener,
		path:       path,
		lockPath:   lockPath,
		parentPath: parentPath,
		parentInfo: parentInfo,
		lockFile:   lockFile,
		lockInfo:   lockInfo,
		socketInfo: boundInfo,
	}, nil
}

type socketProbeResult uint8

const (
	socketProbeStale socketProbeResult = iota + 1
	socketProbeActive
)

func inspectSocketPath(path string) (os.FileInfo, error) {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeSocket == 0 {
		return nil, fmt.Errorf("socket path is not a Unix socket: mode=%s", info.Mode().String())
	}
	return info, nil
}

func probeSocket(path string) (socketProbeResult, error) {
	conn, err := dialUnixSocketProbe(path, unixSocketProbeTimeout)
	if err == nil {
		if closeErr := conn.Close(); closeErr != nil {
			return socketProbeActive, closeErr
		}
		return socketProbeActive, nil
	}
	if errors.Is(err, syscall.ECONNREFUSED) {
		return socketProbeStale, nil
	}
	return 0, err
}

func removeStaleSocket(path string, observed os.FileInfo, lockFile *os.File, lockPath, parentPath string, parentInfo os.FileInfo) error {
	if err := ensureLockStable(lockFile, lockPath, nil); err != nil {
		return err
	}
	if err := ensureParentStable(parentPath, parentInfo); err != nil {
		return err
	}
	current, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if current.Mode()&os.ModeSocket == 0 {
		return errors.New("stale socket path changed to a non-socket")
	}
	if !os.SameFile(observed, current) {
		return errors.New("stale socket pathname changed inode")
	}
	return removeOwnedEntry(path, observed)
}

// Accept implements net.Listener.
func (l *UnixListener) Accept() (net.Conn, error) {
	return l.listener.Accept()
}

// Addr implements net.Listener.
func (l *UnixListener) Addr() net.Addr {
	return &net.UnixAddr{Name: l.path, Net: "unix"}
}

// Close closes the listener, removes only its still-owned socket entry, and
// releases the lifecycle lock. It is safe and idempotent for concurrent calls.
func (l *UnixListener) Close() error {
	l.closeOnce.Do(func() {
		var terminal error
		if err := l.listener.Close(); err != nil {
			terminal = closeFailure(phaseClose, l.path, l.lockPath, err)
		} else {
			if err := ensureLockStable(l.lockFile, l.lockPath, l.lockInfo); err != nil {
				terminal = closeFailure(phaseCleanup, l.path, l.lockPath, err)
			} else if err := ensureParentStable(l.parentPath, l.parentInfo); err != nil {
				terminal = closeFailure(phaseCleanup, l.path, l.lockPath, err)
			} else if err := cleanupOwnedSocket(l.path, l.socketInfo); err != nil {
				terminal = closeFailure(phaseCleanup, l.path, l.lockPath, err)
			}
		}

		if err := syscall.Flock(int(l.lockFile.Fd()), syscall.LOCK_UN); err != nil {
			terminal = errors.Join(terminal, closeFailure(phaseUnlock, l.path, l.lockPath, err))
		}
		if err := l.lockFile.Close(); err != nil {
			terminal = errors.Join(terminal, closeFailure(phaseLockClose, l.path, l.lockPath, err))
		}
		l.closeErr = terminal
	})
	return l.closeErr
}

func cleanupOwnedSocket(path string, expected os.FileInfo) error {
	current, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if current.Mode()&os.ModeSocket == 0 {
		return errors.New("owned socket path changed to a non-socket")
	}
	if expected == nil || !os.SameFile(expected, current) {
		return errors.New("owned socket pathname changed inode")
	}
	return removeOwnedEntry(path, expected)
}

func failAfterBind(netListener *net.UnixListener, lockFile *os.File, path, lockPath string, primary error) error {
	if err := netListener.Close(); err != nil {
		primary = errors.Join(primary, closeFailure(phaseClose, path, lockPath, err))
	}
	return releaseLockedLock(lockFile, path, lockPath, primary)
}

func failAfterBindWithOwnedPath(netListener *net.UnixListener, lockFile *os.File, ownedPath string, ownedInfo os.FileInfo, path, lockPath string, primary error) error {
	if err := cleanupOwnedSocket(ownedPath, ownedInfo); err != nil {
		primary = errors.Join(primary, listenFailure(phaseCleanup, path, lockPath, err))
	}
	return failAfterBind(netListener, lockFile, path, lockPath, primary)
}

func removeOwnedEntry(path string, expected os.FileInfo) error {
	temporaryPath, err := reserveCleanupPath(path)
	if err != nil {
		return err
	}
	if err := renameNoReplace(path, temporaryPath); err != nil {
		return err
	}

	movedInfo, err := os.Lstat(temporaryPath)
	if err != nil {
		return errors.Join(err, restoreMovedEntry(temporaryPath, path))
	}
	if expected == nil || !os.SameFile(expected, movedInfo) {
		identityErr := errors.New("owned entry changed inode during atomic cleanup")
		return errors.Join(identityErr, restoreMovedEntry(temporaryPath, path))
	}
	if err := os.Remove(temporaryPath); err != nil {
		return errors.Join(err, restoreMovedEntry(temporaryPath, path))
	}
	return nil
}

func restoreMovedEntry(temporaryPath, path string) error {
	if err := renameNoReplace(temporaryPath, path); err != nil {
		return fmt.Errorf("restore moved Unix socket entry: %w", err)
	}
	return nil
}

func reserveCleanupPath(path string) (string, error) {
	temporary, err := os.CreateTemp(lexicalParent(path), ".xui-ipc-cleanup-*")
	if err != nil {
		return "", err
	}
	temporaryPath := temporary.Name()
	if err := temporary.Close(); err != nil {
		_ = os.Remove(temporaryPath)
		return "", err
	}
	if err := os.Remove(temporaryPath); err != nil {
		return "", err
	}
	return temporaryPath, nil
}

func reserveBindPath(path string) (string, error) {
	temporary, err := os.CreateTemp(lexicalParent(path), ".x-*")
	if err != nil {
		return "", err
	}
	temporaryPath := temporary.Name()
	if err := temporary.Close(); err != nil {
		_ = os.Remove(temporaryPath)
		return "", err
	}
	if err := os.Remove(temporaryPath); err != nil {
		return "", err
	}
	return temporaryPath, nil
}

func deriveLifecycleLockPath(path string) string {
	return path + ".lock"
}

func lexicalParent(path string) string {
	separator := strings.LastIndexByte(path, filepath.Separator)
	if separator < 0 {
		return "."
	}
	if separator == 0 {
		return string(filepath.Separator)
	}
	return path[:separator]
}

func renameNoReplace(oldPath, newPath string) error {
	return unix.Renameat2(unix.AT_FDCWD, oldPath, unix.AT_FDCWD, newPath, unix.RENAME_NOREPLACE)
}

func validateParent(path string) (os.FileInfo, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if err := validateParentInfo(info); err != nil {
		return nil, err
	}
	return info, nil
}

func validateParentInfo(info os.FileInfo) error {
	if info == nil || !info.IsDir() {
		return errors.New("socket parent is not a directory")
	}
	if info.Mode().Perm()&0022 != 0 {
		return fmt.Errorf("socket parent is writable by group or other: mode=%#o", info.Mode().Perm())
	}
	uid, ok := fileOwnerUID(info)
	if !ok {
		return errors.New("socket parent owner is unavailable")
	}
	if uid != uint32(os.Geteuid()) {
		return fmt.Errorf("socket parent owner uid=%d, want effective uid=%d", uid, os.Geteuid())
	}
	return nil
}

func openLifecycleLock(path string) (*os.File, error) {
	fd, err := syscall.Open(
		path,
		syscall.O_RDWR|syscall.O_CREAT|syscall.O_CLOEXEC|syscall.O_NOFOLLOW,
		0600,
	)
	if err != nil {
		return nil, err
	}
	file := os.NewFile(uintptr(fd), path)
	if file == nil {
		_ = syscall.Close(fd)
		return nil, errors.New("failed to wrap lifecycle lock file descriptor")
	}
	return file, nil
}

func validateLifecycleLock(file *os.File, path string) (os.FileInfo, error) {
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if err := validateLockInfo(info); err != nil {
		return nil, err
	}
	pathInfo, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if err := validateLockInfo(pathInfo); err != nil {
		return nil, err
	}
	if !os.SameFile(info, pathInfo) {
		return nil, errors.New("lifecycle lock pathname changed inode")
	}
	return info, nil
}

func validateLockInfo(info os.FileInfo) error {
	if info == nil || !info.Mode().IsRegular() {
		return errors.New("lifecycle lock is not a regular file")
	}
	mode := info.Mode() & (os.ModePerm | os.ModeSetuid | os.ModeSetgid | os.ModeSticky)
	if mode != 0600 {
		return fmt.Errorf("lifecycle lock mode=%#o, want 0600", mode)
	}
	uid, ok := fileOwnerUID(info)
	if !ok {
		return errors.New("lifecycle lock owner is unavailable")
	}
	if uid != uint32(os.Geteuid()) {
		return fmt.Errorf("lifecycle lock owner uid=%d, want effective uid=%d", uid, os.Geteuid())
	}
	return nil
}

func ensureLockStable(file *os.File, path string, expected os.FileInfo) error {
	current, err := file.Stat()
	if err != nil {
		return err
	}
	if err := validateLockInfo(current); err != nil {
		return err
	}
	if expected != nil && !os.SameFile(current, expected) {
		return errors.New("lifecycle lock descriptor inode changed")
	}
	pathInfo, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if err := validateLockInfo(pathInfo); err != nil {
		return err
	}
	if !os.SameFile(current, pathInfo) {
		return errors.New("lifecycle lock pathname changed inode")
	}
	return nil
}

func ensureParentStable(path string, expected os.FileInfo) error {
	current, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if err := validateParentInfo(current); err != nil {
		return err
	}
	if expected != nil && !os.SameFile(current, expected) {
		return errors.New("socket parent pathname changed inode")
	}
	return nil
}

func fileOwnerUID(info os.FileInfo) (uint32, bool) {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, false
	}
	return stat.Uid, true
}

func closeUnheldLock(file *os.File, path, lockPath string, primary error) error {
	if err := file.Close(); err != nil {
		primary = errors.Join(primary, listenFailure(phaseLockClose, path, lockPath, err))
	}
	return primary
}

func releaseLockedLock(file *os.File, path, lockPath string, primary error) error {
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_UN); err != nil {
		primary = errors.Join(primary, listenFailure(phaseUnlock, path, lockPath, err))
	}
	if err := file.Close(); err != nil {
		primary = errors.Join(primary, listenFailure(phaseLockClose, path, lockPath, err))
	}
	return primary
}

func listenFailure(phase, path, lockPath string, cause error) error {
	return diagnosticFailure(listenUnixSocketOp, phase, path, lockPath, cause)
}

func closeFailure(phase, path, lockPath string, cause error) error {
	return diagnosticFailure(unixListenerCloseOp, phase, path, lockPath, cause)
}

func diagnosticFailure(op, phase, path, lockPath string, cause error) error {
	return derrors.New(CodeUnixSocketListenFailed, "node Unix socket listener failed").
		WithOp(op).
		WithContext(
			"event", EventUnixSocketListen,
			"phase", phase,
			"path", path,
			"lock_path", lockPath,
		).
		WithWrap(cause)
}
