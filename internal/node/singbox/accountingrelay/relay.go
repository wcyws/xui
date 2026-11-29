package accountingrelay

import (
	"context"
	"io"
	"net"
	"sync"
)

// Observation is one transfer's actual payload read and write, with one pair
// set per direction. A failed or partial write can leave the counts unequal.
type Observation struct {
	IngressUp   int64
	IngressDown int64
	EgressUp    int64
	EgressDown  int64
}

// Flow supplies the policy context and the destination dialer for one session.
// Dial receives tcp or udp and the requested host:port. A wrapped TCP socket
// should expose CloseWrite to preserve half-closes in both directions.
type Flow struct {
	Context context.Context
	Dial    func(context.Context, string, string) (net.Conn, error)
	// Record commits the transfer before its pump reads again. It may be called
	// concurrently by different pumps. An error closes the session.
	Record func(Observation) error
	// Done, if set, is called once after the session closes and all callbacks return.
	Done func()
}

// Authorize validates the RFC1929 username and password and supplies their flow.
type Authorize func(context.Context, string, string) (Flow, error)

// Serve owns the supplied loopback TCP listener. It returns the context error
// on cancellation or the accept error after closing and draining all sessions.
func Serve(ctx context.Context, listener net.Listener, authorize Authorize) error {
	ctx, cancel := context.WithCancel(ctx)
	stopListener := context.AfterFunc(ctx, func() { _ = listener.Close() })
	var sessions sync.WaitGroup
	defer func() {
		stopListener()
		_ = listener.Close()
		cancel()
		sessions.Wait()
	}()
	for {
		client, err := listener.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return err
		}
		sessions.Go(func() { serveClient(ctx, client, authorize) })
	}
}

func serveClient(parent context.Context, client net.Conn, authorize Authorize) {
	admission, endAdmission := context.WithCancel(parent)
	closeClient := func() { _ = client.Close() }
	stopClient := context.AfterFunc(admission, closeClient)
	var done func()
	defer func() {
		stopClient()
		closeClient()
		endAdmission()
		if done != nil {
			done()
		}
	}()

	username, password, err := readCredentials(client)
	if err != nil || admission.Err() != nil {
		return
	}
	flow, err := authorize(admission, username, password)
	if err != nil {
		_, _ = client.Write([]byte{authVersion, authFailure})
		return
	}
	done = flow.Done
	if flow.Context == nil || flow.Dial == nil || flow.Record == nil || flow.Context.Err() != nil {
		_, _ = client.Write([]byte{authVersion, authFailure})
		return
	}
	// Keep the policy's deadline and values on the context passed to Dial.
	ctx, cancel := context.WithCancel(flow.Context)
	defer cancel()
	stopAdmission := context.AfterFunc(admission, cancel)
	defer stopAdmission()
	stopFlow := context.AfterFunc(ctx, closeClient)
	defer stopFlow()
	if admission.Err() != nil || ctx.Err() != nil {
		return
	}
	if _, err := client.Write([]byte{authVersion, authSuccess}); err != nil {
		return
	}

	var request [3]byte
	if _, err := io.ReadFull(client, request[:]); err != nil || request[0] != socksVersion || request[2] != 0 {
		return
	}
	address, err := readSOCKSAddress(client)
	if err != nil {
		_ = sendReply(client, replyAddressUnsupported, nil)
		return
	}
	switch request[1] {
	case commandConnect:
		relayTCP(ctx, cancel, client, address, flow)
	case commandAssociate:
		relayUDP(ctx, cancel, client, flow)
	default:
		_ = sendReply(client, replyCommandUnsupported, nil)
	}
}

func relayTCP(ctx context.Context, cancel context.CancelFunc, client net.Conn, address string, flow Flow) {
	if ctx.Err() != nil {
		return
	}
	target, err := flow.Dial(ctx, "tcp", address)
	if err != nil {
		_ = sendReply(client, replyFailure, nil)
		return
	}
	stopTarget := context.AfterFunc(ctx, func() { _ = target.Close() })
	defer func() {
		stopTarget()
		_ = target.Close()
	}()
	if ctx.Err() != nil || sendReply(client, replySuccess, target.LocalAddr()) != nil {
		return
	}

	var pumps sync.WaitGroup
	pumps.Go(func() { copyTCP(ctx, cancel, target, client, flow, true) })
	copyTCP(ctx, cancel, client, target, flow, false)
	pumps.Wait()
}

func copyTCP(ctx context.Context, cancel context.CancelFunc, dst, src net.Conn, flow Flow, upload bool) {
	buffer := make([]byte, 32*1024)
	for ctx.Err() == nil {
		read, readErr := src.Read(buffer)
		if read > 0 {
			written, writeErr := writePayload(ctx, dst, buffer[:read])
			if flow.recordTransfer(upload, read, written) != nil || writeErr != nil {
				cancel()
				return
			}
		}
		if readErr == io.EOF {
			// As in the upstream proxy, a clean EOF only ends this direction
			// on a TCP socket. The reverse pump can still deliver a response.
			if writer, ok := dst.(interface{ CloseWrite() error }); ok {
				if writer.CloseWrite() != nil {
					cancel()
				}
			} else {
				cancel()
			}
			return
		}
		if readErr != nil {
			cancel()
			return
		}
	}
}

func writePayload(ctx context.Context, dst io.Writer, payload []byte) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	n, err := dst.Write(payload)
	if err == nil && n != len(payload) {
		err = io.ErrShortWrite
	}
	return n, err
}

func (f Flow) recordTransfer(upload bool, read, written int) error {
	if read == 0 && written == 0 {
		return nil
	}
	if upload {
		return f.Record(Observation{IngressUp: int64(read), EgressUp: int64(written)})
	}
	return f.Record(Observation{EgressDown: int64(read), IngressDown: int64(written)})
}
