// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"fmt"
	"os"

	"github.com/maloquacious/yaee/feature-engine"
)

// loadArtifact reads the artifact at path, or the embedded one when path is
// empty.
func loadArtifact(path string) (fengine.Artifact, error) {
	data := embeddedArtifact
	if path != "" {
		var err error
		data, err = os.ReadFile(path)
		if err != nil {
			return fengine.Artifact{}, err
		}
	} else if len(data) == 0 {
		return fengine.Artifact{}, fmt.Errorf("no -in and no embedded artifact; run fengine pack -out cmd/fengine/artifact.yaee and build with -tags fengine_embedded")
	}
	return fengine.Decode(data)
}
