// SPDX-License-Identifier: AGPL-3.0-or-later

// Package weather drives PlaSiC, a C11 GCM derived from PlaSim, over a yaee
// world.
//
// WriteSurface regrids a per-sample elevation attribute to PlaSiC's Gaussian
// grid and writes its eight cold-start NetCDF surface files. AttachClimate
// reads PlaSiC's monthly NetCDF output and attaches the final year's monthly
// means, annual means, and the temperature/precipitation/runoff attributes the
// erosion and simulation stages consume.
//
// This module is separate from the root yaee module and changes neither the
// generator nor its datafile format.
package weather
