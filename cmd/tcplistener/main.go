package main

import (
	"fmt"
	"log"
	"net"

	"github.com/shemaIkuzwe/internal/request"
)

func main() {
	listener, err := net.Listen("tcp", ":42069")
	if err != nil {
		log.Fatal("unable to implement tcp conn")
	}
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal("unable to implement tcp conn")
		}
		r, err := request.RequestFromReader(conn)
		if err != nil {
			log.Fatal("error with the request")
		}
		fmt.Printf("Request Line:\n")
		fmt.Printf("- Method: %s\n", r.RequestLine.Method)
		fmt.Printf("- Target: %s\n", r.RequestLine.RequestTarget)
		fmt.Printf("- Version: %s\n", r.RequestLine.HttpVersion)
		fmt.Printf("Headers:\n")
		r.Headers.ForEach(func(n, v string) {
			fmt.Printf("- %s: %s\n",n,v)
		})
		fmt.Println("Body:")
		fmt.Println(r.Body)
	}

}
