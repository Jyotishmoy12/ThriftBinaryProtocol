# thrift-lite

`thrift-lite` is a small educational Go project that demonstrates how a subset
of Apache Thrift's BinaryProtocol works at the byte level.

The project focuses on the mechanics behind encoding and decoding simple Thrift
values: field type identifiers, field IDs, big-endian integers, length-prefixed
strings, booleans, and the `STOP` marker used to end a struct.

## What This Project Contains

- `protocol`: a minimal BinaryProtocol implementation.
- `transport`: an in-memory transport used by the protocol and tests.
- `cmd/explain`: a demo command that encodes a JSON `Product` into Thrift-like
  binary bytes and writes a Markdown explanation.
- `cmd/explain/explanation.md`: a byte-by-byte walkthrough of the sample
  `Product` payload.

For a deeper look at the implementation, see the
[technical README](TECHNICAL_README.md).

## Supported Protocol Features

This project intentionally implements only a small subset of Thrift
BinaryProtocol:

- `STOP`
- `bool`
- `i32`
- `i64` type identifier
- `string`
- `list` type identifier and list header reading
- field headers using `type + field id`
- big-endian numeric encoding
- in-memory byte transport

It is not a complete replacement for Apache Thrift. It is a learning project for
understanding how BinaryProtocol represents data on the wire.

## Project Flow

```mermaid
flowchart LR
    JSON["cmd/explain/input.json"] --> GoStruct["Go Product struct"]
    GoStruct --> Protocol["protocol.BinaryProtocol"]
    Protocol --> Transport["transport.MemoryTransport"]
    Transport --> Bytes["Binary payload"]
    Bytes --> Report["cmd/explain/explanation.md"]
```

## Quick Start

Run the test suite:

```bash
go test ./...
```

Run the explanation demo:

```bash
cd cmd/explain
go run .
```

The demo reads:

```text
cmd/explain/input.json
```

and writes:

```text
cmd/explain/explanation.md
```

## Example Payload

The sample product is:

```json
{
  "productId": 256,
  "name": "Cup",
  "inStock": true
}
```

The encoded BinaryProtocol payload is:

```text
08 00 01 00 00 01 00 0b 00 02 00 00 00 03 43 75 70 02 00 03 01 00
```

At a high level, the payload is:

```text
field 1 header + i32 value
field 2 header + string length + string bytes
field 3 header + bool value
STOP
```

## Repository Layout

```text
.
|-- cmd/
|   `-- explain/
|       |-- input.json
|       |-- main.go
|       `-- explanation.md
|-- protocol/
|   |-- binary.go
|   |-- binary_test.go
|   |-- types.go
|   `-- types_test.go
|-- transport/
|   |-- memory.go
|   `-- memory_test.go
|-- go.mod
|-- README.md
`-- TECHNICAL_README.md
```

## Documentation

- [Technical README](TECHNICAL_README.md)
- [Product encoding explanation](cmd/explain/explanation.md)
