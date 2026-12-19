// SPDX-License-Identifier: AGPL-3.0-or-later

package fengine

import "github.com/maloquacious/yaee/feature-engine/internal/cerrs"

// The sentinel errors of the feature engine. Errors returned by this package
// wrap one of them, so a caller tests with errors.Is:
//
//	if _, err := fengine.Decode(data); errors.Is(err, fengine.ErrNotArtifact) {
//		// the input is not a feature-engine artifact
//	}
const (
	// ErrNotArtifact means the input does not begin with the artifact magic.
	ErrNotArtifact = cerrs.Error("fengine: not an artifact")

	// ErrUnsupportedVersion means the artifact is a format version this
	// package cannot read.
	ErrUnsupportedVersion = cerrs.Error("fengine: unsupported artifact format version")

	// ErrTruncated means the artifact ended before its declared contents.
	ErrTruncated = cerrs.Error("fengine: truncated artifact")

	// ErrCorrupt means the artifact's contents are inconsistent: bad stack
	// JSON, trailing data, or a broken gzip stream.
	ErrCorrupt = cerrs.Error("fengine: corrupt artifact")

	// ErrUnknownFeature means a stack names a feature type that is not
	// registered. A program registers types by importing a layer package.
	ErrUnknownFeature = cerrs.Error("fengine: unknown feature type")

	// ErrUnknownMode means a stack names a mode other than add or attenuate.
	ErrUnknownMode = cerrs.Error("fengine: unknown mode")

	// ErrNoAmplitude means a layer sets amplitude_km on a feature that does
	// not declare a characteristic amplitude.
	ErrNoAmplitude = cerrs.Error("fengine: feature has no amplitude to scale")
)
