package transport

import (
	"bytes"
	"io"
)

//TTranport represnts the lowest level of the Thrift stack
// It is responsible for raw byte tranversal.

type TTransport interface {
	io.Reader
	io.Writer
	Bytes() []byte // useful for inspecting the raw memroy dump during debugging
}

// MemoryTransport is a simple implementation of TTransport that uses an in-memory buffer to store data. It is useful for testing and debugging purposes.
type MemoryTransport struct {
	buf *bytes.Buffer
}

// NewMemoryTransport creates a new MemoryTransport instance.
func NewMemoryTransport() *MemoryTransport {
	return &MemoryTransport{
		buf: new(bytes.Buffer),
	}
}

// NewMemoryTransportWithData creates a transport pre-loaded with bytes.
// This is incredibly useful for writing parser tests without needing a network.
func NewMemoryTransportWithData(data []byte) *MemoryTransport {
	return &MemoryTransport{
		buf: bytes.NewBuffer(data),
	}
}

// Read pulls raw bytes out of the transport into a slice
func (m *MemoryTransport) Read(p []byte) (n int, err error) {
	return m.buf.Read(p)
}

// Writes pushes raw bytes into the transport
func (m *MemoryTransport) Write(p []byte) (n int, err error) {
	return m.buf.Write(p)
}

// Bytes returns the raw bytes stored in the transport
func (m *MemoryTransport) Bytes() []byte {
	return m.buf.Bytes()
}
