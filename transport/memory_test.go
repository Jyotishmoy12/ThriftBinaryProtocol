package transport

import (
	"bytes"
	"testing"
)

func TestMemoryTransport(t *testing.T) {
	t.Run("Write and Read Simulation", func(t *testing.T) {
		trans := NewMemoryTransport()

		// Let's simulate writing the start of a Thrift string field:
		// Type: 0x0b (String), Tag: 0x00 0x01
		simulatedNetworkPayload := []byte{0x0b, 0x00, 0x01}

		// 1. Write bytes into the transport (Simulating a sender)
		n, err := trans.Write(simulatedNetworkPayload)
		if err != nil {
			t.Fatalf("unexpected error on Write: %v", err)
		}
		if n != 3 {
			t.Errorf("expected to write 3 bytes, actually wrote %d", n)
		}

		// 2. Read bytes out of the transport (Simulating our parser)
		readBuf := make([]byte, 3)
		n, err = trans.Read(readBuf)
		if err != nil {
			t.Fatalf("unexpected error on Read: %v", err)
		}

		// Verify the payload arrived intact
		if !bytes.Equal(readBuf, simulatedNetworkPayload) {
			t.Errorf("Data corruption: expected %x, got %x", simulatedNetworkPayload, readBuf)
		}
	})

	t.Run("Initialize With Pre-existing Data", func(t *testing.T) {
		payload := []byte{0xff, 0xaa}
		trans := NewMemoryTransportWithData(payload)

		if !bytes.Equal(trans.Bytes(), payload) {
			t.Errorf("expected transport buffer to contain %x, but got %x", payload, trans.Bytes())
		}
	})
}
