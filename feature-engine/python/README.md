# feature-engine Python binding

A ctypes wrapper of the C API in `../capi`. It needs no Python package beyond
the standard library.

## Build the library

```sh
cd feature-engine/capi
go build -buildmode=c-shared -o libfeature_engine.so .
```

Point `FEATURE_ENGINE_LIB` at the result, or pass `library=` to
`Engine.open`. The module also looks for `libfeature_engine.so` beside itself.

## Use

```python
from feature_engine import Engine

with Engine.open("artifact.yaee") as engine:
    print(engine.height(lat_deg=10, lon_deg=20))          # km
    for record in engine.info(10, 20, depth_km=2):
        print(record.source, record.class_name, record.kind, record.value)
    print(engine.classes())
    for region in engine.regions("karst", threshold=0.5):
        print(region.id, region.lat, region.lon, region.cells)
```

Latitude and longitude are degrees, north and east positive. `Record.class_name`
and `Region.class_name` are the `class` member of the Go and JSON types, renamed
because `class` is a Python keyword.

`Engine` is immutable after `open`, so queries may run from many threads at
once; `close` must not run during a query. Use it as a context manager.

## Test

The test builds the shared library, packs the repository's example world into
an artifact, and round-trips height, oracle, and region queries. It skips when
there is no Go toolchain or cgo is disabled.

```sh
cd feature-engine/python
python3 -m unittest -v test_feature_engine
```
