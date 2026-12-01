package accountingrelay

import (
	"context"
	"io"
	"net"
	"net/netip"
	"sync"
)

const udpBufferSize = 65535

func relayUDP(ctx context.Context, cancel context.CancelFunc, client net.Conn, flow Flow) {
	local, localOK := client.LocalAddr().(*net.TCPAddr)
	remote, remoteOK := client.RemoteAddr().(*net.TCPAddr)
	if !localOK || !remoteOK {
		_ = sendReply(client, replyFailure, nil)
		return
	}
	socket, err := net.ListenUDP("udp", &net.UDPAddr{IP: local.IP, Zone: local.Zone})
	if err != nil {
		_ = sendReply(client, replyFailure, nil)
		return
	}
	defer socket.Close()
	stopSocket := context.AfterFunc(ctx, func() { _ = socket.Close() })
	defer stopSocket()
	if ctx.Err() != nil || sendReply(client, replySuccess, socket.LocalAddr()) != nil {
		return
	}

	var workers sync.WaitGroup
	workers.Go(func() {
		_, _ = io.Copy(io.Discard, client)
		cancel()
	})
	defer func() {
		cancel()
		workers.Wait()
	}()

	// The native sing-box client puts its target in ASSOCIATE and creates its
	// UDP socket afterward. Pin the first valid UDP endpoint on the control
	// peer's IP, then use each datagram's own target.
	clientIP := remote.AddrPort().Addr().Unmap()
	var peer netip.AddrPort
	targets := make(map[string]net.Conn)
	buffer := make([]byte, udpBufferSize)
	for ctx.Err() == nil {
		n, source, err := socket.ReadFromUDPAddrPort(buffer)
		if err != nil {
			return
		}
		if source.Addr().Unmap() != clientIP || (peer.IsValid() && source != peer) {
			continue
		}
		address, payload, err := readDatagram(buffer[:n])
		if err != nil {
			continue
		}
		peer = source

		written := 0
		err = ctx.Err()
		if err == nil {
			target := targets[address]
			if target == nil {
				target, err = flow.Dial(ctx, "udp", address)
				if err == nil {
					targets[address] = target
					startUDPReplies(ctx, cancel, &workers, socket, peer, target, flow)
				}
			}
			if err == nil {
				written, err = writePayload(ctx, target, payload)
			}
		}
		if flow.recordTransfer(true, len(payload), written) != nil || err != nil {
			return
		}
	}
}

func startUDPReplies(ctx context.Context, cancel context.CancelFunc, workers *sync.WaitGroup, socket *net.UDPConn, peer netip.AddrPort, target net.Conn, flow Flow) {
	stopTarget := context.AfterFunc(ctx, func() { _ = target.Close() })
	workers.Go(func() {
		defer cancel()
		defer target.Close()
		defer stopTarget()
		header := appendSocketAddress([]byte{0, 0, 0}, target.RemoteAddr())
		if header == nil {
			return
		}
		buffer := make([]byte, len(header)+udpBufferSize)
		copy(buffer, header)
		payload := buffer[len(header):]
		for ctx.Err() == nil {
			read, readErr := target.Read(payload)
			if read > 0 || readErr == nil {
				written := 0
				err := ctx.Err()
				if err == nil {
					packet := buffer[:len(header)+read]
					var n int
					n, err = socket.WriteToUDPAddrPort(packet, peer)
					written = max(0, n-len(header))
					if err == nil && n != len(packet) {
						err = io.ErrShortWrite
					}
				}
				if flow.recordTransfer(false, read, written) != nil || err != nil {
					return
				}
			}
			if readErr != nil {
				return
			}
		}
	})
}
