package main

import (
	"crypto/sha512"
	"encoding/hex"
	"flag"
	"fmt"
	"math/rand"
	"time"
)

type Token struct {
	Data     string
	Hash     string
	TTL      int
	SenderID int
}

func getHash(id int) string {
	h := sha512.New384()
	h.Write([]byte(fmt.Sprintf("%d", id)))
	return hex.EncodeToString(h.Sum(nil))
}

func node(id int, in <-chan Token, out chan<- Token, totalNodes int) {
	myHash := getHash(id)
	fmt.Printf("Node %d started. Hash: %s...\n", id, myHash[:8])

	for token := range in {
		time.Sleep(time.Millisecond * 200) // Имитация обработки

		token.TTL--
		if token.TTL <= 0 {
			fmt.Printf("Node %d: Drop packet from %d (TTL expired)\n", id, token.SenderID)
			continue
		}

		if token.Hash == myHash {
			fmt.Printf("Node %d: RECEIVED msg from %d: %s\n", id, token.SenderID, token.Data)

			// Отправляем новое сообщение
			newToken := createToken(id, totalNodes)
			fmt.Printf("Node %d: Sending new msg to %s...\n", id, newToken.Hash[:8])
			out <- newToken
		} else {
			fmt.Printf("Node %d: Passing msg from %d (TTL: %d)\n", id, token.SenderID, token.TTL)
			out <- token
		}
	}
}

func createToken(senderID, numNodes int) Token {
	destID := rand.Intn(numNodes) + 1
	
	// Чтобы не слать самому себе
	for destID == senderID {
		destID = rand.Intn(numNodes) + 1
	}

	return Token{
		Data:     fmt.Sprintf("Hello from %d", senderID),
		Hash:     getHash(destID),
		TTL:      numNodes * 2,
		SenderID: senderID,
	}
}

func main() {
	nodesCount := flag.Int("n", 5, "Nodes count")
	flag.Parse()

	if *nodesCount < 2 {
		fmt.Println("Need at least 2 nodes")
		return
	}

	rand.Seed(time.Now().UnixNano())

	channels := make([]chan Token, *nodesCount)
	for i := range channels {
		channels[i] = make(chan Token, 1)
	}

	for i := 0; i < *nodesCount; i++ {
		curr := i
		next := (i + 1) % *nodesCount
		go node(i+1, channels[curr], channels[next], *nodesCount)
	}

	// Инициализация
	time.Sleep(time.Second)

	startToken := Token{
		Data:     "Init packet",
		Hash:     getHash(rand.Intn(*nodesCount) + 1),
		TTL:      *nodesCount * 3,
		SenderID: 0,
	}

	fmt.Println("--- Start ---")
	channels[0] <- startToken

	select {}
}
