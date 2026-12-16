// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !fengine_embedded

package main

// embeddedArtifact is empty unless the executable is built with the
// fengine_embedded tag and an artifact.yaee beside this package.
var embeddedArtifact []byte
