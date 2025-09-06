package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net"
)

func getLinesChannel(f io.ReadCloser) <-chan string {
	out := make(chan string)
	go func() {
		defer f.Close()
		defer close(out)

		s := ""
		for {
			data := make([]byte, 8)
			n, err := f.Read(data)
			if err == io.EOF {
				break
			}
			if err != nil {
				break
			}
			currData := data[:n]
			if i := bytes.IndexByte(currData, '\n'); i != -1 {
				s += string(currData[:i])
				currData = currData[i+1:]
				out <- s
				s = ""
			}
			s += string(currData)
		}
	}()
	return out
}
func main() {
	listener, err := net.Listen("tcp",":42069")
	if err != nil {
		log.Fatal("un able to implement tcp conn")
	}
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal("un able to implement tcp conn")
		}
		lines := getLinesChannel(conn)
		for line := range lines {
			fmt.Printf("read: %s\n\n", line)
		}
	}

}
