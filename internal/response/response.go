package response

import (
	"fmt"
	"io"

	"github.com/shemaIkuzwe/internal/headers"
	"github.com/shemaIkuzwe/internal/request"
)

type Response struct {
}
type Writer struct {
	Writer io.Writer
}

type StatusCode int

const (
	StatusOk                  StatusCode = 200
	StatusBadRequest          StatusCode = 400
	StatusInternalServerError StatusCode = 500
)

type HandlerError struct {
	StatusCode StatusCode
	Message    string
}
type Handler func(w *Writer, req *request.Request)

func GetDefaultHeaders(contentLen int) *headers.Headers {
	h := headers.NewHeaders()
	h.Set("Content-Length", fmt.Sprint(contentLen))
	h.Set("Connection", "Close")
	h.Set("Content-Type", "text/plain")
	return h
}

func NewWriter(writer io.Writer) *Writer {
	return &Writer{Writer: writer}
}
func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	var err error
	statusLine := []byte{}
	switch statusCode {
	case StatusOk:
		statusLine = []byte("HTTP/1.1 200 OK\r\n")
	case StatusBadRequest:
		statusLine = []byte("HTTP/1.1 400 Bad Request\r\n")
	case StatusInternalServerError:
		statusLine = []byte("HTTP/1.1 500 Internal Server Error\r\n")
		// default:
		// 	err = fmt.Errorf("unrecognized status code: %d", statusCode)
	}
	_, err = w.Writer.Write(statusLine)
	return err
}
func (w *Writer) WriteHeader(h *headers.Headers) error {
	var err error
	b := []byte{}
	h.ForEach(func(n, v string) {
		b = fmt.Appendf(b, "%s: %s\r\n", n, v)
	})
	b = fmt.Appendf(b, "\r\n")
	_, err = w.Writer.Write(b)
	return err
}
func (w *Writer) WriteBody(p []byte) error {
	_, err := w.Writer.Write(p)
	return err
}

func (w *Writer) Send(StatusCode StatusCode, headers *headers.Headers, body []byte) {
	w.WriteStatusLine(StatusCode)
	w.WriteHeader(headers)
	w.WriteBody(body)
}
