package main

import (
	"fmt"
	"httpclient/internal/request"
	"log"
	"net"
)

func main() {
	listener, err := net.Listen("tcp", ":42069")
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	defer listener.Close()

	for {
		connection, err := listener.Accept()
		if err != nil {
			log.Fatal(err.Error())
			return
		}

		log.Println("Connection accepted")
		r, err := request.RequestFromReader(connection)
		if err != nil {
			log.Fatal(err.Error())
			return
		}

		fmt.Println("Request line:")
		fmt.Printf("- Method: %s\n", r.RequestLine.Method)
		fmt.Printf("- Target: %s\n", r.RequestLine.RequestTarget)
		fmt.Printf("- Version: %s\n", r.RequestLine.HttpVersion)
		fmt.Println("Header lines:")
		fmt.Print(r.Headers.ToString())
		fmt.Println("Body:")
		fmt.Println(string(r.Body))
	}
}
