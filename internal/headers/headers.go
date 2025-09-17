package headers

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
)

type Headers struct {
	Headers map[string]string
}

var rn = []byte("\r\n")

func NewHeaders() *Headers {
	return &Headers{
		map[string]string{},
	}
}
func (h *Headers) Get(name string) (string, bool) {
	v, ok := h.Headers[strings.ToLower(name)]
	return v, ok
}

func (h *Headers) ForEach(cb func(n, v string)) {
	for n, v := range h.Headers {
		cb(n, v)
	}
}
func (h *Headers) Replace(name string, value string) {
	key := strings.ToLower(name)
	h.Headers[key] = value
}	
func (h *Headers) Delete(name string) {
	key := strings.ToLower(name)
	delete(h.Headers, key)

}
func (h *Headers) Set(name string, value string) {
	key := strings.ToLower(name)
	if v, ok := h.Headers[key]; ok {
		h.Headers[key] = fmt.Sprintf("%s,%s", v, value)
	} else {
		h.Headers[key] = value
	}

}

func isValidToken(str string) bool {
	for _, s := range str {
		found := false
		if s >= 'a' && s <= 'z' || s >= '0' && s <= '9' || s >= 'A' && s <= 'Z' {
			found = true
		}
		switch s {
		case '!', '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~':
			found = true
		}
		if !found {
			return false
		}
	}
	return true

}
func parseHeader(fieldLine []byte) (string, string, error) {
	parts := bytes.SplitN(fieldLine, []byte(":"), 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("malformed header")
	}
	key := parts[0]
	val := bytes.TrimSpace(parts[1])
	if bytes.HasSuffix(key, []byte(" ")) {
		return "", "", fmt.Errorf("malformed key")
	}
	return string(key), string(val), nil
}
func (h Headers) Parse(data []byte) (int, bool, error) {
	read := 0
	done := false
	for {
		idx := bytes.Index(data[read:], rn)
		if idx == -1 {
			break
		}
		if idx == 0 {
			read += len(rn)
			done = true
			break
		}
		key, val, err := parseHeader(data[read : read+idx])
		if err != nil {
			return 0, false, err
		}
		if !isValidToken(key) {
			return 0, false, errors.New("invalid fieldName (header key)")
		}
		read += idx + len(rn)
		h.Set(key, val)
	}
	return read, done, nil
}
