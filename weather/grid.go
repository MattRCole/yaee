// SPDX-License-Identifier: AGPL-3.0-or-later

package weather

import (
	"fmt"
	"path/filepath"

	"github.com/mattrcole/yaee/internal/climate"
)

// WriteClimateGrid reads the final complete calendar year of PlaSiC's monthly
// tas, pr, ua, and va output and writes the portable native climate grid into
// dir as specified in docs/world-directory.md section 8. ua and va use the
// lowest atmospheric level.
func WriteClimateGrid(monthlyDir, dir string) error {
	if monthlyDir == "" {
		return fmt.Errorf("weather: monthly output directory is required")
	}
	if dir == "" {
		return fmt.Errorf("weather: climate grid directory is required")
	}
	tasFile, err := ncOpen(filepath.Join(monthlyDir, "tas.nc"))
	if err != nil {
		return fmt.Errorf("weather: %w", err)
	}
	lat, _, err := tasFile.readVarDouble("lat")
	if err != nil {
		tasFile.close()
		return fmt.Errorf("weather: read lat: %w", err)
	}
	lon, _, err := tasFile.readVarDouble("lon")
	if err != nil {
		tasFile.close()
		return fmt.Errorf("weather: read lon: %w", err)
	}
	tasFile.close()
	nlat, nlon := len(lat), len(lon)
	if nlat < 2 || nlon < 2 {
		return fmt.Errorf("weather: invalid monthly grid %dx%d", nlat, nlon)
	}
	tas, err := readPlaSiCMonthly(monthlyDir, "tas", nlat, nlon, false)
	if err != nil {
		return err
	}
	pr, err := readPlaSiCMonthly(monthlyDir, "pr", nlat, nlon, false)
	if err != nil {
		return err
	}
	ua, err := readPlaSiCMonthly(monthlyDir, "ua", nlat, nlon, true)
	if err != nil {
		return err
	}
	va, err := readPlaSiCMonthly(monthlyDir, "va", nlat, nlon, true)
	if err != nil {
		return err
	}
	cells := nlat * nlon
	tasMonthly := make([]float64, cells*12)
	prMonthly := make([]float64, cells*12)
	uaMonthly := make([]float64, cells*12)
	vaMonthly := make([]float64, cells*12)
	for m := 0; m < 12; m++ {
		for cell := 0; cell < cells; cell++ {
			tasMonthly[cell*12+m] = tas[m*cells+cell]
			prMonthly[cell*12+m] = pr[m*cells+cell]
			uaMonthly[cell*12+m] = ua[m*cells+cell]
			vaMonthly[cell*12+m] = va[m*cells+cell]
		}
	}
	return climate.Write(dir, &climate.Grid{
		Lat:             lat,
		Lon:             lon,
		TasMonthly:      tasMonthly,
		PrMonthly:       prMonthly,
		UaLowestMonthly: uaMonthly,
		VaLowestMonthly: vaMonthly,
	})
}
