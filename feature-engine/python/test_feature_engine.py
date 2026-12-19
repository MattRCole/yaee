# SPDX-License-Identifier: AGPL-3.0-or-later
"""Round-trip tests for the ctypes binding.

The test builds the cgo shared library from feature-engine/capi, packs the
repository's example world into an artifact, and queries it. It skips when
there is no Go toolchain or cgo is disabled.
"""

from __future__ import annotations

import concurrent.futures
import json
import math
import os
import shutil
import struct
import subprocess
import tempfile
import unittest
from pathlib import Path

from feature_engine import Engine, FeatureEngineError, direction

HERE = Path(__file__).resolve().parent
FEATURE_ENGINE = HERE.parent
REPO = FEATURE_ENGINE.parent
WORLD = REPO / "testdata" / "example.yaee"
CAPI = FEATURE_ENGINE / "capi"

GO = os.environ.get("GO") or shutil.which("go")

STACK = [
    {"type": "broad_uplift", "enabled": True, "weight": 1, "seed": 42},
    {"type": "ore_system", "enabled": True, "weight": 1, "seed": 43},
    {"type": "cave_system", "enabled": True, "weight": 1, "seed": 44},
]


def _artifact_bytes(world: bytes, stack: list[dict]) -> bytes:
    """Pack a world and a stack in the version 1 artifact layout."""
    stack_json = json.dumps(stack, separators=(",", ":")).encode()
    header = b"FENG" + struct.pack("<III", 1, 0, len(stack_json))
    return header + stack_json + struct.pack("<Q", len(world)) + world


def _cgo_enabled() -> bool:
    if not GO:
        return False
    proc = subprocess.run(
        [GO, "env", "CGO_ENABLED"], capture_output=True, text=True, check=False
    )
    return proc.stdout.strip() == "1"


@unittest.skipUnless(GO, "the Go toolchain is not on PATH (set GO to point at it)")
@unittest.skipUnless(_cgo_enabled(), "cgo is disabled in the Go environment")
class EngineTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls.tmp = tempfile.TemporaryDirectory(prefix="feature-engine-")
        cls.addClassCleanup(cls.tmp.cleanup)
        tmp = Path(cls.tmp.name)
        cls.library = tmp / "libfeature_engine.so"
        build = subprocess.run(
            [GO, "build", "-buildmode=c-shared", "-o", os.fspath(cls.library), "."],
            cwd=CAPI,
            capture_output=True,
            text=True,
            check=False,
        )
        if build.returncode != 0:
            raise RuntimeError(f"building the C API failed:\n{build.stderr}")
        cls.artifact = tmp / "artifact.yaee"
        cls.artifact.write_bytes(_artifact_bytes(WORLD.read_bytes(), STACK))
        cls.engine = Engine.open(cls.artifact, library=cls.library)
        cls.addClassCleanup(cls.engine.close)

    def test_direction(self) -> None:
        x, y, z = direction(0, 0)
        self.assertAlmostEqual(x, 1)
        self.assertAlmostEqual(y, 0)
        self.assertAlmostEqual(z, 0)

    def test_height_is_finite_and_deterministic(self) -> None:
        first = self.engine.height(0, 0)
        self.assertTrue(math.isfinite(first))
        self.assertEqual(first, self.engine.height(0, 0))

    def test_height_is_thread_safe(self) -> None:
        want = self.engine.height(10, 20)
        with concurrent.futures.ThreadPoolExecutor(max_workers=8) as pool:
            got = list(pool.map(lambda _: self.engine.height(10, 20), range(64)))
        self.assertEqual(got, [want] * len(got))

    def test_info_reports_facts_and_potentials(self) -> None:
        records = self.engine.info(0, 0)
        self.assertTrue(any(r.source == "world" and r.kind == "fact" for r in records))
        potentials = [r for r in records if r.kind == "potential"]
        self.assertTrue(potentials, "no potential records")
        self.assertTrue(all(0 <= r.value <= 1 for r in potentials))
        self.assertTrue(any(r.evidence for r in records))

    def test_regions_round_trip(self) -> None:
        regions = self.engine.regions("karst", threshold=0.0, spacing_km=2000)
        self.assertIsInstance(regions, list)
        self.assertTrue(regions, "the whole raster is above a zero threshold")
        for region in regions:
            self.assertTrue(region.id.startswith("karst#"))
            self.assertGreater(region.cells, 0)
            self.assertGreaterEqual(region.peak, region.mean)
            self.assertTrue(math.isfinite(region.area_km2))

    def test_classes(self) -> None:
        classes = self.engine.classes()
        self.assertIn("karst", classes)
        self.assertIn("porphyry", classes)
        self.assertEqual(len(classes), len(set(classes)), "classes repeat")

    def test_missing_artifact_reports_an_error(self) -> None:
        with self.assertRaises(FeatureEngineError):
            Engine.open(self.tmp.name + "/missing.yaee", library=self.library)


if __name__ == "__main__":
    unittest.main()
