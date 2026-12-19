// SPDX-License-Identifier: AGPL-3.0-or-later

package fengine

import (
	"fmt"

	"github.com/maloquacious/yaee"
)

// Kind says whether an oracle record is known or inferred.
type Kind uint8

const (
	// Fact is something the model knows: a base-world attribute, or a layer
	// acting at the point.
	Fact Kind = iota
	// Potential is something the model infers: a class and an intensity from
	// 0 to 1.
	Potential
)

// String returns the kind's name.
func (k Kind) String() string {
	if k == Potential {
		return "potential"
	}
	return "fact"
}

// MarshalText makes a Kind a JSON string.
func (k Kind) MarshalText() ([]byte, error) { return []byte(k.String()), nil }

// UnmarshalText reads a kind name.
func (k *Kind) UnmarshalText(text []byte) error {
	switch string(text) {
	case "fact":
		*k = Fact
	case "potential":
		*k = Potential
	default:
		return fmt.Errorf("unknown kind %q; kinds are fact and potential", text)
	}
	return nil
}

// Record is one oracle record at a point and depth.
type Record struct {
	// Source is "world" or a registered layer type name.
	Source string `json:"source"`
	// Class names what the record is about, such as "crust_type" or "karst".
	Class string `json:"class"`
	// Kind says whether Value is known or inferred.
	Kind Kind `json:"kind"`
	// Value is the attribute's value for a fact, or 0 to 1 for a potential.
	Value float64 `json:"value"`
	// Label is an optional name for a fact's value, such as "continental".
	Label string `json:"label,omitempty"`
	// DepthKm is the depth the record describes: 0 is the surface.
	DepthKm float64 `json:"depth_km"`
	// Evidence holds stable names of what the record was derived from.
	Evidence []string `json:"evidence,omitempty"`
}

// Report is the oracle answer at one query: world facts first, then layers in
// stack order.
type Report struct {
	// Infos holds the records in reporting order.
	Infos []Record `json:"infos"`
}

// InfoFeature is a Feature that also reports information at a point. The
// composer collects it in Info; a Feature that does not implement it
// contributes only topology.
type InfoFeature interface {
	Feature

	// Info returns the records at q, in the layer's own order. Source may be
	// left empty for the composer to fill with the layer's name, and DepthKm
	// should be the depth each record describes.
	Info(q Query, env *Env) []Record
}

// ClassFeature is an InfoFeature that declares the classes it can report, in a
// stable order. A client uses the order to name the classes a packed tile
// carries.
type ClassFeature interface {
	InfoFeature

	// Classes returns the class names, in output order.
	Classes() []string
}

// WorldInfo returns the base-world facts at q: the crust type, plate, and
// elevation. They describe the surface sample above the queried point, which
// the evidence says; at depth 0 that is the point itself.
func WorldInfo(env *Env, q Query) []Record {
	if env == nil || env.World == nil {
		return nil
	}
	evidence := []string{"surface"}
	infos := make([]Record, 0, 3)
	if crust, ok := env.Categorical(q.P, yaee.AttrCrustType); ok {
		label := "oceanic"
		if crust == yaee.CrustContinental {
			label = "continental"
		}
		infos = append(infos, Record{
			Source: "world", Class: yaee.AttrCrustType, Kind: Fact,
			Value: float64(crust), Label: label, DepthKm: q.Depth, Evidence: evidence,
		})
	}
	if plate := env.World.Attribute(yaee.AttrPlate); plate != nil && plate.Type == yaee.Int32 && plate.Components == 1 {
		if at := env.NearestSample(q.P); at >= 0 && at < len(plate.Int32s) {
			infos = append(infos, Record{
				Source: "world", Class: yaee.AttrPlate, Kind: Fact,
				Value: float64(plate.Int32s[at]), DepthKm: q.Depth, Evidence: evidence,
			})
		}
	}
	if elevation, ok := env.Scalar(q.P, yaee.AttrElevation); ok {
		infos = append(infos, Record{
			Source: "world", Class: yaee.AttrElevation, Kind: Fact,
			Value: elevation, DepthKm: q.Depth, Evidence: evidence,
		})
	}
	return infos
}

// Info returns the oracle records at q: the base-world facts, then each acting
// layer's information in stack order. Weight and mode do not apply: they are
// topology dials. A layer out of band or outside its bounds contributes
// nothing, exactly as in Z.
func (c *Composer) Info(q Query, env *Env) Report {
	report := Report{Infos: WorldInfo(env, q)}
	for _, e := range c.entries {
		if !e.evaluate(q) {
			continue
		}
		info, ok := e.Feature.(InfoFeature)
		if !ok {
			continue
		}
		for _, record := range info.Info(q, env) {
			if record.Source == "" {
				record.Source = e.Feature.Name()
			}
			if record.Kind == Potential {
				record.Value = min(1, max(0, record.Value))
			}
			report.Infos = append(report.Infos, record)
		}
	}
	return report
}
