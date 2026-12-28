# planet-viewer plan

Scope: the viewer module, `github.com/mattrcole/yaee/planet-viewer/server` and
`planet-viewer/web`.

It is the place to see the output of everything, or it is meant to be. The viewer
generates nothing: it reads a packed artifact, serves tiles and facts, and draws them.
Today it reads a feature-engine artifact, and it can also read a plain yaee datafile
with `-height` choosing the attribute drawn as height and a field selector drawing any
float64 attribute through the mask channel. The atlas box on the right explains the
selection: a field's palette with its minimum, middle, and maximum; a layer's color and
influence range; and the class swatches of a layer that declares classes. As the other
stages gain
packed outputs, an erosion artifact's channels - eroded elevation, drainage,
alluvium, deposition - should be viewable here too, by generalizing what the server
reads rather than by teaching the viewer to simulate anything.

The composed view is the goal: the eroded base surface with the feature stack on top,
not each stage alone. Climate fields, whether from `weather/` (PlaSiC), the
analytic climate, or an external model such as ExoPlaSim, are displayable
channels like any other.

The Surface base colour is the first composite view: a server-side derived
land cover from GCM temperature and precipitation, with lakes and rivers from
erosion hydrology, drawn without changing the datafile or the tile format.
[SURFACE.md](SURFACE.md) is its specification; it is a stand-in for a future
per-sample derived environment/biome attribute shared with `simulation`.

The tile and query contract is [PROTOCOL.md](PROTOCOL.md); a change to what the server
accepts is a protocol change and is specified there when it happens.
