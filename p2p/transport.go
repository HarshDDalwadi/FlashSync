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
	Type    string
	Payload string
	Data    []byte
	Offset  int64
	List    []string
}

var CurrentFile string
var LookupTable map[string]int64

func StartServer(port string, filepath string, table map[string]int64) {
	CurrentFile = filepath
	LookupTable = table

	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		fmt.Printf("[TCP] Listen Error: %v\n", err)
		return
	}

	fmt.Printf("[TCP] Listening on %s...\n", port)

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}

		ip := conn.RemoteAddr().(*net.TCPAddr).IP.String()
		Manager.Add(ip, conn)

		// Run handler in background
		go HandleConn(conn)
	}
}

// Exported with Capital 'H' so main.go can use it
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
				fmt.Printf("[TCP] Decode Error: %v\n", err)
			}
			return
		}

		switch msg.Type {
		case "HELLO":
			fmt.Printf("[Sync] Connected. Peer Root: %s\n", msg.Payload[:6])
		case "ANNOUNCE":
			fmt.Printf("[Sync] Update detected! Root: %s. Requesting list...\n", msg.Payload[:6])
			sendMsg(conn, Message{Type: "GET_LIST"})
		case "GET_LIST":
			sendHashList(conn)
		case "HASH_LIST":
			downloadMissingChunks(conn, msg.List)
		case "REQUEST":
			sendChunk(conn, msg.Payload)
		case "CHUNK":
			receiveChunk(msg.Payload, msg.Data, msg.Offset)
		}
	}
}

func sendMsg(conn net.Conn, msg Message) {
	json.NewEncoder(conn).Encode(msg)
}

func sendHashList(conn net.Conn) {
	var list []string
	for hash := range LookupTable {
		list = append(list, hash)
	}
	sendMsg(conn, Message{Type: "HASH_LIST", List: list})
	fmt.Println("[Upload] Sent hash list.")
}

func downloadMissingChunks(conn net.Conn, remoteHashes []string) {
	needed := 0
	for _, hash := range remoteHashes {
		if _, exists := LookupTable[hash]; !exists {
			sendMsg(conn, Message{Type: "REQUEST", Payload: hash})
			needed++
		}
	}
	fmt.Printf("[Sync] Requesting %d missing chunks...\n", needed)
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

	sendMsg(conn, Message{
		Type:    "CHUNK",
		Payload: hash,
		Data:    buf[:n],
		Offset:  offset,
	})
	fmt.Printf("[Upload] Sent chunk %s\n", hash[:6])
}

func receiveChunk(hash string, data []byte, offset int64) {
	// Verify
	h := sha256.Sum256(data)
	if hex.EncodeToString(h[:]) != hash {
		fmt.Println("[Error] Corrupt chunk!")
		return
	}

	// Write
	file, err := os.OpenFile(CurrentFile, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		return
	}
	defer file.Close()

	file.Seek(offset, 0)
	file.Write(data)

	// Update local state
	if LookupTable == nil {
		LookupTable = make(map[string]int64)
	}
	LookupTable[hash] = offset

	fmt.Printf("[Download] Wrote chunk to offset %d\n", offset)
}

func SendHello(conn net.Conn, myRoot string) {
	sendMsg(conn, Message{Type: "HELLO", Payload: myRoot})
}
