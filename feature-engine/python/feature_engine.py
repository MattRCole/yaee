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

An :class:`Engine` is immutable after it is opened, so its query methods may
be called from many threads at once. Do not call :meth:`Engine.close` while
another thread is querying.
"""

from __future__ import annotations

import ctypes
import math
import os
from dataclasses import dataclass
from pathlib import Path

__all__ = [
    "Engine",
    "FeatureEngineError",
    "Record",
    "Region",
    "direction",
    "load_library",
]

_LIBRARY_ENV = "FEATURE_ENGINE_LIB"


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
    return lib


def _text(value: bytes | None) -> str | None:
    return None if value is None else value.decode("utf-8", "replace")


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
