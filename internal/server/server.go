package server

import (
	"fmt"
	"io"
	"net"

	"github.com/shemaIkuzwe/internal/request"
	"github.com/shemaIkuzwe/internal/response"
)

type Server struct {
	closed  bool
	handler response.Handler
}

func (s *Server) runConnection(conn io.ReadWriteCloser) {
	defer conn.Close()
	resWriter := response.NewWriter(conn)
	r, err := request.RequestFromReader(conn)
	if err != nil {
		resWriter.WriteStatusLine(response.StatusBadRequest)
		resWriter.WriteHeader(response.GetDefaultHeaders(0))
		return
	}
	s.handler(resWriter, r)
}

func (s *Server) runServer(listener net.Listener) {
	for {
		conn, err := listener.Accept()
		if s.closed {
			return
		}
		if err != nil {
			return
		}
		go s.runConnection(conn)
	}

}

func Serve(port uint16, handler response.Handler) (*Server, error) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, err
	}
	server := &Server{closed: false, handler: handler}
	go server.runServer(listener)
	return server, err
}

func (s *Server) Close() error {
	s.closed = true
	return nil
}
