// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/mattrcole/yaee/feature-engine"
	"github.com/mattrcole/yaee/internal/worlddir"
)

// loadArtifact reads the artifact at path, or the embedded one when path is
// empty. A world directory contributes its base role as the world and its
// feature-stack role (when present) as the layer stack.
func loadArtifact(path string) (fengine.Artifact, error) {
	if path != "" && worlddir.IsWorldDir(path) {
		return loadWorldDirArtifact(path)
	}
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

// loadWorldDirArtifact builds an artifact from a world directory: the world
// is the base role and the stack is the feature-stack role, or an empty stack
// when the directory has none.
func loadWorldDirArtifact(path string) (fengine.Artifact, error) {
	m, err := worlddir.Load(path)
	if err != nil {
		return fengine.Artifact{}, err
	}
	basePath, err := m.Path(path, worlddir.RoleBase)
	if err != nil {
		return fengine.Artifact{}, err
	}
	data, err := os.ReadFile(basePath)
	if err != nil {
		return fengine.Artifact{}, err
	}
	layers := []fengine.Layer{}
	if _, ok := m.Find(worlddir.RoleFeatureStack); ok {
		stackPath, err := m.Path(path, worlddir.RoleFeatureStack)
		if err != nil {
			return fengine.Artifact{}, err
		}
		stackData, err := os.ReadFile(stackPath)
		if err != nil {
			return fengine.Artifact{}, err
		}
		if err := json.Unmarshal(stackData, &layers); err != nil {
			return fengine.Artifact{}, fmt.Errorf("%s: %w", stackPath, err)
		}
		if layers == nil {
			layers = []fengine.Layer{}
		}
	}
	return fengine.Artifact{World: data, Stack: layers}, nil
}

// readWorldData reads the world bytes from path, resolving a world directory
// to its base role.
func readWorldData(path string) ([]byte, error) {
	resolved, err := resolveWorldInput(path)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(resolved)
}
