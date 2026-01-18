package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	udpAddress, err := net.ResolveUDPAddr("udp", "localhost:42069")
	if err != nil {
		log.Printf("resolving error: %s", err.Error())
		return
	}

	connection, err := net.DialUDP("udp", nil, udpAddress)
	if err != nil {
		log.Printf("dialing error: %s", err.Error())
		return
	}
	defer connection.Close()

	reader := bufio.NewReader(os.Stdin)
	var line string

	for {
		fmt.Print("> ")

		line, err = reader.ReadString('\n')

		if err != nil {
			log.Printf("reading error: %s", err.Error())
		}

		_, err = connection.Write([]byte(line))
		if err != nil {
			log.Printf("writing error: %s", err.Error())
		}
		fmt.Println(line)
	}
}
