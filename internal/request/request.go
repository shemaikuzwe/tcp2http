package request

import (
	"bytes"
	"errors"
	"io"
)

type parserState string

const (
	stateInit  parserState = "init"
	stateDone  parserState = "done"
	stateError parserState = "error"
)

type Request struct {
	RequestLine RequestLine
	state       parserState
	// Headers     map[string]string
	// body        []byte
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

func newRequest() *Request {
	return &Request{
		state: stateInit,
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

func (r *Request) parse(data []byte) (int, error) {
	read := 0
outer:
	for {
		switch r.state {
		case stateInit:
			rl, n, err := parseRequestLine(data[read:])
			if err != nil {
				r.state = stateError
				return 0, err
			}
			if n == 0 {
				break outer
			}
			r.RequestLine = *rl
			read += n
			r.state = stateDone
		case stateDone:
			break outer
		}
	}
	return read, nil
}

func (r *Request) done() bool {
	return r.state == stateDone || r.state == stateError
}
