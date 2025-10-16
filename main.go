package main

import (
	"fmt"
	"github.com/gorilla/websocket"
	"log"
)

func main() {
	println("Worker Price for Binance")

	var url = "wss://stream.binance.com:9443/ws/btcusdt@trade"
	c, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		log.Fatal("dial:", err)
	}
	defer c.Close()

	fmt.Println("Listening to BTC/USDT trade stream...")

	for {
		_, message, err := c.ReadMessage()
		if err != nil {
			log.Println("read:", err)
			return
		}
		fmt.Printf("Message: %s\n", message)
	}
}
