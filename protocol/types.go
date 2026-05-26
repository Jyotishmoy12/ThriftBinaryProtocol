package protocol

// TType represents a Thrift data type indicator.

type TType byte

const (
	TypeStop   TType = 0x00 // Indicates the end of a struct or field list.
	TypeBool   TType = 0x02 // Boolean type.
	TypeI32    TType = 0x08 // 32-bit integer type.
	TypeI64    TType = 0x0a // 64-bit integer type.
	TypeString TType = 0x0b // String type.
	TypeList   TType = 0x0f // List type, representing a collection of elements of the same type.
)

// String makes debugging easier by printing the human-readable type
// instead of a raw integer when we dump the hex stream.
func (t TType) String() string {
	switch t {
	case TypeStop:
		return "STOP"
	case TypeBool:
		return "BOOL"
	case TypeI32:
		return "I32"
	case TypeI64:
		return "I64"
	case TypeString:
		return "STRING"
	case TypeList:
		return "LIST"
	default:
		return "UNKNOWN"
	}
}
