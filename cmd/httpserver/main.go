package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/shemaIkuzwe/internal/request"
	"github.com/shemaIkuzwe/internal/response"
	"github.com/shemaIkuzwe/internal/server"
)

const port = 42069

func main() {
	res400 := []byte(`<html>
  <head>
    <title>400 Bad Request</title>
  </head>
  <body>
    <h1>Bad Request</h1>
    <p>Your request honestly kinda sucked.</p>
  </body>
</html>`)
	res500 := []byte(`<html>
  <head>
    <title>500 Internal Server Error</title>
  </head>
  <body>
    <h1>Internal Server Error</h1>
    <p>Okay,you know what? this one is on me.</p>
  </body>
</html>`)
	res200 := []byte(`<html>
  <head>
    <title>200 OK</title>
  </head>
  <body>
    <h1>Success!</h1>
    <p>Your request was a banger.</p>
  </body>
</html>`)

	server, err := server.Serve(port, func(w *response.Writer, req *request.Request) {
		h := response.GetDefaultHeaders(0)
		body := res200
		status := response.StatusOk
		switch req.RequestLine.RequestTarget {
		case "/yourproblem":
			body = res400
			status = response.StatusBadRequest

		case "/myproblem":
			body = res500
			status = response.StatusInternalServerError
		}
		h.Replace("content-length", fmt.Sprintf("%d", len(body)))
		h.Replace("content-type", "text/html")
		// TODO: use one fxn
		w.WriteStatusLine(status)
		w.WriteHeader(h)
		w.WriteBody(body)
	}) 
	if err != nil {
		log.Fatal("Error starting server:", err)
	}
	defer server.Close()

	log.Println("Server started on port", port)
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server stopped")
}
