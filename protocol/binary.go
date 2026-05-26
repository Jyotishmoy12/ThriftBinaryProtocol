package protocol

import (
	"encoding/binary"
	"thrift-lite/transport"
)

// BinaryProtocol implements the strict byte parsin logic for thrift
type BinaryProtocol struct {
	trans transport.TTransport
}

// NewBinaryProtocol creates a new BinaryProtocol instance with the provided transport.
func NewBinaryProtocol(trans transport.TTransport) *BinaryProtocol {
	return &BinaryProtocol{
		trans: trans,
	}
}

// ReadByte is a helper to pull exactly one byte out of the transport
func (p *BinaryProtocol) ReadByte() (byte, error) {
	buf := make([]byte, 1)
	if _, err := p.trans.Read(buf); err != nil {
		return 0, err
	}
	return buf[0], nil
}

// ReadFieldBegin reads the 1 byte Type and 2 byte field tag.
// This is how the parser knows what data is coming next

func (p *BinaryProtocol) ReadFieldBegin() (TType, int16, error) {
	b, err := p.ReadByte()
	if err != nil {
		return TypeStop, 0, err
	}
	fieldType := TType(b)

	// if we hit a stop byte, there is no field tag to read.
	if fieldType == TypeStop {
		return fieldType, 0, nil
	}

	// Read the 2 byte field tag
	tagBuf := make([]byte, 2)
	if _, err := p.trans.Read(tagBuf); err != nil {
		return fieldType, 0, err
	}
	// Thrift strictly uses BigEndian (Network Byte Order)
	fieldID := int16(binary.BigEndian.Uint16(tagBuf))
	return fieldType, fieldID, nil
}

// ReadI32 reads exactly 4 bytes and converts them into a 32-bit integer.
func (p *BinaryProtocol) ReadI32() (int32, error) {
	buf := make([]byte, 4)
	if _, err := p.trans.Read(buf); err != nil {
		return 0, err
	}
	return int32(binary.BigEndian.Uint32(buf)), nil
}

// ReadString reads a 4-byte length indicator, then reads exactly that many bytes.
func (p *BinaryProtocol) ReadString() (string, error) {
	// 1. Read the length (4 bytes)
	size, err := p.ReadI32()
	if err != nil {
		return "", err
	}

	if size == 0 {
		return "", nil
	}

	// 2. Read the actual string bytes
	buf := make([]byte, size)
	if _, err := p.trans.Read(buf); err != nil {
		return "", err
	}

	return string(buf), nil
}

// ReadBool reads a single byte, 1 for true and 0 for false.
func (p *BinaryProtocol) ReadBool() (bool, error) {
	b, err := p.ReadByte()
	if err != nil {
		return false, err
	}
	return b == 1, nil
}

// ReadListBegin reads the element type and the number of elements.
func (p *BinaryProtocol) ReadListBegin() (TType, int32, error) {
	b, err := p.ReadByte()
	if err != nil {
		return TypeStop, 0, err
	}
	elemType := TType(b)

	size, err := p.ReadI32()
	if err != nil {
		return TypeStop, 0, err
	}

	return elemType, size, nil
}

// WriteByte pushes a single byte into the transport
func (p *BinaryProtocol) WriteByte(b byte) error {
	_, err := p.trans.Write([]byte{b})
	return err
}

// WriteFieldBegin pushes the Type indicator and the 2-byte Field Tag.
func (p *BinaryProtocol) WriteFieldBegin(fieldType TType, fieldID int16) error {
	if err := p.WriteByte(byte(fieldType)); err != nil {
		return err
	}

	buf := make([]byte, 2)
	binary.BigEndian.PutUint16(buf, uint16(fieldID))
	_, err := p.trans.Write(buf)
	return err
}

// WriteFieldStop pushes the STOP byte (0x00) indicating the struct is finished.
func (p *BinaryProtocol) WriteFieldStop() error {
	return p.WriteByte(byte(TypeStop))
}

// WriteI32 pushes a 4-byte 32-bit integer in Network Byte Order (Big Endian).
func (p *BinaryProtocol) WriteI32(value int32) error {
	buf := make([]byte, 4)
	binary.BigEndian.PutUint32(buf, uint32(value))
	_, err := p.trans.Write(buf)
	return err
}

// WriteString pushes a 4-byte length indicator followed by the raw string bytes.
func (p *BinaryProtocol) WriteString(value string) error {
	// 1. Write the length
	if err := p.WriteI32(int32(len(value))); err != nil {
		return err
	}
	// 2. Write the UTF-8 bytes
	_, err := p.trans.Write([]byte(value))
	return err
}

// WriteBool pushes a single byte: 0x01 for true, 0x00 for false.
func (p *BinaryProtocol) WriteBool(value bool) error {
	if value {
		return p.WriteByte(1)
	}
	return p.WriteByte(0)
}
