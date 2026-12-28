// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

// Time is a simulation instant in days since the start of the world.
type Time int64

const (
	// Day is one day of simulation time.
	Day Time = 1
	// DaysPerYear is the number of days in a simulated year.
	DaysPerYear = 365
	// Year is one simulated year.
	Year Time = Time(DaysPerYear)
)
