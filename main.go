package main

import (
	"flag"
	"flashsync/merkle"
	"flashsync/p2p"
	"fmt"
	"log"
	"net"
	"os"
	"time"

	"github.com/fsnotify/fsnotify"
)

func main() {
	port := flag.String("port", "9000", "Port to listen on")
	target := flag.String("connect", "", "Peer to connect to (IP:Port)")
	file := flag.String("file", "video.mp4", "File to sync")
	flag.Parse()

	fmt.Printf("=== FLASHSYNC Node [%s] ===\n", *port)

	// Ensure file exists
	if _, err := os.Stat(*file); os.IsNotExist(err) {
		fmt.Println("File not found. Creating empty file...")
		os.Create(*file)
	}

	// Initial Tree
	root, lookup, _ := merkle.NewTreeFromFile(*file)
	if root == nil {
		root = &merkle.Node{Hash: "EMPTY"}
	}
	fmt.Printf("Current Root: %s\n", root.Hash[:6])

	// Start Server
	go p2p.StartServer(*port, *file, lookup, root)

	// Start Watcher
	go startFileWatcher(*file)

	// Connect or Discover
	if *target != "" {
		go func() {
			time.Sleep(1 * time.Second) // Let server start
			connectToPeer(*target, root.Hash)
		}()
	} else {
		peerChan := p2p.StartDiscovery()
		go func() {
			for peer := range peerChan {
				connectToPeer(peer+":"+*port, root.Hash)
			}
		}()
	}

	select {} // Block forever
}

func connectToPeer(address string, myRoot string) {
	fmt.Printf("Connecting to %s...\n", address)
	conn, err := net.Dial("tcp", address)
	if err != nil {
		fmt.Printf("Failed to connect: %v\n", err)
		return
	}

	p2p.Manager.Add(address, conn)
	p2p.SendHello(conn, myRoot)

	// Listen for replies
	go p2p.HandleConn(conn)
}

func startFileWatcher(path string) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Fatal(err)
	}
	defer watcher.Close()
	watcher.Add(path)

	for {
		select {
		case event := <-watcher.Events:
			if event.Op&fsnotify.Write == fsnotify.Write {
				fmt.Println("\n[Watcher] File changed!")
				time.Sleep(100 * time.Millisecond) // Debounce

				newRoot, newLookup, _ := merkle.NewTreeFromFile(path)

				// CRITICAL FIX: Update global state so we can serve the new chunks
				p2p.UpdateLocalState(newRoot, newLookup)

				p2p.Manager.BroadcastRoot(newRoot.Hash)
			}
		case err := <-watcher.Errors:
			fmt.Println("Watcher Error:", err)
		}
	}
}
