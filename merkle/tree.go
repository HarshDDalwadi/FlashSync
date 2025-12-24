package merkle

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
)

const BlockSize = 1024

type Node struct {
	Left  *Node
	Right *Node
	Hash  string
}

func hashPair(leftHash string, rightHash string) string {
	combined := leftHash + rightHash
	h := sha256.Sum256([]byte(combined))
	return hex.EncodeToString(h[:])
}

func buildMerkleTree(nodes []*Node) *Node {
	if len(nodes) == 0 {
		return nil
	}
	if len(nodes) == 1 {
		return nodes[0]
	}

	var nextLevel []*Node
	for i := 0; i < len(nodes); i += 2 {
		left := nodes[i]
		right := left
		if i+1 < len(nodes) {
			right = nodes[i+1]
		}
		parentHash := hashPair(left.Hash, right.Hash)
		nextLevel = append(nextLevel, &Node{Left: left, Right: right, Hash: parentHash})
	}
	return buildMerkleTree(nextLevel)
}

func NewTreeFromFile(filepath string) (*Node, map[string]int64, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, nil, err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return nil, nil, err
	}
	if info.Size() == 0 {
		return &Node{Hash: "EMPTY"}, make(map[string]int64), nil
	}

	buffer := make([]byte, BlockSize)
	var leaves []*Node
	lookupTable := make(map[string]int64)
	var currentOffset int64 = 0

	for {
		n, err := file.Read(buffer)
		if err != nil && err != io.EOF {
			return nil, nil, err
		}
		if n == 0 {
			break
		}

		chunkData := make([]byte, n)
		copy(chunkData, buffer[:n])

		h := sha256.Sum256(chunkData)
		hash := hex.EncodeToString(h[:])

		leaves = append(leaves, &Node{Hash: hash})
		lookupTable[hash] = currentOffset
		currentOffset += int64(n)
	}

	return buildMerkleTree(leaves), lookupTable, nil
}
