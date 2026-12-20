// SPDX-License-Identifier: AGPL-3.0-or-later

package fengine

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"encoding/json"
	"fmt"
)

// Artifact is a packed world and layer stack: one self-contained input for
// the query commands.
type Artifact struct {
	// World is the yaee datafile, as yaee wrote it.
	World []byte

	// Stack is the tuned layer stack.
	Stack []Layer

	// Gzip says whether World is stored gzipped in the encoded form.
	Gzip bool
}

// The artifact layout, little endian:
//
//	offset size  field
//	0      4     magic, "FENG"
//	4      4     format version, 1
//	8      4     flags; bit 0 is set when the world is gzipped
//	12     4     stack JSON length
//	16     ...   stack JSON, a []Layer as the stack files hold
//	...    8     world length
//	...    ...   world bytes, gzipped when bit 0 is set
//
// The world bytes are the yaee datafile unchanged, so a yaee reader can read
// them without this package.
const (
	artifactMagic    = "FENG"
	artifactVersion  = uint32(1)
	artifactFlagGzip = uint32(1)
	artifactHeader   = 16 // magic, version, flags, stack length
)

// ArtifactFormatVersion returns the artifact format version this package
// writes and reads.
func ArtifactFormatVersion() uint32 { return artifactVersion }

// Encode returns the artifact's bytes.
func (a Artifact) Encode() ([]byte, error) {
	stack, err := json.Marshal(a.Stack)
	if err != nil {
		return nil, fmt.Errorf("encode stack: %w", err)
	}
	world := a.World
	flags := uint32(0)
	if a.Gzip {
		var zipped bytes.Buffer
		zw := gzip.NewWriter(&zipped)
		if _, err := zw.Write(world); err != nil {
			return nil, fmt.Errorf("compress world: %w", err)
		}
		if err := zw.Close(); err != nil {
			return nil, fmt.Errorf("compress world: %w", err)
		}
		world = zipped.Bytes()
		flags |= artifactFlagGzip
	}
	var b bytes.Buffer
	b.Grow(artifactHeader + len(stack) + 8 + len(world))
	b.WriteString(artifactMagic)
	for _, v := range []any{artifactVersion, flags, uint32(len(stack))} {
		if err := binary.Write(&b, binary.LittleEndian, v); err != nil {
			return nil, err
		}
	}
	b.Write(stack)
	if err := binary.Write(&b, binary.LittleEndian, uint64(len(world))); err != nil {
		return nil, err
	}
	b.Write(world)
	return b.Bytes(), nil
}

// Decode parses an artifact and decompresses its world.
//
// Errors wrap ErrNotArtifact, ErrUnsupportedVersion, ErrTruncated, or
// ErrCorrupt.
func Decode(data []byte) (Artifact, error) {
	if len(data) < artifactHeader {
		return Artifact{}, fmt.Errorf("%w: the input is %d bytes, want at least %d", ErrNotArtifact, len(data), artifactHeader)
	}
	if magic := string(data[:4]); magic != artifactMagic {
		return Artifact{}, fmt.Errorf("%w: magic is %q, want %q", ErrNotArtifact, magic, artifactMagic)
	}
	version := binary.LittleEndian.Uint32(data[4:8])
	if version != artifactVersion {
		return Artifact{}, fmt.Errorf("%w: found version %d, can read version %d", ErrUnsupportedVersion, version, artifactVersion)
	}
	flags := binary.LittleEndian.Uint32(data[8:12])
	stackLen := int(binary.LittleEndian.Uint32(data[12:16]))
	if stackLen > len(data)-artifactHeader {
		return Artifact{}, fmt.Errorf("%w: the stack length %d is past the data", ErrTruncated, stackLen)
	}
	stackJSON := data[artifactHeader : artifactHeader+stackLen]
	rest := data[artifactHeader+stackLen:]
	if len(rest) < 8 {
		return Artifact{}, fmt.Errorf("%w: the world length is missing", ErrTruncated)
	}
	worldLen := binary.LittleEndian.Uint64(rest[:8])
	world := rest[8:]
	if worldLen > uint64(len(world)) {
		return Artifact{}, fmt.Errorf("%w: the world length is %d, but %d bytes follow", ErrTruncated, worldLen, len(world))
	}
	if worldLen < uint64(len(world)) {
		return Artifact{}, fmt.Errorf("%w: the world length is %d, but %d bytes follow", ErrCorrupt, worldLen, len(world))
	}
	var stack []Layer
	if err := json.Unmarshal(stackJSON, &stack); err != nil {
		return Artifact{}, fmt.Errorf("%w: stack JSON: %w", ErrCorrupt, err)
	}
	gzipped := flags&artifactFlagGzip != 0
	if gzipped {
		zr, err := gzip.NewReader(bytes.NewReader(world))
		if err != nil {
			return Artifact{}, fmt.Errorf("%w: world gzip: %w", ErrCorrupt, err)
		}
		defer zr.Close()
		var plain bytes.Buffer
		if _, err := plain.ReadFrom(zr); err != nil {
			return Artifact{}, fmt.Errorf("%w: world gzip: %w", ErrCorrupt, err)
		}
		world = plain.Bytes()
	}
	return Artifact{World: world, Stack: stack, Gzip: gzipped}, nil
}
