module github.com/mattrcole/yaee/simulation

go 1.27.4

require (
	github.com/mattrcole/yaee v1.17.1
	github.com/mattrcole/yaee/erosion v0.0.0
)

require github.com/maloquacious/semver v0.4.1 // indirect

replace github.com/mattrcole/yaee => ../

replace github.com/mattrcole/yaee/erosion => ../erosion
