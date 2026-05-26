# Technical README

This document explains how the project is structured internally and how its
minimal BinaryProtocol implementation maps Go values to bytes.

## Architecture

The implementation follows the same high-level layering used by Thrift:

```mermaid
flowchart TD
    App["Application or demo command"] --> Protocol["protocol.BinaryProtocol"]
    Protocol --> Transport["transport.TTransport"]
    Transport --> Buffer["In-memory byte buffer"]

    Protocol --> Types["protocol.TType constants"]
```

The layers are:

- `cmd/explain`: application code that knows about the `Product` fields.
- `protocol`: BinaryProtocol read and write helpers.
- `transport`: raw byte movement through an `io.Reader` and `io.Writer`.

The protocol layer does not know about `Product`. It only knows how to read and
write primitive BinaryProtocol pieces such as field headers, `i32`, `string`,
and `bool`.

## Transport Layer

The transport layer is defined by `transport.TTransport`:

```go
type TTransport interface {
    io.Reader
    io.Writer
    Bytes() []byte
}
```

`MemoryTransport` implements this interface with a `bytes.Buffer`. This makes it
easy to test encoding and decoding without a network socket or file.

```mermaid
sequenceDiagram
    participant Protocol
    participant Transport as MemoryTransport
    participant Buffer as bytes.Buffer

    Protocol->>Transport: Write([]byte)
    Transport->>Buffer: append bytes
    Protocol->>Transport: Read([]byte)
    Transport->>Buffer: consume bytes
    Protocol->>Transport: Bytes()
    Transport-->>Protocol: current raw bytes
```

## Protocol Type IDs

Thrift BinaryProtocol identifies each value with a 1-byte type ID. This project
defines the supported IDs in `protocol/types.go`.

```text
00 -> STOP
02 -> BOOL
08 -> I32
0a -> I64
0b -> STRING
0f -> LIST
```

These values are protocol constants. They are not field numbers and they are not
chosen by the application.

## Field Encoding

Each field in a struct is encoded as:

```text
1-byte field type + 2-byte field id + field value
```

For example:

```text
0b 00 02 ...
```

means:

```text
0b    -> the field value is a string
00 02 -> this is field id 2
...   -> the encoded string value follows
```

Field IDs come from the `.thrift` schema. For this sample schema:

```thrift
struct Product {
  1: i32 productId,
  2: string name,
  3: bool inStock
}
```

the field IDs are:

```text
productId -> 1 -> 00 01
name      -> 2 -> 00 02
inStock   -> 3 -> 00 03
```

Field IDs are encoded as 2-byte big-endian integers.

## Product Encoding Layout

The sample input is:

```json
{
  "productId": 256,
  "name": "Cup",
  "inStock": true
}
```

The complete encoded payload is:

```text
08 00 01 00 00 01 00 0b 00 02 00 00 00 03 43 75 70 02 00 03 01 00
```

The byte layout is:

```mermaid
flowchart LR
    A["08<br/>i32 type"] --> B["00 01<br/>field 1"]
    B --> C["00 00 01 00<br/>256"]
    C --> D["0b<br/>string type"]
    D --> E["00 02<br/>field 2"]
    E --> F["00 00 00 03<br/>length 3"]
    F --> G["43 75 70<br/>Cup"]
    G --> H["02<br/>bool type"]
    H --> I["00 03<br/>field 3"]
    I --> J["01<br/>true"]
    J --> K["00<br/>STOP"]
```

The same layout as plain text:

```text
08          field type: i32
00 01       field id: 1
00 00 01 00 value: 256

0b          field type: string
00 02       field id: 2
00 00 00 03 string length: 3
43 75 70    string bytes: Cup

02          field type: bool
00 03       field id: 3
01          value: true

00          STOP
```

## Encoding Flow

`cmd/explain/main.go` encodes a `Product` by explicitly writing each field:

```mermaid
sequenceDiagram
    participant Demo as cmd/explain
    participant Protocol as BinaryProtocol
    participant Transport as MemoryTransport

    Demo->>Protocol: WriteFieldBegin(TypeI32, 1)
    Demo->>Protocol: WriteI32(256)
    Protocol->>Transport: write 08 00 01 00 00 01 00

    Demo->>Protocol: WriteFieldBegin(TypeString, 2)
    Demo->>Protocol: WriteString("Cup")
    Protocol->>Transport: write 0b 00 02 00 00 00 03 43 75 70

    Demo->>Protocol: WriteFieldBegin(TypeBool, 3)
    Demo->>Protocol: WriteBool(true)
    Protocol->>Transport: write 02 00 03 01

    Demo->>Protocol: WriteFieldStop()
    Protocol->>Transport: write 00
```

## Decoding Flow

The decoder reads fields in a loop:

```mermaid
flowchart TD
    Start["ReadFieldBegin"] --> StopCheck{"field type == STOP?"}
    StopCheck -->|yes| Done["Struct is complete"]
    StopCheck -->|no| FieldID{"field id"}
    FieldID -->|1| ReadI32["ReadI32"]
    FieldID -->|2| ReadString["ReadString"]
    FieldID -->|3| ReadBool["ReadBool"]
    ReadI32 --> Start
    ReadString --> Start
    ReadBool --> Start
```

`ReadFieldBegin` reads:

```text
1 byte  -> field type
2 bytes -> field id, unless the type is STOP
```

If the field type is `STOP`, there is no field id and the struct is complete.

## Primitive Encoding Rules

### `i32`

`i32` values are encoded as exactly 4 bytes in big-endian order.

```text
256 -> 00 00 01 00
```

No length prefix is needed because the size is fixed.

### `string`

Strings are encoded as:

```text
4-byte length + raw UTF-8 bytes
```

For `"Cup"`:

```text
00 00 00 03 43 75 70
```

The length is required because strings are variable-size values.

### `bool`

Booleans are encoded as 1 byte:

```text
01 -> true
00 -> false
```

## Tests

Run all tests with:

```bash
go test ./...
```

The tests cover:

- type ID string formatting
- field header reading
- `i32` reading
- string reading
- product payload encoding
- product payload decoding
- memory transport read and write behavior

## Current Limitations

This implementation is intentionally small. It does not currently implement:

- generated code from `.thrift` files
- full Thrift RPC messages
- complete primitive type coverage
- map or set support
- list writing
- skipping unknown fields
- validation for negative string or list sizes
- transport implementations beyond in-memory buffers

These omissions keep the project focused on the byte-level mechanics of
BinaryProtocol.
