package main

import (
	"crypto/sha256"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/shemaIkuzwe/internal/headers"
	"github.com/shemaIkuzwe/internal/request"
	"github.com/shemaIkuzwe/internal/response"
	"github.com/shemaIkuzwe/internal/server"
)

const port = 42069

func toStr(bytes []byte) string {
	str := ""
	for _, b := range bytes {
		str += fmt.Sprintf("%x", b)
	}
	return str
}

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
		//Mock endpoints
		if req.RequestLine.RequestTarget == "/yourproblem" {

			body = res400
			status = response.StatusBadRequest
		} else if req.RequestLine.RequestTarget == "/myproblem" {
			body = res500
			status = response.StatusInternalServerError
		//serving video	
		} else if req.RequestLine.RequestTarget == "/video" {
			f, err := os.ReadFile("assets/vim.mp4")
			if err != nil {
				body = res500
				status = response.StatusInternalServerError
			} else {
				h.Replace("content-type", "video/mp4")
				h.Replace("content-length", fmt.Sprintf("%d", len(f)))
				w.Send(response.StatusOk, h, f)
				return
			}
			// Transfer encoding
		} else if strings.HasPrefix(req.RequestLine.RequestTarget, "/httpbin/") {
			target := req.RequestLine.RequestTarget
			res, err := http.Get("https://httpbin.org/" + target[len("/httpbin"):])
			if err != nil {
				body = res500
				status = response.StatusInternalServerError
			} else {
				w.WriteStatusLine(response.StatusOk)
				h.Delete("Content-length")
				h.Set("transfer-encoding", "chunked")
				h.Set("content-type", "text/plain")
				h.Set("Trailer", "x-content-sha256")
				h.Set("Trailer", "x-content-length")
				w.WriteHeader(h)

				fullBody := []byte{}
				for {
					data := make([]byte, 32)
					b, err := res.Body.Read(data)
					if err != nil {
						break
					}
					fullBody = append(fullBody, data[:b]...)
					w.WriteBody([]byte(fmt.Sprintf("%x\r\n", b)))
					w.WriteBody(data[:b])
					w.WriteBody([]byte("\r\n"))
				}
				w.WriteBody([]byte("0\r\n"))
				tailers := headers.NewHeaders()
				out := sha256.Sum256(fullBody)
				tailers.Set("x-content-sha256", toStr(out[:]))
				tailers.Set("x-content-length", fmt.Sprintf("%d", len(fullBody)))
				w.WriteHeader(tailers)
				return
			}
		}

		h.Replace("content-length", fmt.Sprintf("%d", len(body)))
		h.Replace("content-type", "text/html")

		w.Send(status, h, body)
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
