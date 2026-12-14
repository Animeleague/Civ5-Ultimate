//go:build !player

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLabelFormat(t *testing.T) {
	stub := []byte("stub")
	a := []byte("archive")
	if !bytes.Equal(installer(stub, a, "  "), combine(stub, a)) {
		t.Fatal("blank name changed the wrapper")
	}
	for _, n := range []string{"", "Growth & Empire", "São Paulo • 日本", "<svg onload=alert(1)>", strings.Repeat("a", 48)} {
		exe := installer(stub, a, " "+n+" ")
		if !bytes.Equal(embedded(exe), a) || installerName(exe, a) != n {
			t.Fatal(n)
		}
		if n != "" {
			exe[len(stub)] ^= 1
			mustFail(t, func() { installerName(exe, a) })
		}
	}
	for _, s := range []string{strings.Repeat("a", 49), "a\u202eb", "a\rb", "a\x00b"} {
		mustFail(t, func() { editionName(s) })
	}
}
func TestLabelPublication(t *testing.T) {
	ref := os.Getenv("CIV5_REFERENCE")
	if ref == "" {
		t.Skip("Set CIV5_REFERENCE")
	}
	a := get(ref, 96<<20)
	var first string
	for _, n := range []string{"", "Growth & Empire", "Wealth & Power"} {
		d := publishNamed(t.TempDir(), player, a, &inputs{}, nil, n)
		exe := get(filepath.Join(d, "Civ5-Pack-Setup.exe"), 120<<20)
		var info map[string]any
		check(json.Unmarshal(get(filepath.Join(d, "Admin", "Build.json"), 1<<20), &info))
		if info["dlc_name"] != n || info["setup_sha256"] != hash(exe) || !bytes.Equal(a, embedded(exe)) || installerName(exe, a) != n {
			t.Fatal(n)
		}
		t1 := unpack(embedded(exe), original)
		if first == "" {
			first = digest(t1)
		}
		if digest(t1) != first || !compare(t1).Identical {
			t.Fatal("Changed pack")
		}
	}
}
