package protocol

import (
	"testing"
	"thrift-lite/transport"
)

func TestBinaryProtocol_ReadFieldBegin(t *testing.T) {
	// Hex: 0x0b (String), 0x00 0x02 (Tag: 2)
	payload := []byte{0x0b, 0x00, 0x02}

	trans := transport.NewMemoryTransportWithData(payload)
	proto := NewBinaryProtocol(trans)

	fieldType, fieldID, err := proto.ReadFieldBegin()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if fieldType != TypeString {
		t.Errorf("expected TypeString, got %v", fieldType)
	}
	if fieldID != 2 {
		t.Errorf("expected field ID 2, got %d", fieldID)
	}
}

func TestBinaryProtocol_ReadI32(t *testing.T) {
	// Hex for 256: 00 00 01 00 (Big Endian)
	payload := []byte{0x00, 0x00, 0x01, 0x00}

	trans := transport.NewMemoryTransportWithData(payload)
	proto := NewBinaryProtocol(trans)

	val, err := proto.ReadI32()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != 256 {
		t.Errorf("expected 256, got %d", val)
	}
}

func TestBinaryProtocol_ReadString(t *testing.T) {
	// Length 3 (00 00 00 03), then "Cup" (43 75 70)
	payload := []byte{0x00, 0x00, 0x00, 0x03, 0x43, 0x75, 0x70}

	trans := transport.NewMemoryTransportWithData(payload)
	proto := NewBinaryProtocol(trans)

	val, err := proto.ReadString()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != "Cup" {
		t.Errorf("expected 'Cup', got %s", val)
	}
}

func TestBinaryProtocol_DecodeProductIntegration(t *testing.T) {
	// Our exact 22-byte payload for:
	// 1: i32 productId = 256
	// 2: string name = "Cup"
	// 3: bool inStock = true
	payload := []byte{
		// Field 1: i32 (256)
		0x08, 0x00, 0x01, 0x00, 0x00, 0x01, 0x00,
		// Field 2: string ("Cup")
		0x0b, 0x00, 0x02, 0x00, 0x00, 0x00, 0x03, 0x43, 0x75, 0x70,
		// Field 3: bool (true)
		0x02, 0x00, 0x03, 0x01,
		// Stop byte indicating end of struct
		0x00,
	}

	trans := transport.NewMemoryTransportWithData(payload)
	proto := NewBinaryProtocol(trans)

	// Variables to hold our decoded data
	var productId int32
	var name string
	var inStock bool

	// The Server Routing Loop
	for {
		fieldType, fieldID, err := proto.ReadFieldBegin()
		if err != nil {
			t.Fatalf("failed to read field begin: %v", err)
		}

		// If we hit STOP, the struct is fully decoded. Break the loop.
		if fieldType == TypeStop {
			break
		}

		// Route based on the Field Tag
		switch fieldID {
		case 1:
			if fieldType != TypeI32 {
				t.Fatalf("expected TypeI32 for field 1, got %v", fieldType)
			}
			productId, err = proto.ReadI32()
		case 2:
			if fieldType != TypeString {
				t.Fatalf("expected TypeString for field 2, got %v", fieldType)
			}
			name, err = proto.ReadString()
		case 3:
			if fieldType != TypeBool {
				t.Fatalf("expected TypeBool for field 3, got %v", fieldType)
			}
			inStock, err = proto.ReadBool()
		default:
			t.Fatalf("unexpected field ID: %d", fieldID)
		}

		if err != nil {
			t.Fatalf("failed reading data for field %d: %v", fieldID, err)
		}
	}

	// Verify the final decoded state matches our expectations
	if productId != 256 {
		t.Errorf("expected productId 256, got %d", productId)
	}
	if name != "Cup" {
		t.Errorf("expected name 'Cup', got %s", name)
	}
	if inStock != true {
		t.Errorf("expected inStock true, got %v", inStock)
	}
}
