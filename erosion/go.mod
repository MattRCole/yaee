module github.com/mattrcole/yaee/erosion

go 1.27.4

require (
	github.com/mattrcole/yaee v1.15.0
	github.com/mattrcole/yaee/feature-engine v0.0.0
)

require github.com/maloquacious/semver v0.4.1 // indirect

replace github.com/mattrcole/yaee => ../

replace github.com/mattrcole/yaee/feature-engine => ../feature-engine
