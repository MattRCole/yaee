// SPDX-License-Identifier: AGPL-3.0-or-later

package yaee

import (
	"io"

	"github.com/mattrcole/yaee/internal/core/world"
)

// FormatVersion is the version of the datafile format that Write
// produces and Read accepts. The format is specified in docs/datafile.md.
const FormatVersion = world.FormatVersion

// Errors returned by Read and Write. Each is wrapped with detail; test
// for it with errors.Is.
const (
	// ErrNotDatafile means the input does not begin with the datafile
	// identifier.
	ErrNotDatafile = world.ErrNotDatafile

	// ErrUnsupportedVersion means the input is a datafile of a format
	// version other than FormatVersion. The error text states the
	// version found.
	ErrUnsupportedVersion = world.ErrUnsupportedVersion

	// ErrTruncated means the input ended before the end of the datafile.
	ErrTruncated = world.ErrTruncated

	// ErrCorrupt means a checksum does not match or the contents break
	// a rule of the format.
	ErrCorrupt = world.ErrCorrupt

	// ErrInvalidWorld means the World given to Write is not consistent:
	// for example, an attribute's data has the wrong length.
	ErrInvalidWorld = world.ErrInvalidWorld
)

// Write encodes the world as a datafile, in the format specified in
// docs/datafile.md, version FormatVersion.
//
// The bytes written depend only on the world: equal worlds give equal
// bytes. Write does not buffer or compress; it makes one call to
// w.Write for the header and one for each section.
//
// It returns an error wrapping ErrInvalidWorld, having written nothing,
// if the world is not consistent. It returns any error from w.
func Write(w io.Writer, wd *World) error { return world.Write(w, wd) }

// Read decodes a datafile written by Write, in the format specified in
// docs/datafile.md.
//
// It reads from r up to and including the end of the datafile and no
// further. It makes a few large reads, so r need not be buffered.
//
// Everything in the file is checked: the identifier, the format version,
// each section's checksum, and the consistency of the contents. A world
// that Read returns can be given to Write, and Write then produces the
// bytes that were read, provided no attribute was skipped.
//
// An attribute whose element type this version of the library does not
// know is skipped: the world is returned without it. A section of a kind
// this version does not know is skipped likewise.
//
// Read does not call Config.Validate on the recorded Config.
//
// Errors wrap ErrNotDatafile, ErrUnsupportedVersion, ErrTruncated, or
// ErrCorrupt, or are the error that r returned.
func Read(r io.Reader) (*World, error) { return world.Read(r) }
