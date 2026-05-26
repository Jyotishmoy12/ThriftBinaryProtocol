package protocol

import (
	"bytes"
	"testing"
	"thrift-lite/transport"
)

func TestTTypeString(t *testing.T) {
	tests := []struct {
		name     string
		ttype    TType
		expected string
	}{
		{"Stop Type", TypeStop, "STOP"},
		{"String Type", TypeString, "STRING"},
		{"I64 Type", TypeI64, "I64"},
		{"Unknown Type", TType(0xff), "UNKNOWN"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.ttype.String() != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, tt.ttype.String())
			}
		})
	}
}

func TestBinaryProtocol_WriteProductIntegration(t *testing.T) {
	trans := transport.NewMemoryTransport()
	proto := NewBinaryProtocol(trans)

	// Field 1: i32 productId = 256
	proto.WriteFieldBegin(TypeI32, 1)
	proto.WriteI32(256)

	// Field 2: string name = "Cup"
	proto.WriteFieldBegin(TypeString, 2)
	proto.WriteString("Cup")

	// Field 3: bool inStock = true
	proto.WriteFieldBegin(TypeBool, 3)
	proto.WriteBool(true)

	// Stop
	proto.WriteFieldStop()

	// Our mathematically proven 22-byte slice
	expected := []byte{
		0x08, 0x00, 0x01, 0x00, 0x00, 0x01, 0x00,
		0x0b, 0x00, 0x02, 0x00, 0x00, 0x00, 0x03, 0x43, 0x75, 0x70,
		0x02, 0x00, 0x03, 0x01,
		0x00,
	}

	if !bytes.Equal(trans.Bytes(), expected) {
		t.Errorf("Encoding failed!\nExpected: %x\nGot:      %x", expected, trans.Bytes())
	}
}
