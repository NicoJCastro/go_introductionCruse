package main

import (
	"fmt"
	"time"
)

func main() {
	go myProcess("A")
	go myProcess("B")

	time.Sleep(3 * time.Second)

	myFirstChannel := make(chan string)

	go myProcessFisrtChannel("C", myFirstChannel)

	result := <-myFirstChannel
	fmt.Println("result:", result)

	//cerrar los canales
	close(myFirstChannel)

	fmt.Println("main end")
}

func myProcessFisrtChannel(p string, c chan string) {
	i := 0

	for i < 15 {
		time.Sleep(150 * time.Millisecond)
		i++
		fmt.Printf("process: %s - num: %d\n", p, i)
	}
	c <- "Process " + p + " finalizado"
}

func myProcess(p string) {
	i := 0

	for i < 15 {
		time.Sleep(150 * time.Millisecond)
		i++
		fmt.Printf("process: %s - num: %d\n", p, i)
	}
}
