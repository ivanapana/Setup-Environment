package main

import (
	"fmt"
	"time"
)

func sayHello( ch chan string) {
	fmt.Println(<-ch)
}

func main() {

	channel1 :=make(chan string)
	channel2 :=make(chan string)
	//go sayHello(channel)
	go sayHello2(channel1, channel2)
	channel1 <- "Gouroutine 1"
	time.Sleep(2 * time.Second)
	channel2 <- "Gouroutine 2"
	time.Sleep(2 * time.Second)
	fmt.Println("Main")
	time.Sleep (1 * time.Second)
}

func sayHello2 (ch1 chan string, ch2 chan string) {
	for {
		select {
		case msg1 := <-ch1:
			fmt.Println(msg1)
		case msg2 := <-ch2:
			fmt.Println(msg2)
		}
	}
}