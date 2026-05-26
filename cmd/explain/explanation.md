# Thrift BinaryProtocol Encoding Example

This document explains how Apache Thrift's BinaryProtocol encodes a simple
`Product` record into bytes, and how a parser reads those bytes back into a
structured object.

## Schema

Here is a simple `.thrift` schema:

```thrift
struct Product {
  1: i32 productId,
  2: string name,
  3: bool inStock
}
```

Assume we want to encode this product:

```text
productId: 256
name: "Cup"
inStock: true
```

Using Thrift BinaryProtocol, this record is encoded into 22 bytes:

```text
08 00 01 00 00 01 00 0b 00 02 00 00 00 03 43 75 70 02 00 03 01 00
```

BinaryProtocol reads the stream from left to right. Each struct field is encoded
as:

```text
field type + field id + field value
```

After the last field, Thrift writes a `STOP` byte (`00`) to mark the end of the
struct.

## Byte-By-Byte Breakdown

### Field 1: `productId = 256`

```text
08 00 01 00 00 01 00
```

`08` is the Thrift type identifier for `i32`.

`00 01` is the field id. It means this value belongs to field `1` in the schema,
which is `productId`.

`00 00 01 00` is the actual `i32` value. BinaryProtocol stores integers in
big-endian byte order, so this byte sequence represents decimal `256`.

There is no length prefix for an `i32`. The parser already knows that an `i32`
is always exactly 4 bytes.

### Field 2: `name = "Cup"`

```text
0b 00 02 00 00 00 03 43 75 70
```

`0b` is the Thrift type identifier for `string`.

`00 02` is the field id. It points to field `2` in the schema, which is `name`.

`00 00 00 03` is the string length. It tells the parser to read the next 3 bytes.

`43 75 70` is the UTF-8 representation of `Cup`.

Unlike fixed-size types such as `i32` and `bool`, a string can have different
lengths. That is why BinaryProtocol writes the length before the string bytes.

### Field 3: `inStock = true`

```text
02 00 03 01
```

`02` is the Thrift type identifier for `bool`.

`00 03` is the field id. It points to field `3` in the schema, which is
`inStock`.

`01` is the boolean value. In BinaryProtocol, `01` means `true` and `00` means
`false`.

A boolean does not need a length prefix because it is always exactly 1 byte.

### End Of Struct

```text
00
```

`00` is the Thrift `STOP` marker. When the parser sees this byte where it expects
the next field type, it knows the struct has ended.

## Type Identifiers

Thrift type identifiers are fixed constants defined by the protocol. They are
not chosen by the application developer.

Common BinaryProtocol type identifiers include:

- `00`: `STOP`
- `02`: `bool`
- `08`: `i32`
- `0a`: `i64`
- `0b`: `string`
- `0f`: `list`

Because these values are part of the protocol, a Thrift parser written in any
language can understand them consistently. For example, when the parser sees
`0b`, it knows the next value is a string.

## Field IDs

Field IDs are different from type identifiers. They are assigned by the developer
in the `.thrift` schema:

```thrift
struct Product {
  1: i32 productId,
  2: string name,
  3: bool inStock
}
```

The numbers `1`, `2`, and `3` are field IDs. BinaryProtocol stores each field ID
as a 2-byte integer:

```text
field 1 -> 00 01
field 2 -> 00 02
field 3 -> 00 03
```

Thrift does not encode the field names `productId`, `name`, or `inStock` in the
binary stream. Instead, it stores only the field IDs. During decoding, the schema
maps those IDs back to the correct field names.

## Putting It Together

When the parser sees:

```text
0b 00 02
```

it interprets the bytes as:

- `0b`: the next value is a `string`
- `00 02`: the value belongs to field id `2`

The schema then tells the parser that field id `2` is the `name` field, so the
following string value is assigned to `Product.name`.
