package headers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHeaderParser(t *testing.T) {
	// Test: Valid single header
	headers := NewHeaders()
	data := []byte("HOst: localhost:42069\r\nFOoFoo: barbar\r\n\r\n")
	n, done, err := headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, 41, n)
	host, _ := headers.Get("host")
	foo, _ := headers.Get("foofoo")
	assert.Equal(t, "localhost:42069", host)
	assert.Equal(t, "barbar", foo)
	assert.True(t, done)

	//Bad header key
	headers = NewHeaders()
	data = []byte("H©st: localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	//Mutiple headers

	headers = NewHeaders()
	data = []byte("Host: localhost:42069\r\nHOst: localhost:3000\r\n\r\n")
	_, done, err = headers.Parse(data)
	require.NoError(t, err)
	host,_ =headers.Get("host")

	assert.Equal(t, "localhost:42069,localhost:3000", host)
	assert.True(t, done)
	// Test: Invalid spacing header
	headers = NewHeaders()
	data = []byte("       Host : localhost:42069       \r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)
}
