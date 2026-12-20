# SPDX-License-Identifier: AGPL-3.0-or-later
"""ctypes binding for the feature-engine C API.

The C API is the cgo package ``feature-engine/capi``, built as a shared
library::

    go build -buildmode=c-shared -o libfeature_engine.so .

Point ``FEATURE_ENGINE_LIB`` at that library, or pass ``library=`` to
:meth:`Engine.open`.

Queries take a latitude and longitude in degrees, north and east positive,
and return the engine's answer at that direction. Depth is km below the
surface; spacing is the level of detail in km, 0 for the finest.

An :class:`Engine`'s query methods may be called from many threads at once.
:meth:`Engine.set_stack` may replace the stack between queries, and each query
reads one stack.
Do not call :meth:`Engine.close` while another thread is querying.
"""

from __future__ import annotations

import ctypes
import json
import math
import os
from dataclasses import dataclass
from pathlib import Path

__all__ = [
    "Contribution",
    "Engine",
    "FeatureEngineError",
    "Record",
    "Region",
    "direction",
    "load_library",
    "versions",
]

_LIBRARY_ENV = "FEATURE_ENGINE_LIB"

# _ABI_VERSION is the C ABI this binding was written for. The library reports
# its own and a mismatch is refused at load, so a stale .so fails clearly
# instead of misreading arguments.
_ABI_VERSION = 1


class FeatureEngineError(RuntimeError):
    """A query failed in the Go feature engine."""


class _Record(ctypes.Structure):
    _fields_ = [
        ("source", ctypes.c_char_p),
        ("class_name", ctypes.c_char_p),
        ("kind", ctypes.c_int),
        ("value", ctypes.c_double),
        ("label", ctypes.c_char_p),
        ("depth_km", ctypes.c_double),
        ("evidence", ctypes.POINTER(ctypes.c_char_p)),
        ("evidence_count", ctypes.c_size_t),
    ]


class _Region(ctypes.Structure):
    _fields_ = [
        ("class_name", ctypes.c_char_p),
        ("id", ctypes.c_char_p),
        ("lat", ctypes.c_double),
        ("lon", ctypes.c_double),
        ("radius_km", ctypes.c_double),
        ("area_km2", ctypes.c_double),
        ("cells", ctypes.c_longlong),
        ("peak", ctypes.c_double),
        ("mean", ctypes.c_double),
    ]


class _Contribution(ctypes.Structure):
    _fields_ = [
        ("index", ctypes.c_int),
        ("feature", ctypes.c_char_p),
        ("weight", ctypes.c_double),
        ("mode", ctypes.c_int),
        ("scale", ctypes.c_double),
        ("dz", ctypes.c_double),
        ("influence", ctypes.c_double),
    ]


@dataclass(frozen=True)
class Contribution:
    """One layer's effect at a point, in stack order."""

    index: int
    feature: str
    weight: float
    mode: str
    scale: float
    dz: float
    influence: float


@dataclass(frozen=True)
class Record:
    """One oracle record: a fact or a potential at a point and depth."""

    source: str
    class_name: str
    kind: str
    value: float
    label: str | None
    depth_km: float
    evidence: tuple[str, ...]


@dataclass(frozen=True)
class Region:
    """One connected region of a potential class above a threshold."""

    class_name: str
    id: str
    lat: float
    lon: float
    radius_km: float
    area_km2: float
    cells: int
    peak: float
    mean: float


def direction(lat_deg: float, lon_deg: float) -> tuple[float, float, float]:
    """Return the unit direction at a latitude and longitude in degrees.

    +y is east, +z is north, and longitude 0 is +x.
    """
    phi = math.radians(lat_deg)
    lam = math.radians(lon_deg)
    c = math.cos(phi)
    return c * math.cos(lam), c * math.sin(lam), math.sin(phi)


def load_library(path: str | os.PathLike[str] | None = None) -> ctypes.CDLL:
    """Load the shared library and declare its prototypes.

    ``path`` defaults to ``$FEATURE_ENGINE_LIB``. A file named
    ``libfeature_engine.so`` next to this module is tried last.
    """
    if path is None:
        path = os.environ.get(_LIBRARY_ENV)
    if path is None:
        beside = Path(__file__).resolve().with_name("libfeature_engine.so")
        if not beside.exists():
            raise FeatureEngineError(
                f"no feature-engine library: set ${_LIBRARY_ENV} or pass library="
            )
        path = beside
    lib = ctypes.CDLL(os.fspath(path))

    lib.fengine_artifact_open.argtypes = [ctypes.c_char_p, ctypes.POINTER(ctypes.c_void_p)]
    lib.fengine_artifact_open.restype = ctypes.c_void_p
    lib.fengine_handle_free.argtypes = [ctypes.c_void_p]
    lib.fengine_handle_free.restype = None
    lib.fengine_string_free.argtypes = [ctypes.c_void_p]
    lib.fengine_string_free.restype = None
    lib.fengine_height.argtypes = [
        ctypes.c_void_p,
        ctypes.c_double,
        ctypes.c_double,
        ctypes.c_double,
        ctypes.c_double,
        ctypes.c_double,
        ctypes.POINTER(ctypes.c_double),
        ctypes.POINTER(ctypes.c_void_p),
    ]
    lib.fengine_height.restype = ctypes.c_int
    lib.fengine_elevation.argtypes = [
        ctypes.c_void_p,
        ctypes.c_double,
        ctypes.c_double,
        ctypes.c_double,
        ctypes.c_double,
        ctypes.c_double,
        ctypes.POINTER(ctypes.c_double),
        ctypes.POINTER(ctypes.c_void_p),
    ]
    lib.fengine_elevation.restype = ctypes.c_int
    lib.fengine_base_elevation.argtypes = [
        ctypes.c_void_p,
        ctypes.c_double,
        ctypes.c_double,
        ctypes.c_double,
        ctypes.c_double,
        ctypes.c_double,
        ctypes.POINTER(ctypes.c_double),
        ctypes.POINTER(ctypes.c_void_p),
    ]
    lib.fengine_base_elevation.restype = ctypes.c_int
    lib.fengine_surface.argtypes = [
        ctypes.c_void_p,
        ctypes.POINTER(ctypes.c_double),
        ctypes.c_size_t,
        ctypes.c_double,
        ctypes.c_double,
        ctypes.POINTER(ctypes.c_double),
        ctypes.POINTER(ctypes.c_double),
        ctypes.POINTER(ctypes.c_double),
        ctypes.POINTER(ctypes.c_void_p),
    ]
    lib.fengine_surface.restype = ctypes.c_int
    lib.fengine_info.argtypes = [
        ctypes.c_void_p,
        ctypes.c_double,
        ctypes.c_double,
        ctypes.c_double,
        ctypes.c_double,
        ctypes.c_double,
        ctypes.POINTER(ctypes.POINTER(_Record)),
        ctypes.POINTER(ctypes.c_size_t),
        ctypes.POINTER(ctypes.c_void_p),
    ]
    lib.fengine_info.restype = ctypes.c_int
    lib.fengine_records_free.argtypes = [ctypes.POINTER(_Record), ctypes.c_size_t]
    lib.fengine_records_free.restype = None
    lib.fengine_contributions.argtypes = [
        ctypes.c_void_p,
        ctypes.c_double,
        ctypes.c_double,
        ctypes.c_double,
        ctypes.c_double,
        ctypes.c_double,
        ctypes.POINTER(ctypes.POINTER(_Contribution)),
        ctypes.POINTER(ctypes.c_size_t),
        ctypes.POINTER(ctypes.c_void_p),
    ]
    lib.fengine_contributions.restype = ctypes.c_int
    lib.fengine_contributions_free.argtypes = [
        ctypes.POINTER(_Contribution), ctypes.c_size_t
    ]
    lib.fengine_contributions_free.restype = None
    lib.fengine_regions.argtypes = [
        ctypes.c_void_p,
        ctypes.c_char_p,
        ctypes.c_double,
        ctypes.c_double,
        ctypes.c_double,
        ctypes.POINTER(ctypes.POINTER(_Region)),
        ctypes.POINTER(ctypes.c_size_t),
        ctypes.POINTER(ctypes.c_void_p),
    ]
    lib.fengine_regions.restype = ctypes.c_int
    lib.fengine_regions_free.argtypes = [ctypes.POINTER(_Region), ctypes.c_size_t]
    lib.fengine_regions_free.restype = None
    lib.fengine_classes.argtypes = [
        ctypes.c_void_p,
        ctypes.POINTER(ctypes.POINTER(ctypes.c_char_p)),
        ctypes.POINTER(ctypes.c_size_t),
        ctypes.POINTER(ctypes.c_void_p),
    ]
    lib.fengine_classes.restype = ctypes.c_int
    lib.fengine_strings_free.argtypes = [ctypes.POINTER(ctypes.c_char_p), ctypes.c_size_t]
    lib.fengine_strings_free.restype = None
    lib.fengine_stack_json.argtypes = [
        ctypes.c_void_p, ctypes.POINTER(ctypes.c_void_p), ctypes.POINTER(ctypes.c_void_p)
    ]
    lib.fengine_stack_json.restype = ctypes.c_int
    lib.fengine_set_stack_json.argtypes = [
        ctypes.c_void_p, ctypes.c_char_p, ctypes.POINTER(ctypes.c_void_p)
    ]
    lib.fengine_set_stack_json.restype = ctypes.c_int
    lib.fengine_world_digest.argtypes = [
        ctypes.c_void_p, ctypes.POINTER(ctypes.c_ulonglong), ctypes.POINTER(ctypes.c_void_p)
    ]
    lib.fengine_world_digest.restype = ctypes.c_int
    lib.fengine_abi_version.argtypes = []
    lib.fengine_abi_version.restype = ctypes.c_int
    lib.fengine_artifact_version.argtypes = []
    lib.fengine_artifact_version.restype = ctypes.c_int
    # Refuse a stale library instead of misreading its arguments.
    try:
        abi = lib.fengine_abi_version()
    except AttributeError as error:
        raise FeatureEngineError(
            "the library predates the version handshake; rebuild it from feature-engine/capi"
        ) from error
    if abi != _ABI_VERSION:
        raise FeatureEngineError(
            f"the library's C ABI is version {abi}, but this binding is for "
            f"{_ABI_VERSION}; rebuild one of them"
        )
    return lib


def _text(value: bytes | None) -> str | None:
    return None if value is None else value.decode("utf-8", "replace")


def versions(library: str | os.PathLike[str] | None = None) -> dict[str, int]:
    """Return the library's C ABI and artifact format versions."""
    lib = load_library(library)
    return {"abi": lib.fengine_abi_version(), "artifact": lib.fengine_artifact_version()}


class Engine:
    """A packed artifact opened for queries.

    Use :meth:`open` and the context manager, or call :meth:`close` yourself.
    """

    def __init__(self, lib: ctypes.CDLL, handle: int) -> None:
        self._lib = lib
        self._handle = handle

    @classmethod
    def open(
        cls,
        artifact_path: str | os.PathLike[str],
        library: str | os.PathLike[str] | None = None,
    ) -> "Engine":
        """Open a packed artifact file."""
        lib = load_library(library)
        err = ctypes.c_void_p()
        handle = lib.fengine_artifact_open(os.fsencode(artifact_path), ctypes.byref(err))
        if not handle:
            raise FeatureEngineError(_error_text(lib, err))
        return cls(lib, handle)

    def close(self) -> None:
        """Free the handle. It is safe to call more than once."""
        if self._handle is not None:
            self._lib.fengine_handle_free(self._handle)
            self._handle = None

    def __enter__(self) -> "Engine":
        return self

    def __exit__(self, *exc_info: object) -> None:
        self.close()

    def _require_handle(self) -> int:
        if self._handle is None:
            raise FeatureEngineError("the engine is closed")
        return self._handle

    def height(
        self,
        lat_deg: float,
        lon_deg: float,
        depth_km: float = 0.0,
        spacing_km: float = 0.0,
    ) -> float:
        """Return the composed height modifier at a point, in km."""
        x, y, z = direction(lat_deg, lon_deg)
        out = ctypes.c_double()
        err = ctypes.c_void_p()
        code = self._lib.fengine_height(
            self._require_handle(), x, y, z, depth_km, spacing_km, ctypes.byref(out), ctypes.byref(err)
        )
        _check(self._lib, code, err)
        return out.value

    def elevation(
        self,
        lat_deg: float,
        lon_deg: float,
        depth_km: float = 0.0,
        spacing_km: float = 0.0,
    ) -> float:
        """Return the final surface elevation at a point, in km.

        It is the base world's elevation plus the composed height modifier,
        the quantity a tile draws.
        """
        x, y, z = direction(lat_deg, lon_deg)
        out = ctypes.c_double()
        err = ctypes.c_void_p()
        code = self._lib.fengine_elevation(
            self._require_handle(), x, y, z, depth_km, spacing_km, ctypes.byref(out), ctypes.byref(err)
        )
        _check(self._lib, code, err)
        return out.value

    def base_elevation(
        self,
        lat_deg: float,
        lon_deg: float,
        depth_km: float = 0.0,
        spacing_km: float = 0.0,
    ) -> float:
        """Return the base world's elevation at a point, in km, before the stack."""
        x, y, z = direction(lat_deg, lon_deg)
        out = ctypes.c_double()
        err = ctypes.c_void_p()
        code = self._lib.fengine_base_elevation(
            self._require_handle(), x, y, z, depth_km, spacing_km, ctypes.byref(out), ctypes.byref(err)
        )
        _check(self._lib, code, err)
        return out.value

    def surface(
        self,
        points,
        depth_km: float = 0.0,
        spacing_km: float = 0.0,
    ) -> tuple[list[float], list[float], list[float]]:
        """Return (base, dz, height) for each (lat, lon) point, in km.

        ``height`` is ``base + dz``. This is the batch primitive: one call for
        the whole array instead of one per point.
        """
        points = list(points)
        n = len(points)
        if n == 0:
            return [], [], []
        dirs = (ctypes.c_double * (3 * n))()
        for i, (lat, lon) in enumerate(points):
            x, y, z = direction(lat, lon)
            dirs[3 * i], dirs[3 * i + 1], dirs[3 * i + 2] = x, y, z
        base = (ctypes.c_double * n)()
        dz = (ctypes.c_double * n)()
        height = (ctypes.c_double * n)()
        err = ctypes.c_void_p()
        code = self._lib.fengine_surface(
            self._require_handle(), dirs, n, depth_km, spacing_km,
            base, dz, height, ctypes.byref(err)
        )
        _check(self._lib, code, err)
        return list(base), list(dz), list(height)

    def info(
        self,
        lat_deg: float,
        lon_deg: float,
        depth_km: float = 0.0,
        spacing_km: float = 0.0,
    ) -> list[Record]:
        """Return the oracle records at a point: world facts, then layers."""
        x, y, z = direction(lat_deg, lon_deg)
        out = ctypes.POINTER(_Record)()
        count = ctypes.c_size_t()
        err = ctypes.c_void_p()
        code = self._lib.fengine_info(
            self._require_handle(),
            x,
            y,
            z,
            depth_km,
            spacing_km,
            ctypes.byref(out),
            ctypes.byref(count),
            ctypes.byref(err),
        )
        _check(self._lib, code, err)
        try:
            records = []
            for i in range(count.value):
                raw = out[i]
                evidence = tuple(
                    _text(raw.evidence[j]) for j in range(raw.evidence_count)
                )
                records.append(
                    Record(
                        source=_text(raw.source) or "",
                        class_name=_text(raw.class_name) or "",
                        kind={0: "fact", 1: "potential"}.get(raw.kind, str(raw.kind)),
                        value=raw.value,
                        label=_text(raw.label),
                        depth_km=raw.depth_km,
                        evidence=evidence,
                    )
                )
            return records
        finally:
            self._lib.fengine_records_free(out, count)

    def contributions(
        self,
        lat_deg: float,
        lon_deg: float,
        depth_km: float = 0.0,
        spacing_km: float = 0.0,
    ) -> list[Contribution]:
        """Return the layers that acted at a point, in stack order."""
        x, y, z = direction(lat_deg, lon_deg)
        out = ctypes.POINTER(_Contribution)()
        count = ctypes.c_size_t()
        err = ctypes.c_void_p()
        code = self._lib.fengine_contributions(
            self._require_handle(), x, y, z, depth_km, spacing_km,
            ctypes.byref(out), ctypes.byref(count), ctypes.byref(err)
        )
        _check(self._lib, code, err)
        try:
            return [
                Contribution(
                    index=out[i].index,
                    feature=_text(out[i].feature) or "",
                    weight=out[i].weight,
                    mode="attenuate" if out[i].mode else "add",
                    scale=out[i].scale,
                    dz=out[i].dz,
                    influence=out[i].influence,
                )
                for i in range(count.value)
            ]
        finally:
            self._lib.fengine_contributions_free(out, count)

    def regions(
        self,
        class_name: str,
        threshold: float = 0.5,
        spacing_km: float = 0.0,
        depth_km: float = 0.0,
    ) -> list[Region]:
        """Extract the connected regions of one potential class above a threshold.

        ``spacing_km`` sizes the latitude/longitude raster and is the query's
        level of detail; 0 uses the world's mean sample spacing.
        """
        out = ctypes.POINTER(_Region)()
        count = ctypes.c_size_t()
        err = ctypes.c_void_p()
        code = self._lib.fengine_regions(
            self._require_handle(),
            class_name.encode(),
            threshold,
            spacing_km,
            depth_km,
            ctypes.byref(out),
            ctypes.byref(count),
            ctypes.byref(err),
        )
        _check(self._lib, code, err)
        try:
            return [
                Region(
                    class_name=_text(out[i].class_name) or "",
                    id=_text(out[i].id) or "",
                    lat=out[i].lat,
                    lon=out[i].lon,
                    radius_km=out[i].radius_km,
                    area_km2=out[i].area_km2,
                    cells=out[i].cells,
                    peak=out[i].peak,
                    mean=out[i].mean,
                )
                for i in range(count.value)
            ]
        finally:
            self._lib.fengine_regions_free(out, count)

    def classes(self) -> list[str]:
        """Return the oracle class names the stack declares, in stack order."""
        out = ctypes.POINTER(ctypes.c_char_p)()
        count = ctypes.c_size_t()
        err = ctypes.c_void_p()
        code = self._lib.fengine_classes(
            self._require_handle(), ctypes.byref(out), ctypes.byref(count), ctypes.byref(err)
        )
        _check(self._lib, code, err)
        try:
            return [_text(out[i]) or "" for i in range(count.value)]
        finally:
            self._lib.fengine_strings_free(out, count)

    def stack(self) -> list[dict]:
        """Return the current stack as plain JSON objects."""
        out = ctypes.c_void_p()
        err = ctypes.c_void_p()
        code = self._lib.fengine_stack_json(
            self._require_handle(), ctypes.byref(out), ctypes.byref(err)
        )
        _check(self._lib, code, err)
        try:
            return json.loads(ctypes.string_at(out.value))
        finally:
            self._lib.fengine_string_free(out)

    def set_stack(self, layers) -> None:
        """Replace the stack. A bad stack raises and leaves the old one in place."""
        err = ctypes.c_void_p()
        code = self._lib.fengine_set_stack_json(
            self._require_handle(), json.dumps(layers).encode(), ctypes.byref(err)
        )
        _check(self._lib, code, err)

    def world_digest(self) -> int:
        """Return a stable 64-bit digest of the world bytes in the artifact."""
        out = ctypes.c_ulonglong()
        err = ctypes.c_void_p()
        code = self._lib.fengine_world_digest(
            self._require_handle(), ctypes.byref(out), ctypes.byref(err)
        )
        _check(self._lib, code, err)
        return out.value


def _error_text(lib: ctypes.CDLL, err: ctypes.c_void_p) -> str:
    if not err.value:
        return "the feature engine failed without a message"
    try:
        return ctypes.string_at(err.value).decode("utf-8", "replace")
    finally:
        lib.fengine_string_free(err)


def _check(lib: ctypes.CDLL, code: int, err: ctypes.c_void_p) -> None:
    if code != 0:
        raise FeatureEngineError(_error_text(lib, err))
