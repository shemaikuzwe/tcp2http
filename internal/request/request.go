package request

import (
	"bytes"
	"errors"
	"io"
    "strconv"

	"github.com/shemaIkuzwe/internal/headers"
)

type parserState string

const (
	stateInit   parserState = "init"
	stateDone   parserState = "done"
	stateBody   parserState = "body"
	stateHeader parserState = "headers"
	stateError  parserState = "error"
)

type Request struct {
	RequestLine RequestLine
	Headers     *headers.Headers
	Body        string
	state       parserState
}
type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

var SEPARATOR = []byte("\r\n")

func parseRequestLine(b []byte) (*RequestLine, int, error) {
	idx := bytes.Index(b, SEPARATOR)
	if idx == -1 {
		return nil, 0, nil
	}
	requestLine := b[:idx]
	read := idx + len(SEPARATOR)

	parts := bytes.Split(requestLine, []byte(" "))
	if len(parts) != 3 {
		return nil, int(read), errors.New("malformed request line")
	}
	httpsParts := bytes.Split(parts[2], []byte("/"))
	if len(httpsParts) != 2 || string(httpsParts[0]) != "HTTP" || string(httpsParts[1]) != "1.1" {
		return nil, read, errors.New("malformed request line")
	}

	rl := &RequestLine{
		Method:        string(parts[0]),
		RequestTarget: string(parts[1]),
		HttpVersion:   string(httpsParts[1]),
	}
	return rl, read, nil

}
func getInt(headers *headers.Headers, name string, defaultValue int) int {
	val, exists := headers.Get(name)
	if !exists {
		return defaultValue
	}
	value, err := strconv.Atoi(val)
	if err != nil {
		return defaultValue
	}
	return value
}

func newRequest() *Request {
	return &Request{
		state:   stateInit,
		Headers: headers.NewHeaders(),
		Body:    "",
	}
}
func RequestFromReader(r io.Reader) (*Request, error) {
	request := newRequest()
	buff := make([]byte, 1024)
	bufIndex := 0
	for !request.done() {
		n, err := r.Read(buff[bufIndex:])
		if err != nil {
			return nil, errors.New("unable to read")
		}
		bufIndex += n
		readN, err := request.parse(buff[:bufIndex])
		if err != nil {
			return nil, errors.New("unable to read")
		}
		copy(buff, buff[readN:bufIndex])
		bufIndex -= readN
	}

	return request, nil
}

func (r *Request) hasBody() bool {
	length := getInt(r.Headers, "content-length", 0)
	return length > 0
}

func (r *Request) parse(data []byte) (int, error) {
	read := 0
outer:
	for {
		currData := data[read:]
		if len(currData) == 0 {
			break outer
		}
		switch r.state {
		case stateInit:
			rl, n, err := parseRequestLine(currData)
			if err != nil {
				r.state = stateError
				return 0, err
			}
			if n == 0 {
				break outer
			}
			r.RequestLine = *rl
			read += n
			r.state = stateHeader

		case stateHeader:
			n, done, err := r.Headers.Parse(currData)
			if err != nil {
				r.state = stateError
				return 0, err
			}
			if n == 0 {
				break outer
			}
			read += n
			if done {
				if r.hasBody() {
					r.state = stateBody

				} else {
					r.state = stateDone
				}
			}
		case stateBody:
			length := getInt(r.Headers, "content-length", 0)
			if length == 0 {
				panic("Chunked not implemented")
			}
			remaining := min(length-len(r.Body), len(currData))
			r.Body += string(currData[:remaining])
			read += remaining
			if len(r.Body) == length {
				r.state = stateDone
			}
			if remaining == 0 && len(r.Body) != length {
              r.state=stateError
			  return  0,errors.New("Your body have shorter content")
			}
		case stateDone:
			break outer

		default:
			panic("Something went wrong")
		}
	}
	return read, nil
}

func (r *Request) done() bool {
	return r.state == stateDone || r.state == stateError
}
