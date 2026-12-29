# yaee

`yaee` is a Go library that generates worlds by simulating plate tectonics on a sphere.

It is a world generator, not a visualizer.
Its output is a datafile that other applications read to build their own world maps.

## Status

The tectonic simulation is complete, and the public API, the datafile format, and the command work at full scale.
The version is in [version.go](version.go), and each release is tagged `v` followed by that version.
From 1.0.0 the API, the datafile format, and the world a seed gives change only with a major version. A minor version may add exported names, `Config` fields, and datafile attributes, sections, and `META` members, without changing any value already written for a seed.

A generated world has:

- plates and crust, continents and oceans, after the plates have drifted for the configured time (250 My by default);
- ocean floor that formed at the ridges where plates part, and sinks as it ages;
- trenches where one plate subducts beneath another, and mountains on the overriding plate;
- mountains where two continents have collided and joined;
- continents kept apart by plates that break into smaller plates from time to time;
- land that erodes, and low-frequency noise of up to 0.5 km added to the elevation after the last step.
- a rock type for every sample: igneous, metamorphic, or sedimentary.
- stable plate identities and exact per-step plate-motion history, alongside the existing final-motion snapshot.
- independent, end-of-step snapshots of YAEE-model subduction-front components, with stable overriding/downgoing identities and local relative motion.
- event-time snapshots for successful terrane transfers and rift splits: collision-front point sets linked to `COLL`/`PLIN`, plus one `RiftAt` seed-sample anchor per child and optional mesh-derived post-split child-boundary traces.
- cumulative, process-attributed vertical increments for subduction uplift, collision uplift, erosion, oceanic dampening, trench formation, and sediment filling; plus explicitly named model-specific subduction, collision-closure, and one-step rift-opening displacement proxies. These are not physical strain or feature geometry.
- persistent crust-material origin cohorts, with a final per-sample map, creation type/time, and disappearance/collision-transfer links. Cohorts are not plates, connected regions, geological terranes, or ancient provinces; intermediate maps and partial material loss are not stored.

With the defaults about a quarter of the sphere is land, half of the continental crust is below about 0.7 km, and half of the ocean floor is below about 4.4 km.

What it does not have:

- Relief finer than the sample spacing. The world is the coarse crust; a client adds detail.
- Erosion by water, or rivers. `Generate` does not erode; the separate [`erosion/`](erosion/README.md) module post-processes a datafile.
- Climate or biomes. The root generator does not compute them. Climate fields come from [`weather/`](weather/README.md) (PlaSiC) or `erosion -climate` (analytic fallback); biomes are in scope for the project and are not a client responsibility; they are likely a derived environment stage, implemented as a package inside `simulation` or as a separate module if they grow their own artifact or CLI.
- Clean coasts. Continents contain channels of oceanic crust 1 to 6 samples wide, which the generator leaves in place; [docs/datafile.md](docs/datafile.md) gives their extent under `crust_type`.
- Geological feature histories and authoritative feature geometry. `SFRN` and `TEVT` are independent YAEE-model snapshots at native sample scale, not episodes or geological observations. Collision points are not connected suture geometry; rift traces are not faults or grabens. They add no sub-grid detail.
- Physical strain, continuous collision/rift deformation histories, or material/rheology response. Y4 horizontal outputs are documented proxies: subduction attributes use step-end front rates, collision closure is pair-level, and rift opening projects split-time rates over one following step. Their limitations and equations are in [docs/datafile.md](docs/datafile.md).
- Geological provenance, cratons, basement age, lithology, strength, layering, or temperature. Y5 cohort IDs record only YAEE-defined crust-material origins; their final map is sample-indexed and is not geological topology.
- The same bytes on every CPU architecture. A configuration gives the same datafile on machines of one architecture; ARM and AMD may differ.

[PLAN.md](PLAN.md) is the repository plan; the subprojects have their own.

## What it does, and will do

- Generates an Earth-like world from a seed and a configuration. The same configuration always produces the same datafile on the same CPU architecture.
- Targets a scale of about 25 km per data point: 942,059 samples on an Earth-sized sphere.
- Offers a Go API so other applications can call the generator directly.
- Writes a datafile specified in [docs/datafile.md](docs/datafile.md), completely enough to write a reader in another language.
- Provides a command, `cmd/yaee`, for developing and testing the generator, which also renders images so a person can check the look of a world.

The root `yaee` package builds tectonics and rock type. Erosion, climate/weather, features, and viewing are separate modules in this repository; the `simulation/` module for history and society is planned.

## Projects in this repository

- The root package, `yaee`: the generator described here.
- [`erosion/`](erosion/README.md): a separate Go module that routes water over a generated world, erodes its land, and writes the result back as a datafile with added attributes. Its `-climate` analytic model is the climate fallback.
- [`weather/`](weather/README.md): a separate Go module that drives PlaSiC over a yaee world and attaches monthly and annual climate attributes.
- [`feature-engine/`](feature-engine/README.md): a separate Go module that composes procedural geological feature layers over a generated world into a queryable artifact. It never changes the yaee datafile.
- [`planet-viewer/`](planet-viewer/README.md): a Go tile server and a WebGL2 front end that view a packed artifact.
- `simulation/` (planned): the history and society layer described in [docs/vision.md](docs/vision.md).

[docs/vision.md](docs/vision.md) is the product vision, [docs/pipeline.md](docs/pipeline.md) maps how a world flows between the modules, [docs/world-directory.md](docs/world-directory.md) specifies the world directory artifact, and [docs/project-direction.md](docs/project-direction.md) records cross-module direction.

## The model

The tectonic model follows:

> Yann Cortial, Adrien Peytavie, Eric Galin, Eric Guérin.
> *Procedural Tectonic Planets.*
> Computer Graphics Forum, 2019, 38 (2). [doi:10.1111/cgf.13614](https://doi.org/10.1111/cgf.13614). [hal-02136820](https://hal.science/hal-02136820v1)

[docs/research/papers/papers.md](docs/research/papers/papers.md) lists this and the other reference papers, with download links.
The PDFs are not kept in the repository.

## Use

From Go:

```go
cfg := yaee.DefaultConfig() // Earth-like, about 25 km per data point
cfg.Seed = 42
world, err := yaee.Generate(ctx, cfg)
if err != nil {
	return err
}
err = yaee.Write(file, world) // yaee.Read(file) reads it back
```

To sample a world at points of your own, such as the cells of a map grid:

```go
loc, err := yaee.NewLocator(world)
if err != nil {
	return err
}
// (x, y, z) is any direction from the centre of the world; its length is ignored.
triangle, weights := loc.Locate(x, y, z) // the triangle of samples containing it
nearest := loc.Nearest(x, y, z)          // the index of the sample nearest to it
t := world.Triangles[triangle]
e := world.Attribute(yaee.AttrElevation).Float64s // km above sea level, one per sample
elevation := weights[0]*e[t[0]] + weights[1]*e[t[1]] + weights[2]*e[t[2]]
```

From the command line:

```sh
go run ./cmd/yaee generate -seed 42 -out tmp/world.yaee
go run ./cmd/yaee render -in tmp/world.yaee -out tmp/world.png
go run ./cmd/yaee render -in tmp/world.yaee -kind plates -out tmp/plates.png
go run ./cmd/yaee render -in tmp/world.yaee -kind crust -out tmp/crust.png
go run ./cmd/yaee render -in tmp/world.yaee -kind age -out tmp/age.png
go run ./cmd/yaee render -in tmp/world.yaee -kind orogeny -out tmp/orogeny.png
go run ./cmd/yaee diff -in tmp/eroded.yaee -attribute eroded_elevation -attribute2 elevation -out tmp/diffs
go run ./cmd/yaee stats -in tmp/world.yaee
go run ./cmd/yaee help
```

`yaee help` lists the commands and exit statuses; `yaee help <command>` lists a command's flags and defaults.

## Development

Requires Go 1.27.4 or later, and Node for the front-end tests.

The root module:

```sh
go vet ./...
go test ./...
```

The subprojects are separate modules:

```sh
go run ./cmd/yaee help
(cd erosion && go vet ./... && go test ./...)
(cd weather && go vet ./... && go test ./...)
(cd feature-engine && go vet ./... && go test ./...)
(cd planet-viewer/server && go vet ./... && go test ./...)
node --test planet-viewer/web/test/
```

[CLAUDE.md](CLAUDE.md) describes what is being built and the design rules.
[WORKFLOW.md](WORKFLOW.md) describes how work is done in this repository: checks, versioning, and commits.

## License

Copyright (c) 2026 Michael D Henderson.

Licensed under the GNU Affero General Public License, version 3 or later.
See [LICENSE](LICENSE).
