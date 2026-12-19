# Artifact format

This document specifies version 1 of the `feature-engine` artifact.
It is complete: a reader can be written from it without any other source.

An artifact packs one `yaee` datafile and one feature-engine layer stack into a single file, so a consumer reads one file, gets the world with `yaee.Read`, and builds the stack with `fengine.Build`.
The `planet-viewer` server is such a consumer: it decodes one artifact and answers the tile and fact queries of its protocol.
The world bytes are the `yaee` datafile unchanged, gzipped only when the flags say so, so a `yaee` reader can read them without this module.

The repository's commands conventionally name an artifact `artifact.yaee`.
Nothing depends on the name.

## Conventions

- The artifact is a sequence of bytes.
  Offsets and lengths are in bytes.
- Every multi-byte number is **little-endian**.
  There is no padding or alignment anywhere.
- The stack JSON is not compressed.
  The world may be; see "Flags".
- The same inputs always encode to the same bytes.
  The artifact holds no timestamp, host name, or other data that is not part of its contents.

| Type | Width | Encoding |
|------|-------|----------|
| `u32` | 4 | Unsigned integer, little-endian |
| `u64` | 8 | Unsigned integer, little-endian |
| `bytes[n]` | n | n bytes, as they are |

## Structure

An artifact is a 16-byte header, the stack JSON, an 8-byte world length, and the world.

```text
artifact = header stack-json world-length world
header   = magic version flags stack-length
```

Offsets are from the start of the artifact; S is the stack JSON length and W the world length.

| Offset | Width | Type | Field | Meaning |
|--------|-------|------|-------|---------|
| 0 | 4 | `bytes[4]` | magic | The ASCII text `FENG`: hexadecimal `46 45 4e 47` |
| 4 | 4 | `u32` | format version | `1` |
| 8 | 4 | `u32` | flags | Bit 0: the world is gzipped. See "Flags" |
| 12 | 4 | `u32` | stack length | S, the number of bytes of stack JSON. At most 4294967295 |
| 16 | S | `bytes[S]` | stack JSON | A `[]Layer`, as the stack files hold. See "Stack JSON" |
| 16 + S | 8 | `u64` | world length | W, the number of bytes of world data that follow |
| 24 + S | W | `bytes[W]` | world | The `yaee` datafile, gzipped when bit 0 is set |

The artifact is exactly 24 + S + W bytes long.
There is no trailer and no checksum.

### Flags

The flags field is a `u32`. Only bit 0 is defined.

| Bit | Value | Meaning |
|-----|-------|---------|
| 0 | `0x1` | The world bytes are gzipped |
| 1 to 31 | | Reserved |

- Bit 0 clear: the world bytes are the `yaee` datafile exactly as `yaee.Write` wrote it.
- Bit 0 set: the world bytes are that datafile compressed as a gzip stream (RFC 1952).
  A gzipped world is never zero bytes long, because a gzip stream has a header and a trailer.

A writer sets bit 0 to say whether it compressed the world and sets no reserved bit.
`Encode` writes only `0` or `0x1`.
A reader tests bit 0 and ignores the reserved bits: `Decode` accepts an artifact whose reserved bits are set, and they carry no meaning.

### Stack JSON

The stack JSON is JSON text encoded as UTF-8: one JSON array of layer objects, or `null`.
It is the same array a stack file holds, with no byte order mark; whitespace around the value is allowed.

Each element is one layer object:

| Member | JSON type | Required | Meaning |
|--------|-----------|----------|---------|
| `type` | string | no | The registered feature type name, such as `andean_belt` |
| `enabled` | boolean | no | Include the layer when true. An omitted member is false |
| `weight` | number | no | Multiplies the feature's height modifier. An omitted member is 0 |
| `mode` | string | no | `add` or `attenuate`. An omitted member is `add`; `""` is also `add` |
| `seed` | integer | no | Selects the feature's random detail, from 0 to 18446744073709551615 (2^64 − 1) |
| `params` | object | no | The feature's tuning values: member name to number |
| `amplitude_km` | number | no | Scales the feature's output in km, relative to its declared amplitude. An omitted member is 0, which keeps the feature's own |

An empty stack is `null` when the stack is a nil slice and `[]` when it is an empty slice; both mean no layers.
An array element that is `null` decodes to a zero layer, with every member at its zero value.

Rules for the JSON:

- Members the reader does not know are ignored.
- Of two members with the same name, the last is kept.
- A member with the wrong JSON type, or a number that is not representable as the Go type it fills, is an error.
- `seed` can exceed 2^53.
  A parser that reads every number as an IEEE 754 double corrupts such a seed; use a parser that keeps 64-bit integers if the seed matters.

The artifact format carries the stack but does not interpret it.
`Decode` accepts any layer object: an unknown `type`, an unknown `mode`, and unknown `params` are all reported later, if at all, by the feature engine that builds the stack.
`enabled` and the mode rules above are those of `fengine.Build`.

### Writing an artifact

This is what `Encode` does.

1. Encode the stack with Go's `encoding/json`: no whitespace, members in the order `type`, `enabled`, `weight`, `mode`, `seed`, `params`, `amplitude_km`, with `mode` omitted when `""`, `params` omitted when empty or nil, and `amplitude_km` omitted when 0.
   `params` member names are sorted. Each number is written with the fewest digits that give the same value back.
2. If gzipped, compress the world with `compress/gzip` and set bit 0.
3. Write the header, the stack JSON, the world length, and the world.

`Encode` fails when the stack cannot be encoded as JSON, which happens when a weight or a parameter is NaN or an infinity, or when compression fails.

## Reading an artifact

This is what `Decode` does. A reader checks these in this order.

1. If the input is shorter than 16 bytes, or its first four bytes are not `FENG`, it is not an artifact. Stop.
2. Read the format version. If it is not 1, the reader cannot read the artifact. Stop; do not guess at another version's layout.
3. Read the flags and the stack length S.
4. If S is greater than the number of bytes after the header, the stack length is past the data. Stop.
5. The stack JSON is the next S bytes. If fewer than 8 bytes follow it, the world length is missing. Stop.
6. Read the world length W. The world is every byte after it. If W is not exactly the number of those bytes, the artifact is damaged: it is truncated when fewer bytes follow, and it has trailing data when more do. Stop.
7. Parse the stack JSON as described above. Invalid JSON is an error.
8. If bit 0 is set, decompress the world. A bad gzip header, a corrupt stream, or a truncated stream is an error.
   As Go's gzip reader does, the reader decodes concatenated gzip members as one world and rejects trailing bytes that are not another member.

The reader does not check that the world is a valid `yaee` datafile, and does not check the layers against the registry.
Pass the world to `yaee.Read` and the stack to `fengine.Build` for those checks.
The decoded `Artifact` holds the uncompressed world, the stack, and `Gzip` set to bit 0.

A damaged artifact can still decode when its magic, version, lengths, stack JSON, and gzip stream remain valid: there is no checksum over the contents.

## Determinism

Encoding is a function of the `Artifact` value: the same `World`, `Stack`, and `Gzip` give the same bytes.

- The stack JSON is deterministic: `encoding/json` writes the members in a fixed order, sorts map keys, and writes each number in its shortest round-trip form.
- The gzip header carries no timestamp, file name, or comment; `compress/gzip` writes a zero modification time, so encoding never depends on the clock.
  The deflate output is deterministic for a given encoder.

The compressed bytes are one valid representation of the world, not part of its meaning.
A reader must accept any valid gzip stream of the world, and re-encoding an artifact that was compressed by other software may produce a different, equally valid stream.

## Example

This artifact has one layer and an empty world:

```go
Artifact{
	World: []byte{},
	Stack: []Layer{{Type: "andean_belt", Enabled: true, Weight: 1, Seed: 42}},
	Gzip: false,
}
```

The stack JSON is 60 bytes, with no trailing newline:

```json
[{"type":"andean_belt","enabled":true,"weight":1,"seed":42}]
```

The artifact is 84 bytes:

```text
offset   bytes                                             ASCII
00000000 46 45 4e 47 01 00 00 00 00 00 00 00 3c 00 00 00  FENG............
00000010 5b 7b 22 74 79 70 65 22 3a 22 61 6e 64 65 61 6e  [{"type":"andean
00000020 5f 62 65 6c 74 22 2c 22 65 6e 61 62 6c 65 64 22  _belt","enabled"
00000030 3a 74 72 75 65 2c 22 77 65 69 67 68 74 22 3a 31  :true,"weight":1
00000040 2c 22 73 65 65 64 22 3a 34 32 7d 5d 00 00 00 00  ,"seed":42}]....
00000050 00 00 00 00                                      ....
```

Every byte, by field:

| Offset | Width | Bytes | Field |
|--------|-------|-------|-------|
| 0 | 4 | `46 45 4e 47` | magic `FENG` |
| 4 | 4 | `01 00 00 00` | format version 1 |
| 8 | 4 | `00 00 00 00` | flags: bit 0 clear, the world is not gzipped |
| 12 | 4 | `3c 00 00 00` | stack length 60 |
| 16 | 60 | the ASCII text above | stack JSON |
| 76 | 8 | `00 00 00 00 00 00 00 00` | world length 0 |
| 84 | 0 | | world, empty |

The file `artifact_test.go` builds this artifact and compares its encoding with these bytes.
