// SPDX-License-Identifier: AGPL-3.0-or-later

package fengine_test

import (
	"encoding/binary"
	"errors"
	"testing"

	"github.com/maloquacious/yaee/feature-engine"
)

// TestSentinelErrors checks that the documented errors wrap their sentinels,
// so a caller can test them with errors.Is.
func TestSentinelErrors(t *testing.T) {
	good, err := fengine.Artifact{World: []byte("world"), Stack: []fengine.Layer{{Type: "x"}}}.Encode()
	if err != nil {
		t.Fatal(err)
	}
	badVersion := append([]byte(nil), good...)
	binary.LittleEndian.PutUint32(badVersion[4:8], 99)
	badLength := append([]byte(nil), good...)
	binary.LittleEndian.PutUint32(badLength[12:16], 1<<20)

	cases := []struct {
		name string
		err  error
		want error
	}{
		{"not an artifact", func() error { _, err := fengine.Decode([]byte("junk")); return err }(), fengine.ErrNotArtifact},
		{"bad version", func() error { _, err := fengine.Decode(badVersion); return err }(), fengine.ErrUnsupportedVersion},
		{"truncated", func() error { _, err := fengine.Decode(good[:len(good)-1]); return err }(), fengine.ErrTruncated},
		{"trailing data", func() error { _, err := fengine.Decode(append(good, 0)); return err }(), fengine.ErrCorrupt},
		{"stack length past the data", func() error { _, err := fengine.Decode(badLength); return err }(), fengine.ErrTruncated},
		{"unknown mode", func() error { _, err := fengine.ParseMode("bogus"); return err }(), fengine.ErrUnknownMode},
		{"unknown feature", func() error {
			_, err := fengine.Build(nil, []fengine.Layer{{Type: "no_such_type", Enabled: true}})
			return err
		}(), fengine.ErrUnknownFeature},
	}
	for _, c := range cases {
		if c.err == nil {
			t.Errorf("%s: got no error", c.name)
			continue
		}
		if !errors.Is(c.err, c.want) {
			t.Errorf("%s: error %q does not wrap %q", c.name, c.err, c.want)
		}
	}
}
