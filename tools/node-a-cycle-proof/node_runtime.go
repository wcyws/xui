package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// A controlled HTTP source and direct VLESS client create actual official-Core
// traffic. No counters or execution receipts are synthesized.
func serveTraffic(root string) {
	listener, e := net.Listen("tcp", "0.0.0.0:0")
	must(e)
	must(os.WriteFile(root+"/traffic-endpoint.json", []byte(fmt.Sprintf(`{"port":%d}`, listener.Addr().(*net.TCPAddr).Port)), 0600))
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		size, e := strconv.Atoi(r.URL.Query().Get("bytes"))
		if e != nil || size < 1 {
			http.Error(w, "size", 400)
			return
		}
		w.Header().Set("Content-Length", strconv.Itoa(size))
		_, _ = io.CopyN(w, bytes.NewReader(bytes.Repeat([]byte("T"), size)), int64(size))
	})}
	done := make(chan os.Signal, 1)
	signal.Notify(done, syscall.SIGTERM, syscall.SIGINT)
	go func() { <-done; server.Close() }()
	_ = server.Serve(listener)
}
func probe(host string, port int, uuid, target string, targetPort, size int) (int, error) {
	c, e := net.DialTimeout("tcp", net.JoinHostPort(host, strconv.Itoa(port)), 3*time.Second)
	if e != nil {
		return 0, e
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(5 * time.Second))
	id, e := hex.DecodeString(strings.ReplaceAll(uuid, "-", ""))
	if e != nil || len(id) != 16 {
		return 0, fmt.Errorf("UUID")
	}
	ip := net.ParseIP(target).To4()
	if ip == nil {
		return 0, fmt.Errorf("IPv4 target")
	}
	header := append([]byte{0}, id...)
	header = append(header, 0, 1)
	p := make([]byte, 2)
	binary.BigEndian.PutUint16(p, uint16(targetPort))
	header = append(header, p...)
	header = append(header, 1)
	header = append(header, ip...)
	header = append(header, []byte(fmt.Sprintf("GET /?bytes=%d HTTP/1.1\r\nHost: proof\r\nConnection: close\r\n\r\n", size))...)
	if _, e = c.Write(header); e != nil {
		return 0, e
	}
	reply := make([]byte, 2)
	if _, e = io.ReadFull(c, reply); e != nil {
		return 0, e
	}
	if reply[1] > 0 {
		if _, e = io.CopyN(io.Discard, c, int64(reply[1])); e != nil {
			return 0, e
		}
	}
	response, e := http.ReadResponse(bufio.NewReader(c), nil)
	if e != nil {
		return 0, e
	}
	defer response.Body.Close()
	n, e := io.Copy(io.Discard, response.Body)
	return int(n), e
}
