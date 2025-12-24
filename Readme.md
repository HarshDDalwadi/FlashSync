# ⚡ FlashSync

**FlashSync** is a lightweight, distributed Peer-to-Peer (P2P) file synchronization tool written in Go.

It allows multiple computers on the same Local Area Network (LAN) to automatically discover each other and keep a specific file in sync in real-time. Unlike traditional tools that upload the entire file on every change, FlashSync uses **Merkle Trees** to detect exactly which parts of a file have changed and transfers only the modified chunks.

## 🚀 Features

* **Peer-to-Peer Architecture:** No central server required. Computers talk directly to each other.
* **Automatic Discovery:** Uses UDP Multicast to find other FlashSync nodes on the WiFi automatically.
* **Incremental Sync:** Uses Merkle Trees to identify changes. If you change 1KB in a 1GB file, only 1KB is transferred.
* **Real-time Updates:** Watches the file system for changes (`fsnotify`) and triggers syncs instantly.
* **Data Integrity:** Every chunk is verified using SHA-256 hashing before being written to disk.
* **Resilient:** Handles dynamic peer joining/leaving.

## 🛠️ How It Works

[Image of p2p file sync architecture diagram]

FlashSync operates using three distinct layers:
1.  **The Brain (Merkle Tree):** Breaks the file into 1KB blocks and builds a hash tree. This allows O(log n) comparison to find differences between two files.
2.  **The Ears (UDP Discovery):** Broadcasts "I_AM_HERE" packets on port 9999 to find peers without manual IP configuration.
3.  **The Arms (TCP Transport):** Establishes persistent TCP connections on port 9000+ to transfer JSON metadata and binary file chunks.

## 📦 Installation

**Prerequisites:**
* [Go](https://go.dev/dl/) (version 1.18 or higher)

```bash
# 1. Clone the repository
git clone [https://github.com/HarshDDalwadi/FlashSync.git](https://github.com/HarshDDalwadi/FlashSync.git)
cd flashsync

# 2. Download dependencies
go mod tidy