// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

// ResourceKind names one consumable resource of a settlement. Every resource
// list in the simulation uses the fixed order food, water, fuel.
type ResourceKind string

// The resource kinds, in their fixed order everywhere.
const (
	ResourceFood  ResourceKind = "food"
	ResourceWater ResourceKind = "water"
	ResourceFuel  ResourceKind = "fuel"
)

// resourceKinds is the fixed resource order: food, water, fuel.
var resourceKinds = [...]ResourceKind{ResourceFood, ResourceWater, ResourceFuel}

// ResourceStock is one consumable stock of a settlement, in person-years.
type ResourceStock struct {
	Kind  ResourceKind `json:"kind"`
	Stock float64      `json:"stock_person_years"`
}

// isKnownResource reports whether k is one of ResourceFood, ResourceWater, or
// ResourceFuel.
func isKnownResource(k ResourceKind) bool {
	for _, known := range resourceKinds {
		if k == known {
			return true
		}
	}
	return false
}

// resourceStock returns the stock of kind in stocks, or 0 when it is absent.
func resourceStock(stocks []ResourceStock, kind ResourceKind) float64 {
	for _, s := range stocks {
		if s.Kind == kind {
			return s.Stock
		}
	}
	return 0
}

// resourceSet returns whether kinds contains kind.
func resourceSet(kinds []ResourceKind, kind ResourceKind) bool {
	for _, k := range kinds {
		if k == kind {
			return true
		}
	}
	return false
}

// newResourceStocks returns the three stocks in fixed order, valued by f.
func newResourceStocks(f func(ResourceKind) float64) []ResourceStock {
	out := make([]ResourceStock, len(resourceKinds))
	for i, kind := range resourceKinds {
		out[i] = ResourceStock{Kind: kind, Stock: f(kind)}
	}
	return out
}
