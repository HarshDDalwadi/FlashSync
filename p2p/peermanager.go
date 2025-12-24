package p2p

import (
	"encoding/json"
	"fmt"
	"net"
	"sync"
)

type PeerManager struct {
	peers map[string]net.Conn
	lock  sync.Mutex
}

var Manager = PeerManager{
	peers: make(map[string]net.Conn),
}

func (pm *PeerManager) Add(ip string, conn net.Conn) {
	pm.lock.Lock()
	defer pm.lock.Unlock()
	pm.peers[ip] = conn
	fmt.Printf("[Manager] Peer %s connected. Total: %d\n", ip, len(pm.peers))
}

func (pm *PeerManager) Remove(ip string) {
	pm.lock.Lock()
	defer pm.lock.Unlock()
	if _, ok := pm.peers[ip]; ok {
		delete(pm.peers, ip)
		fmt.Printf("[Manager] Peer %s removed.\n", ip)
	}
}

func (pm *PeerManager) BroadcastRoot(newRootHash string) {
	pm.lock.Lock()
	defer pm.lock.Unlock()

	msg := Message{
		Type:    "ANNOUNCE",
		Payload: newRootHash,
	}

	fmt.Printf("[Broadcast] Sending new root %s to %d peers...\n", newRootHash[:6], len(pm.peers))

	for ip, conn := range pm.peers {
		go func(c net.Conn, targetIP string) {
			encoder := json.NewEncoder(c)
			if err := encoder.Encode(msg); err != nil {
				pm.Remove(targetIP)
			}
		}(conn, ip)
	}
}
