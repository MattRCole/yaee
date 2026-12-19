# feature-engine C API

A C ABI over the feature-engine `Engine`, for Python and other clients that
cannot call Go directly. It is a cgo package (`//go:build cgo`), so the module
still builds with `CGO_ENABLED=0`; only this package is left out.

The ABI is generated from the `//export` functions in `capi.go`. It is an
additive interface: functions and struct fields are added, never removed or
renamed.

## Build

```sh
cd feature-engine/capi
go build -buildmode=c-shared -o libfeature_engine.so .
```

The build writes `libfeature_engine.h` next to the library. Link with
`-lfeature_engine` and run with the library on the loader path.

The Python binding in `../python` loads the same library with ctypes.

## Conventions

- A **handle** is an opaque `fengine_handle *`. `fengine_artifact_open`
  creates one and `fengine_handle_free` releases it.
- A direction is `(x, y, z)` on the same axes as `yaee.World.Positions`: +z is
  north, longitude 0 is +x, and east is +y. It need not have length 1, but it
  must be finite and not zero.
- Depth is km below the surface, 0 at the surface. Spacing is the distance
  between queried points in km, the level of detail: 0 is the finest.
- A function that can fail returns `0` on success and `-1` on failure. A
  function that returns a handle or array returns `NULL`/zero on failure.
- An error is a malloc'd string in a `char **errOut` out-parameter. Pass
  `NULL` to ignore errors. Free the message with `fengine_string_free`.
  On success `*errOut` is not touched, so initialise it to `NULL`.
- Every array and string the API returns is owned by the caller and freed with
  its matching function. Freeing a `NULL` result is safe.

## Types

```c
typedef struct fengine_handle fengine_handle; // opaque

typedef struct fengine_record {
    char *source;          // "world" or the layer type name
    char *class_name;      // the record's class, the "class" of the JSON
    int kind;              // 0 fact, 1 potential
    double value;          // the attribute value, or a potential in [0, 1]
    char *label;           // NULL when empty
    double depth_km;
    char **evidence;       // NULL when none
    size_t evidence_count;
} fengine_record;

typedef struct fengine_region {
    char *class_name;
    char *id;              // "{class}#{lowest cell index}"
    double lat, lon;       // degrees
    double radius_km;
    double area_km2;
    long long cells;
    double peak;
    double mean;
} fengine_region;
```

## Functions

```c
fengine_handle *fengine_artifact_open(char *path, char **errOut);
void fengine_handle_free(fengine_handle *h);
void fengine_string_free(char *s);

int fengine_height(fengine_handle *h, double x, double y, double z,
                   double depthKm, double spacingKm,
                   double *out, char **errOut);

int fengine_info(fengine_handle *h, double x, double y, double z,
                 double depthKm, double spacingKm,
                 fengine_record **out, size_t *count, char **errOut);
void fengine_records_free(fengine_record *records, size_t count);

int fengine_regions(fengine_handle *h, char *class,
                    double threshold, double spacingKm, double depthKm,
                    fengine_region **out, size_t *count, char **errOut);
void fengine_regions_free(fengine_region *regions, size_t count);

int fengine_classes(fengine_handle *h, char ***out, size_t *count,
                    char **errOut);
void fengine_strings_free(char **names, size_t count);
```

| Function | Query |
|----------|-------|
| `fengine_artifact_open` | Read and prepare a packed artifact file. |
| `fengine_height` | The composed height modifier at one point, in km. |
| `fengine_info` | The oracle records at one point and depth: world facts, then potentials. |
| `fengine_regions` | The connected regions of one potential class above a threshold, on a raster of `spacingKm`. |
| `fengine_classes` | The oracle class names the stack declares, in stack order. |

## Thread safety

Queries on one handle may run concurrently from many threads. An `Engine` is
not changed after it is opened: the world context is read-only, the layer
stack is immutable, and the shared context an `Env` builds lazily is
serialised. The handle registry is guarded by a read-write lock.

`fengine_handle_free` must not run while another thread is querying that
handle. A freed handle is invalid; using it returns an error, not a crash,
unless the allocation has been reused.
