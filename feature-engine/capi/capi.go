// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build cgo

// Command capi exposes the feature engine to C and Python clients.
//
// It is built as a shared library, which also writes its header:
//
//	go build -buildmode=c-shared -o libfeature_engine.so .
//
// Every function that can fail reports through an error out-parameter: a
// char** that receives a malloc'd message on failure, or NULL when errOut is
// NULL. Free a message with fengine_string_free. Results are malloc'd too and
// freed with the matching free function. A handle is created by
// fengine_artifact_open and freed by fengine_handle_free.
//
// The handle registry and the engine behind it are safe for concurrent
// queries on one handle: an Engine is not changed after it is built, and Env
// serialises the context it builds lazily. A handle must not be freed while
// another thread is querying it.
package main

/*
#include <stddef.h>
#include <stdlib.h>

typedef struct fengine_handle fengine_handle;

typedef struct fengine_record {
	char *source;
	char *class_name;
	int kind;
	double value;
	char *label;
	double depth_km;
	char **evidence;
	size_t evidence_count;
} fengine_record;

typedef struct fengine_region {
	char *class_name;
	char *id;
	double lat;
	double lon;
	double radius_km;
	double area_km2;
	long long cells;
	double peak;
	double mean;
} fengine_region;

typedef struct fengine_contribution {
	int index;
	char *feature;
	double weight;
	int mode;
	double scale;
	double dz;
	double influence;
} fengine_contribution;
*/
import "C"

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sync"
	"unsafe"

	"github.com/maloquacious/yaee/feature-engine"
	_ "github.com/maloquacious/yaee/feature-engine/layers"
)

func main() {}

// handles maps an opaque C handle to its engine. The handle is a one-byte C
// allocation used only as a unique key, so no Go pointer crosses the C
// boundary. The map keeps the engine reachable for as long as the handle.
var (
	handlesMu sync.RWMutex
	handles   = make(map[unsafe.Pointer]*fengine.Engine)
)

// setError stores err in *out, when out is not NULL and holds no error yet.
func setError(out **C.char, err error) {
	if out != nil && *out == nil {
		*out = C.CString(err.Error())
	}
}

// recoverInt turns a panic into an error return instead of letting it cross
// the C boundary, where it would abort the process.
func recoverInt(errOut **C.char, ret *C.int) {
	if r := recover(); r != nil {
		setError(errOut, fmt.Errorf("fengine: panic: %v", r))
		*ret = -1
	}
}

// recoverHandle is recoverInt for a function that returns a handle.
func recoverHandle(errOut **C.char, ret **C.fengine_handle) {
	if r := recover(); r != nil {
		setError(errOut, fmt.Errorf("fengine: panic: %v", r))
		*ret = nil
	}
}

// discardPanic keeps a panic in a function that cannot report an error from
// crossing the C boundary, where it would abort the process.
func discardPanic() {
	if r := recover(); r != nil {
		return
	}
}

// engineOf returns the engine behind h.
func engineOf(h *C.fengine_handle) (*fengine.Engine, error) {
	if h == nil {
		return nil, fmt.Errorf("fengine: NULL handle")
	}
	handlesMu.RLock()
	engine, ok := handles[unsafe.Pointer(h)]
	handlesMu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("fengine: unknown or freed handle")
	}
	return engine, nil
}

// queryPoint validates a direction and the scalar query fields.
func queryPoint(x, y, z, depthKm, spacingKm C.double) (fengine.Query, error) {
	p := [3]float64{float64(x), float64(y), float64(z)}
	for _, v := range p {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return fengine.Query{}, fmt.Errorf("fengine: direction must be finite, got (%v, %v, %v)", p[0], p[1], p[2])
		}
	}
	if p[0] == 0 && p[1] == 0 && p[2] == 0 {
		return fengine.Query{}, fmt.Errorf("fengine: direction must not be zero")
	}
	if math.IsNaN(float64(depthKm)) || math.IsInf(float64(depthKm), 0) {
		return fengine.Query{}, fmt.Errorf("fengine: depth must be finite, got %v", depthKm)
	}
	if math.IsNaN(float64(spacingKm)) || math.IsInf(float64(spacingKm), 0) {
		return fengine.Query{}, fmt.Errorf("fengine: spacing must be finite, got %v", spacingKm)
	}
	return fengine.Query{
		Point:     fengine.Point{P: p, Depth: float64(depthKm)},
		SpacingKm: float64(spacingKm),
	}, nil
}

// fengine_artifact_open reads and prepares an artifact at path. It returns
// NULL on failure, with the message in *errOut when errOut is not NULL.
//
//export fengine_artifact_open
func fengine_artifact_open(path *C.char, errOut **C.char) (h *C.fengine_handle) {
	defer recoverHandle(errOut, &h)
	if path == nil {
		setError(errOut, fmt.Errorf("fengine: artifact path is NULL"))
		return nil
	}
	data, err := os.ReadFile(C.GoString(path))
	if err != nil {
		setError(errOut, err)
		return nil
	}
	engine, err := fengine.Open(data)
	if err != nil {
		setError(errOut, err)
		return nil
	}
	key := C.malloc(1)
	if key == nil {
		setError(errOut, fmt.Errorf("fengine: out of memory"))
		return nil
	}
	handlesMu.Lock()
	handles[key] = engine
	handlesMu.Unlock()
	return (*C.fengine_handle)(key)
}

// fengine_handle_free releases a handle. It is safe on NULL. Do not free a
// handle while another thread is querying it.
//
//export fengine_handle_free
func fengine_handle_free(h *C.fengine_handle) {
	defer discardPanic()
	if h == nil {
		return
	}
	key := unsafe.Pointer(h)
	handlesMu.Lock()
	_, ok := handles[key]
	delete(handles, key)
	handlesMu.Unlock()
	if ok {
		C.free(key)
	}
}

// fengine_string_free releases a string the API returned, such as an error
// message. It is safe on NULL.
//
//export fengine_string_free
func fengine_string_free(s *C.char) {
	if s != nil {
		C.free(unsafe.Pointer(s))
	}
}

// fengine_height writes the composed height modifier at a point to *out, in
// km. The direction (x, y, z) need not have length 1 but must not be zero.
// depthKm is below the surface; spacingKm is the level of detail, 0 for the
// finest. It returns 0 on success and -1 on failure.
//
//export fengine_height
func fengine_height(h *C.fengine_handle, x, y, z, depthKm, spacingKm C.double, out *C.double, errOut **C.char) (ret C.int) {
	defer recoverInt(errOut, &ret)
	engine, err := engineOf(h)
	if err != nil {
		setError(errOut, err)
		return -1
	}
	if out == nil {
		setError(errOut, fmt.Errorf("fengine: height out-parameter is NULL"))
		return -1
	}
	q, err := queryPoint(x, y, z, depthKm, spacingKm)
	if err != nil {
		setError(errOut, err)
		return -1
	}
	*out = C.double(engine.Height(q))
	return 0
}

// fengine_elevation writes the final surface elevation at a point to *out, in
// km: the base world's elevation plus the composed height modifier. The
// direction (x, y, z) need not have length 1 but must not be zero. depthKm is
// below the surface; spacingKm is the level of detail, 0 for the finest. It
// returns 0 on success and -1 on failure.
//
//export fengine_elevation
func fengine_elevation(h *C.fengine_handle, x, y, z, depthKm, spacingKm C.double, out *C.double, errOut **C.char) (ret C.int) {
	defer recoverInt(errOut, &ret)
	engine, err := engineOf(h)
	if err != nil {
		setError(errOut, err)
		return -1
	}
	if out == nil {
		setError(errOut, fmt.Errorf("fengine: elevation out-parameter is NULL"))
		return -1
	}
	q, err := queryPoint(x, y, z, depthKm, spacingKm)
	if err != nil {
		setError(errOut, err)
		return -1
	}
	*out = C.double(engine.Elevation(q))
	return 0
}

// fengine_base_elevation writes the base world's elevation at a point to *out,
// in km, before the feature stack is applied. Its arguments are those of
// fengine_height. It returns 0 on success and -1 on failure.
//
//export fengine_base_elevation
func fengine_base_elevation(h *C.fengine_handle, x, y, z, depthKm, spacingKm C.double, out *C.double, errOut **C.char) (ret C.int) {
	defer recoverInt(errOut, &ret)
	engine, err := engineOf(h)
	if err != nil {
		setError(errOut, err)
		return -1
	}
	if out == nil {
		setError(errOut, fmt.Errorf("fengine: base elevation out-parameter is NULL"))
		return -1
	}
	q, err := queryPoint(x, y, z, depthKm, spacingKm)
	if err != nil {
		setError(errOut, err)
		return -1
	}
	*out = C.double(engine.BaseElevation(q))
	return 0
}

// fengine_surface writes, for each of count directions, the base world's
// elevation, the composed height modifier, and the final elevation to baseKm,
// dzKm, and heightKm, in km; any of the three may be NULL. dirs is 3·count
// doubles, x, y, z per point. depthKm and spacingKm apply to every point. It
// returns 0 on success and -1 on failure, naming the bad point.
//
//export fengine_surface
func fengine_surface(h *C.fengine_handle, dirs *C.double, count C.size_t, depthKm, spacingKm C.double, baseKm, dzKm, heightKm *C.double, errOut **C.char) (ret C.int) {
	defer recoverInt(errOut, &ret)
	engine, err := engineOf(h)
	if err != nil {
		setError(errOut, err)
		return -1
	}
	n := int(count)
	if n == 0 {
		return 0
	}
	if dirs == nil || (baseKm == nil && dzKm == nil && heightKm == nil) {
		setError(errOut, fmt.Errorf("fengine: directions must not be NULL and at least one output is needed for %d points", n))
		return -1
	}
	in := unsafe.Slice((*C.double)(dirs), 3*n)
	qs := make([]fengine.Query, n)
	for i := range n {
		q, err := queryPoint(in[3*i], in[3*i+1], in[3*i+2], depthKm, spacingKm)
		if err != nil {
			setError(errOut, fmt.Errorf("fengine: point %d: %w", i, err))
			return -1
		}
		qs[i] = q
	}
	engine.Surface(qs, doubles(baseKm, n), doubles(dzKm, n), doubles(heightKm, n))
	return 0
}

// doubles views n doubles of caller memory as a Go slice, or nil.
func doubles(p *C.double, n int) []float64 {
	if p == nil {
		return nil
	}
	return unsafe.Slice((*float64)(unsafe.Pointer(p)), n)
}

// fengine_contributions writes the layers that acted at a point to *out, in
// stack order, with their count in *count. The array is freed with
// fengine_contributions_free. Arguments are those of fengine_height. It
// returns 0 on success and -1 on failure; on failure *out is NULL and *count
// is 0.
//
//export fengine_contributions
func fengine_contributions(h *C.fengine_handle, x, y, z, depthKm, spacingKm C.double, out **C.fengine_contribution, count *C.size_t, errOut **C.char) (ret C.int) {
	defer recoverInt(errOut, &ret)
	if out == nil || count == nil {
		setError(errOut, fmt.Errorf("fengine: contributions out-parameters are NULL"))
		return -1
	}
	*out, *count = nil, 0
	engine, err := engineOf(h)
	if err != nil {
		setError(errOut, err)
		return -1
	}
	q, err := queryPoint(x, y, z, depthKm, spacingKm)
	if err != nil {
		setError(errOut, err)
		return -1
	}
	list := engine.Contributions(q)
	if len(list) == 0 {
		return 0
	}
	mem := C.calloc(C.size_t(len(list)), C.size_t(unsafe.Sizeof(C.fengine_contribution{})))
	if mem == nil {
		setError(errOut, fmt.Errorf("fengine: out of memory"))
		return -1
	}
	cList := unsafe.Slice((*C.fengine_contribution)(mem), len(list))
	for i, c := range list {
		cList[i].index = C.int(c.Index)
		cList[i].feature = C.CString(c.Feature)
		cList[i].weight = C.double(c.Weight)
		cList[i].mode = C.int(c.Mode)
		cList[i].scale = C.double(c.Scale)
		cList[i].dz = C.double(c.DZ)
		cList[i].influence = C.double(c.Influence)
	}
	*out, *count = (*C.fengine_contribution)(mem), C.size_t(len(list))
	return 0
}

// fengine_contributions_free releases an array from fengine_contributions. It
// is safe on NULL.
//
//export fengine_contributions_free
func fengine_contributions_free(list *C.fengine_contribution, count C.size_t) {
	defer discardPanic()
	if list == nil {
		return
	}
	for _, c := range unsafe.Slice(list, int(count)) {
		C.free(unsafe.Pointer(c.feature))
	}
	C.free(unsafe.Pointer(list))
}

// abiVersion is the C ABI's version. Bump it whenever a function signature or
// a struct in this package changes, so a binding can refuse a stale library
// instead of misreading it.
const abiVersion = 1

// fengine_abi_version returns the C ABI version, the value a binding checks
// against the one it was written for.
//
//export fengine_abi_version
func fengine_abi_version() C.int { return C.int(abiVersion) }

// fengine_artifact_version returns the artifact format version this library
// reads and writes.
//
//export fengine_artifact_version
func fengine_artifact_version() C.int { return C.int(fengine.ArtifactFormatVersion()) }

// fengine_stack_json writes the current layer stack as JSON to *out. Free it
// with fengine_string_free. It returns 0 on success and -1 on failure.
//
//export fengine_stack_json
func fengine_stack_json(h *C.fengine_handle, out **C.char, errOut **C.char) (ret C.int) {
	defer recoverInt(errOut, &ret)
	if out == nil {
		setError(errOut, fmt.Errorf("fengine: stack out-parameter is NULL"))
		return -1
	}
	*out = nil
	engine, err := engineOf(h)
	if err != nil {
		setError(errOut, err)
		return -1
	}
	data, err := json.Marshal(engine.Stack())
	if err != nil {
		setError(errOut, err)
		return -1
	}
	*out = C.CString(string(data))
	return 0
}

// fengine_set_stack_json replaces the stack from JSON in the form /stack and
// the preset files use. A query in flight finishes on the old stack. It
// returns 0 on success and -1 on failure, leaving the old stack in place.
//
//export fengine_set_stack_json
func fengine_set_stack_json(h *C.fengine_handle, stackJSON *C.char, errOut **C.char) (ret C.int) {
	defer recoverInt(errOut, &ret)
	if stackJSON == nil {
		setError(errOut, fmt.Errorf("fengine: stack JSON is NULL"))
		return -1
	}
	engine, err := engineOf(h)
	if err != nil {
		setError(errOut, err)
		return -1
	}
	var layers []fengine.Layer
	if err := json.Unmarshal([]byte(C.GoString(stackJSON)), &layers); err != nil {
		setError(errOut, fmt.Errorf("fengine: stack JSON: %w", err))
		return -1
	}
	if err := engine.SetStack(layers); err != nil {
		setError(errOut, err)
		return -1
	}
	return 0
}

// fengine_world_digest writes a stable 64-bit digest of the world bytes in the
// artifact to *out. A client that parses the same YAEE file can compare digests
// and refuse a mismatch.
//
//export fengine_world_digest
func fengine_world_digest(h *C.fengine_handle, out *C.ulonglong, errOut **C.char) (ret C.int) {
	defer recoverInt(errOut, &ret)
	if out == nil {
		setError(errOut, fmt.Errorf("fengine: world digest out-parameter is NULL"))
		return -1
	}
	engine, err := engineOf(h)
	if err != nil {
		setError(errOut, err)
		return -1
	}
	*out = C.ulonglong(engine.WorldDigest())
	return 0
}

// fengine_info writes the oracle records at a point to *out and their count to
// *count. The array is freed with fengine_records_free. It returns 0 on
// success and -1 on failure; on failure *out is NULL and *count is 0.
//
//export fengine_info
func fengine_info(h *C.fengine_handle, x, y, z, depthKm, spacingKm C.double, out **C.fengine_record, count *C.size_t, errOut **C.char) (ret C.int) {
	defer recoverInt(errOut, &ret)
	if out == nil || count == nil {
		setError(errOut, fmt.Errorf("fengine: info out-parameters are NULL"))
		return -1
	}
	*out, *count = nil, 0
	engine, err := engineOf(h)
	if err != nil {
		setError(errOut, err)
		return -1
	}
	q, err := queryPoint(x, y, z, depthKm, spacingKm)
	if err != nil {
		setError(errOut, err)
		return -1
	}
	records, n, err := recordsToC(engine.Info(q).Infos)
	if err != nil {
		setError(errOut, err)
		return -1
	}
	*out, *count = records, n
	return 0
}

// recordsToC copies records into C memory. Every string is separately
// malloc'd so fengine_records_free can release them one by one.
func recordsToC(infos []fengine.Record) (*C.fengine_record, C.size_t, error) {
	if len(infos) == 0 {
		return nil, 0, nil
	}
	mem := C.calloc(C.size_t(len(infos)), C.size_t(unsafe.Sizeof(C.fengine_record{})))
	if mem == nil {
		return nil, 0, fmt.Errorf("fengine: out of memory")
	}
	records := unsafe.Slice((*C.fengine_record)(mem), len(infos))
	for i, info := range infos {
		records[i].source = C.CString(info.Source)
		records[i].class_name = C.CString(info.Class)
		records[i].kind = C.int(info.Kind)
		records[i].value = C.double(info.Value)
		if info.Label != "" {
			records[i].label = C.CString(info.Label)
		}
		records[i].depth_km = C.double(info.DepthKm)
		if len(info.Evidence) > 0 {
			evidence := (**C.char)(C.calloc(C.size_t(len(info.Evidence)), C.size_t(unsafe.Sizeof((*C.char)(nil)))))
			if evidence == nil {
				return nil, 0, fmt.Errorf("fengine: out of memory")
			}
			names := unsafe.Slice(evidence, len(info.Evidence))
			for j, text := range info.Evidence {
				names[j] = C.CString(text)
			}
			records[i].evidence = evidence
			records[i].evidence_count = C.size_t(len(info.Evidence))
		}
	}
	return (*C.fengine_record)(mem), C.size_t(len(infos)), nil
}

// fengine_records_free releases an array from fengine_info. It is safe on
// NULL.
//
//export fengine_records_free
func fengine_records_free(records *C.fengine_record, count C.size_t) {
	defer discardPanic()
	if records == nil {
		return
	}
	for _, record := range unsafe.Slice(records, int(count)) {
		C.free(unsafe.Pointer(record.source))
		C.free(unsafe.Pointer(record.class_name))
		C.free(unsafe.Pointer(record.label))
		if record.evidence != nil {
			for _, text := range unsafe.Slice(record.evidence, int(record.evidence_count)) {
				C.free(unsafe.Pointer(text))
			}
			C.free(unsafe.Pointer(record.evidence))
		}
	}
	C.free(unsafe.Pointer(records))
}

// fengine_regions extracts the connected regions of one potential class above
// threshold and writes them to *out with their count in *count. spacingKm is
// the raster cell spacing (0 uses the world's mean sample spacing) and depthKm
// is where potentials are queried. The array is freed with
// fengine_regions_free. It returns 0 on success and -1 on failure.
//
//export fengine_regions
func fengine_regions(h *C.fengine_handle, className *C.char, threshold, spacingKm, depthKm C.double, out **C.fengine_region, count *C.size_t, errOut **C.char) (ret C.int) {
	defer recoverInt(errOut, &ret)
	if out == nil || count == nil {
		setError(errOut, fmt.Errorf("fengine: regions out-parameters are NULL"))
		return -1
	}
	*out, *count = nil, 0
	engine, err := engineOf(h)
	if err != nil {
		setError(errOut, err)
		return -1
	}
	if className == nil {
		setError(errOut, fmt.Errorf("fengine: regions class is NULL"))
		return -1
	}
	for _, v := range []C.double{threshold, spacingKm, depthKm} {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			setError(errOut, fmt.Errorf("fengine: threshold, spacing, and depth must be finite"))
			return -1
		}
	}
	regions := engine.Regions(C.GoString(className), float64(threshold), float64(spacingKm), float64(depthKm))
	regionsC, n, err := regionsToC(regions)
	if err != nil {
		setError(errOut, err)
		return -1
	}
	*out, *count = regionsC, n
	return 0
}

// regionsToC copies regions into C memory.
func regionsToC(regions []fengine.Region) (*C.fengine_region, C.size_t, error) {
	if len(regions) == 0 {
		return nil, 0, nil
	}
	mem := C.calloc(C.size_t(len(regions)), C.size_t(unsafe.Sizeof(C.fengine_region{})))
	if mem == nil {
		return nil, 0, fmt.Errorf("fengine: out of memory")
	}
	out := unsafe.Slice((*C.fengine_region)(mem), len(regions))
	for i, region := range regions {
		out[i].class_name = C.CString(region.Class)
		out[i].id = C.CString(region.ID)
		out[i].lat = C.double(region.Lat)
		out[i].lon = C.double(region.Lon)
		out[i].radius_km = C.double(region.RadiusKm)
		out[i].area_km2 = C.double(region.AreaKm2)
		out[i].cells = C.longlong(region.Cells)
		out[i].peak = C.double(region.Peak)
		out[i].mean = C.double(region.Mean)
	}
	return (*C.fengine_region)(mem), C.size_t(len(regions)), nil
}

// fengine_regions_free releases an array from fengine_regions. It is safe on
// NULL.
//
//export fengine_regions_free
func fengine_regions_free(regions *C.fengine_region, count C.size_t) {
	defer discardPanic()
	if regions == nil {
		return
	}
	for _, region := range unsafe.Slice(regions, int(count)) {
		C.free(unsafe.Pointer(region.class_name))
		C.free(unsafe.Pointer(region.id))
	}
	C.free(unsafe.Pointer(regions))
}

// fengine_classes writes the stack's oracle class names to *out and their
// count to *count. The array is freed with fengine_strings_free. It returns 0
// on success and -1 on failure.
//
//export fengine_classes
func fengine_classes(h *C.fengine_handle, out ***C.char, count *C.size_t, errOut **C.char) (ret C.int) {
	defer recoverInt(errOut, &ret)
	if out == nil || count == nil {
		setError(errOut, fmt.Errorf("fengine: classes out-parameters are NULL"))
		return -1
	}
	*out, *count = nil, 0
	engine, err := engineOf(h)
	if err != nil {
		setError(errOut, err)
		return -1
	}
	classes := engine.Classes()
	if len(classes) == 0 {
		return 0
	}
	mem := C.calloc(C.size_t(len(classes)), C.size_t(unsafe.Sizeof((*C.char)(nil))))
	if mem == nil {
		setError(errOut, fmt.Errorf("fengine: out of memory"))
		return -1
	}
	names := unsafe.Slice((**C.char)(mem), len(classes))
	for i, name := range classes {
		names[i] = C.CString(name)
	}
	*out, *count = (**C.char)(mem), C.size_t(len(classes))
	return 0
}

// fengine_strings_free releases an array from fengine_classes. It is safe on
// NULL.
//
//export fengine_strings_free
func fengine_strings_free(names **C.char, count C.size_t) {
	defer discardPanic()
	if names == nil {
		return
	}
	for _, name := range unsafe.Slice(names, int(count)) {
		C.free(unsafe.Pointer(name))
	}
	C.free(unsafe.Pointer(names))
}
