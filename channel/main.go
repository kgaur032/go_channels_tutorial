package main

import (
	"fmt"
)

// achieving synchronization using channels

func task(done chan bool) {
	fmt.Println("processing...")
	defer  func(){
		done<-true
	}()
}

func main() {
	done :=make(chan bool)

	go task(done)

	fmt.Println("processing completed",<-done)
}

