package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"thrift-lite/protocol"
	"thrift-lite/transport"
)

// Product represents our native Go/JSON data structure.
type Product struct {
	ProductId int32  `json:"productId"`
	Name      string `json:"name"`
	InStock   bool   `json:"inStock"`
}

func main() {
	// 1. Read the Human-Readable JSON file
	jsonFile, err := os.ReadFile("input.json")
	if err != nil {
		log.Fatalf("Failed to read input.json: %v", err)
	}

	var product Product
	if err := json.Unmarshal(jsonFile, &product); err != nil {
		log.Fatalf("Failed to parse JSON: %v", err)
	}

	// 2. Initialize the Transport and Protocol
	trans := transport.NewMemoryTransport()
	proto := protocol.NewBinaryProtocol(trans)
	var report bytes.Buffer

	report.WriteString("# Thrift Binary Encoding Report\n\n")
	report.WriteString("This report details how the native JSON data was serialized into Thrift Binary Protocol.\n\n")
	report.WriteString("## Input Data\n```json\n")
	report.Write(jsonFile)
	report.WriteString("\n```\n\n")
	report.WriteString("## Serialization Trace\n\n")

	// 3. ENCODE: Translate Go Struct -> Thrift Binary

	// Field 1: Product ID
	proto.WriteFieldBegin(protocol.TypeI32, 1)
	proto.WriteI32(product.ProductId)
	report.WriteString(fmt.Sprintf("- **Field 1 (I32)**: Wrote Tag `1`, Type `0x08`, Value `%d`.\n", product.ProductId))

	// Field 2: Name
	proto.WriteFieldBegin(protocol.TypeString, 2)
	proto.WriteString(product.Name)
	report.WriteString(fmt.Sprintf("- **Field 2 (STRING)**: Wrote Tag `2`, Type `0x0b`, Length `%d`, Value `\"%s\"`.\n", len(product.Name), product.Name))

	// Field 3: In Stock
	proto.WriteFieldBegin(protocol.TypeBool, 3)
	proto.WriteBool(product.InStock)
	report.WriteString(fmt.Sprintf("- **Field 3 (BOOL)**: Wrote Tag `3`, Type `0x02`, Value `%v`.\n", product.InStock))

	// Stop Byte
	proto.WriteFieldStop()
	report.WriteString("- **End of Struct**: Wrote Stop Byte `0x00`.\n\n")

	// 4. Extract the raw bytes that were just generated
	encodedBytes := trans.Bytes()

	report.WriteString("## Final Binary Payload\n")
	report.WriteString(fmt.Sprintf("Total Size: **%d bytes**\n\n", len(encodedBytes)))
	report.WriteString("```hex\n")
	for i, b := range encodedBytes {
		report.WriteString(fmt.Sprintf("%02x ", b))
		if (i+1)%8 == 0 { // formatting it nicely into columns
			report.WriteString("\n")
		}
	}
	report.WriteString("\n```\n")

	// 5. Dump the report to Markdown
	err = os.WriteFile("explanation.md", report.Bytes(), 0644)
	if err != nil {
		log.Fatalf("Failed to write explanation.md: %v", err)
	}

	fmt.Printf("Successfully encoded %d bytes! Check explanation.md for the dump.\n", len(encodedBytes))
}
