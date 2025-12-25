package p2p

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flashsync/merkle"
	"fmt"
	"io"
	"net"
	"os"
)

type Message struct {
	Type     string
	Payload  string
	Data     []byte
	Offset   int64
	Children []string
}

// Global State
var CurrentFile string
var LookupTable map[string]int64
var LocalRoot *merkle.Node
var NodeMap map[string]*merkle.Node

// UpdateLocalState refreshes the global state when the file changes
func UpdateLocalState(root *merkle.Node, table map[string]int64) {
	LocalRoot = root
	LookupTable = table
	NodeMap = make(map[string]*merkle.Node)
	buildNodeMap(root)
}

func StartServer(port string, filepath string, table map[string]int64, root *merkle.Node) {
	CurrentFile = filepath
	UpdateLocalState(root, table)

	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		fmt.Printf("[TCP] Listen Error: %v\n", err)
		return
	}

	fmt.Printf("[TCP] Listening on %s (Merkle Sync Enabled)...\n", port)

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}

		ip := conn.RemoteAddr().(*net.TCPAddr).IP.String()
		Manager.Add(ip, conn)
		go HandleConn(conn)
	}
}

func buildNodeMap(n *merkle.Node) {
	if n == nil {
		return
	}
	NodeMap[n.Hash] = n
	buildNodeMap(n.Left)
	buildNodeMap(n.Right)
}

func HandleConn(conn net.Conn) {
	defer func() {
		ip := conn.RemoteAddr().(*net.TCPAddr).IP.String()
		Manager.Remove(ip)
		conn.Close()
	}()

	decoder := json.NewDecoder(conn)

	for {
		var msg Message
		err := decoder.Decode(&msg)
		if err != nil {
			if err != io.EOF {
				fmt.Printf("[TCP] Error: %v\n", err)
			}
			return
		}

		switch msg.Type {

		case "HELLO", "ANNOUNCE":
			fmt.Printf("[Sync] Peer Root: %s. Checking...\n", msg.Payload[:6])
			checkHash(conn, msg.Payload)

		case "GET_CHILDREN":
			handleGetChildren(conn, msg.Payload)

		case "CHILDREN":
			handleChildrenReply(conn, msg.Children)

		case "REQUEST":
			sendChunk(conn, msg.Payload)

		case "CHUNK":
			receiveChunk(msg.Payload, msg.Data, msg.Offset)
		}
	}
}

func checkHash(conn net.Conn, hash string) {
	if _, exists := NodeMap[hash]; exists {
		return
	}
	sendMsg(conn, Message{Type: "GET_CHILDREN", Payload: hash})
}

func handleChildrenReply(conn net.Conn, children []string) {
	for _, childHash := range children {
		checkHash(conn, childHash)
	}
}

func handleGetChildren(conn net.Conn, hash string) {
	node, exists := NodeMap[hash]
	if !exists {
		return
	}

	// Optimization: If leaf, send data directly
	if node.Left == nil && node.Right == nil {
		fmt.Printf("[Sync] Peer needs leaf %s. Sending data.\n", hash[:6])
		sendChunk(conn, hash)
		return
	}

	var children []string
	if node.Left != nil {
		children = append(children, node.Left.Hash)
	}
	if node.Right != nil {
		children = append(children, node.Right.Hash)
	}

	sendMsg(conn, Message{Type: "CHILDREN", Children: children})
}

func sendMsg(conn net.Conn, msg Message) {
	json.NewEncoder(conn).Encode(msg)
}

func sendChunk(conn net.Conn, hash string) {
	offset, exists := LookupTable[hash]
	if !exists {
		return
	}
	file, _ := os.Open(CurrentFile)
	defer file.Close()
	file.Seek(offset, 0)
	buf := make([]byte, merkle.BlockSize)
	n, _ := file.Read(buf)
	sendMsg(conn, Message{Type: "CHUNK", Payload: hash, Data: buf[:n], Offset: offset})
	fmt.Printf("[Upload] Sent chunk %s\n", hash[:6])
}

func receiveChunk(hash string, data []byte, offset int64) {
	h := sha256.Sum256(data)
	if hex.EncodeToString(h[:]) != hash {
		return
	}

	file, _ := os.OpenFile(CurrentFile, os.O_RDWR|os.O_CREATE, 0644)
	defer file.Close()
	file.Seek(offset, 0)
	file.Write(data)

	if LookupTable == nil {
		LookupTable = make(map[string]int64)
	}
	LookupTable[hash] = offset
	if NodeMap == nil {
		NodeMap = make(map[string]*merkle.Node)
	}
	NodeMap[hash] = &merkle.Node{Hash: hash}

	fmt.Printf("[Download] Wrote chunk %s\n", hash[:6])
}

func SendHello(conn net.Conn, myRoot string) {
	sendMsg(conn, Message{Type: "HELLO", Payload: myRoot})
}
