package p2p

import (
	"fmt"
	"net"
	"strings"
	"time"
)

const (
	DiscoveryPort = 9999
	ProtocolID    = "FLASHSYNC_V1"
)

func StartDiscovery() chan string {
	foundPeers := make(chan string)
	go listen(foundPeers)
	go broadcast()
	return foundPeers
}

func listen(peerCh chan string) {
	addr, _ := net.ResolveUDPAddr("udp", fmt.Sprintf(":%d", DiscoveryPort))
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		return
	}
	defer conn.Close()

	buf := make([]byte, 1024)
	seenPeers := make(map[string]bool)

	for {
		n, remoteAddr, err := conn.ReadFromUDP(buf)
		if err != nil {
			continue
		}
		msg := string(buf[:n])
		if strings.HasPrefix(msg, ProtocolID) {
			peerIP := remoteAddr.IP.String()
			if !seenPeers[peerIP] {
				seenPeers[peerIP] = true
				peerCh <- peerIP
			}
		}
	}
}

func broadcast() {
	addr, _ := net.ResolveUDPAddr("udp", fmt.Sprintf("255.255.255.255:%d", DiscoveryPort))
	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		return
	}
	defer conn.Close()

	ticker := time.NewTicker(5 * time.Second)
	for range ticker.C {
		conn.Write([]byte(fmt.Sprintf("%s:I_AM_HERE", ProtocolID)))
	}
}
