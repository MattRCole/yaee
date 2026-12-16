// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build fengine_embedded

package main

import _ "embed"

// embeddedArtifact is the packed world and stack built into this executable.
// It needs an artifact.yaee beside this package, which fengine pack writes.
//
//go:embed artifact.yaee
var embeddedArtifact []byte
