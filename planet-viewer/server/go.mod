module github.com/maloquacious/yaee/planet-viewer/server

go 1.27.4

require (
	github.com/maloquacious/yaee v1.12.2
	github.com/maloquacious/yaee/feature-engine v0.0.0
)

require github.com/maloquacious/semver v0.4.1 // indirect

// The server is developed inside the yaee repository, so both modules are
// taken from their working trees. A dependency's own replace directives are
// ignored, so both replaces must be repeated here.
replace github.com/maloquacious/yaee => ../../

replace github.com/maloquacious/yaee/feature-engine => ../../feature-engine
