// SPDX-License-Identifier: AGPL-3.0-or-later

package fengine

import (
	"bytes"
	"encoding/binary"
	"reflect"
	"testing"
)

func testArtifact(gzipped bool) Artifact {
	return Artifact{
		World: []byte("a world datafile, standing in for bytes"),
		Stack: []Layer{
			{Type: "andean_belt", Enabled: true, Weight: 1, Seed: 42},
			{Type: "rift_relief", Enabled: true, Weight: 0.5, Mode: "attenuate", Seed: 43},
		},
		Gzip: gzipped,
	}
}

func TestArtifactRoundTrip(t *testing.T) {
	for _, gzipped := range []bool{false, true} {
		original := testArtifact(gzipped)
		data, err := original.Encode()
		if err != nil {
			t.Fatal(err)
		}
		got, err := Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got.World, original.World) {
			t.Errorf("gzip %v: world changed", gzipped)
		}
		if got.Gzip != gzipped {
			t.Errorf("gzip %v: flag is %v", gzipped, got.Gzip)
		}
		if len(got.Stack) != len(original.Stack) {
			t.Fatalf("gzip %v: %d layers, want %d", gzipped, len(got.Stack), len(original.Stack))
		}
		for i := range got.Stack {
			if !reflect.DeepEqual(got.Stack[i], original.Stack[i]) {
				t.Errorf("gzip %v: layer %d = %+v, want %+v", gzipped, i, got.Stack[i], original.Stack[i])
			}
		}
		if again, err := got.Encode(); err != nil || !bytes.Equal(again, data) {
			t.Errorf("gzip %v: re-encoding changed the bytes (err %v)", gzipped, err)
		}
	}
}

func TestArtifactRejectsBadData(t *testing.T) {
	good, err := testArtifact(false).Encode()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Decode([]byte("not an artifact at all")); err == nil {
		t.Error("accepted data that is not an artifact")
	}
	badVersion := append([]byte(nil), good...)
	binary.LittleEndian.PutUint32(badVersion[4:8], 99)
	if _, err := Decode(badVersion); err == nil {
		t.Error("accepted a bad format version")
	}
	if _, err := Decode(good[:len(good)-1]); err == nil {
		t.Error("accepted a truncated artifact")
	}
	badLength := append([]byte(nil), good...)
	binary.LittleEndian.PutUint32(badLength[12:16], 1<<20)
	if _, err := Decode(badLength); err == nil {
		t.Error("accepted a stack length past the data")
	}
}
