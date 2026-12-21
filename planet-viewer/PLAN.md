# planet-viewer plan

Scope: the viewer module, `github.com/mattrcole/yaee/planet-viewer/server` and
`planet-viewer/web`.

It is the place to see the output of everything, or it is meant to be. The viewer
generates nothing: it reads a packed artifact, serves tiles and facts, and draws them.
Today it reads a feature-engine artifact. As the other stages gain packed outputs, an
erosion artifact's channels - eroded elevation, drainage, alluvium, deposition - should
be viewable here too, by generalizing what the server reads rather than by teaching the
viewer to simulate anything.

The tile and query contract is [PROTOCOL.md](PROTOCOL.md); a change to what the server
accepts is a protocol change and is specified there when it happens.
