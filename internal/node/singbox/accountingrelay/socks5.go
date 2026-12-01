package accountingrelay

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/netip"
	"slices"
	"strconv"
)

// The method, credential, request and datagram codecs are adapted from
// things-go/go-socks5 at 52f94adf2c335169546eabb5f8280933bd14b90e, statute/{method,auth,message,addr,datagram}.go.
// See LICENSE.socks5.
const (
	socksVersion = 5
	userPass     = 2
	noMethod     = 0xff
	authVersion  = 1
	authSuccess  = 0
	authFailure  = 1

	commandConnect   = 1
	commandAssociate = 3

	replySuccess            = 0
	replyFailure            = 1
	replyCommandUnsupported = 7
	replyAddressUnsupported = 8

	addressIPv4   = 1
	addressDomain = 3
	addressIPv6   = 4
)

var errSOCKSMessage = errors.New("invalid SOCKS5 message")

func readCredentials(client net.Conn) (string, string, error) {
	var header [2]byte
	if _, err := io.ReadFull(client, header[:]); err != nil || header[0] != socksVersion {
		return "", "", errSOCKSMessage
	}
	methods := make([]byte, header[1])
	if _, err := io.ReadFull(client, methods); err != nil {
		return "", "", err
	}
	if !slices.Contains(methods, byte(userPass)) {
		_, _ = client.Write([]byte{socksVersion, noMethod})
		return "", "", errSOCKSMessage
	}
	if _, err := client.Write([]byte{socksVersion, userPass}); err != nil {
		return "", "", err
	}
	if _, err := io.ReadFull(client, header[:1]); err != nil || header[0] != authVersion {
		return "", "", errSOCKSMessage
	}
	username, err := readSOCKSString(client)
	if err != nil {
		return "", "", err
	}
	password, err := readSOCKSString(client)
	return username, password, err
}

func readSOCKSString(r io.Reader) (string, error) {
	var size [1]byte
	if _, err := io.ReadFull(r, size[:]); err != nil || size[0] == 0 {
		return "", errSOCKSMessage
	}
	value := make([]byte, size[0])
	_, err := io.ReadFull(r, value)
	return string(value), err
}

func readSOCKSAddress(r io.Reader) (string, error) {
	var kind [1]byte
	if _, err := io.ReadFull(r, kind[:]); err != nil {
		return "", err
	}
	var host string
	switch kind[0] {
	case addressIPv4:
		var ip [4]byte
		if _, err := io.ReadFull(r, ip[:]); err != nil {
			return "", err
		}
		host = netip.AddrFrom4(ip).String()
	case addressIPv6:
		var ip [16]byte
		if _, err := io.ReadFull(r, ip[:]); err != nil {
			return "", err
		}
		host = netip.AddrFrom16(ip).String()
	case addressDomain:
		var err error
		host, err = readSOCKSString(r)
		if err != nil {
			return "", err
		}
	default:
		return "", errSOCKSMessage
	}
	var port [2]byte
	if _, err := io.ReadFull(r, port[:]); err != nil {
		return "", err
	}
	return net.JoinHostPort(host, strconv.Itoa(int(binary.BigEndian.Uint16(port[:])))), nil
}

func readDatagram(packet []byte) (string, []byte, error) {
	if len(packet) < 3 || packet[0] != 0 || packet[1] != 0 || packet[2] != 0 {
		return "", nil, errSOCKSMessage
	}
	reader := bytes.NewReader(packet[3:])
	address, err := readSOCKSAddress(reader)
	return address, packet[len(packet)-reader.Len():], err
}

func appendSocketAddress(header []byte, address net.Addr) []byte {
	if address == nil {
		return nil
	}
	socket, err := netip.ParseAddrPort(address.String())
	if err != nil {
		return nil
	}
	ip := socket.Addr().Unmap()
	if ip.Is4() {
		ipv4 := ip.As4()
		header = append(header, addressIPv4)
		header = append(header, ipv4[:]...)
	} else {
		ipv6 := ip.As16()
		header = append(header, addressIPv6)
		header = append(header, ipv6[:]...)
	}
	return binary.BigEndian.AppendUint16(header, socket.Port())
}

func sendReply(client net.Conn, status byte, address net.Addr) error {
	header := []byte{socksVersion, status, 0}
	message := appendSocketAddress(header, address)
	if message == nil {
		message = append(header, addressIPv4, 0, 0, 0, 0, 0, 0)
	}
	_, err := client.Write(message)
	return err
}
