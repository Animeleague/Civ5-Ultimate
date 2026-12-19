// Civ V multiplayer compiler. The offline admin contains a reference-derived profile.
package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"

	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"

	"strings"
)

const (
	scoutID  = "00a28291-c503-4edf-8d76-0da4f86669d2"
	pack     = "MP_MODSPACK"
	origHash = "61ac20d2c069f9e76018df4c70a192c236cb9d9ba12a98b6839856294f668695"

	eraPath    = "Override/CIV5Eras.xml"
	descriptor = "MPModsPack.Civ5Pkg"
	profile    = "Compiled XML mods"
	original   = "Legacy archive"
)

type tree map[string][]byte

func hash(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func check(e error) {
	if e != nil {
		panic(e)
	}
}
func require(ok bool, s string, a ...any) {
	if !ok {
		panic(fmt.Errorf(s, a...))
	}
}
func get(path string, limit int64) []byte {
	st, e := os.Lstat(path)
	check(e)
	require(st.Mode().IsRegular() && st.Size() <= limit, "Unexpected file type or size for %s", path)
	b, e := os.ReadFile(path)
	check(e)
	return b
}
func exists(p string) bool {
	_, e := os.Lstat(p)
	if errors.Is(e, os.ErrNotExist) {
		return false
	}
	check(e)
	return true
}
func expectDir(p string) {
	st, e := os.Lstat(p)
	check(e)
	require(st.IsDir() && st.Mode()&(os.ModeSymlink|os.ModeIrregular) == 0, "Expected a normal directory at %s", p)
}
func names(t tree) []string {
	var n []string
	for k := range t {
		n = append(n, k)
	}
	sort.Strings(n)
	return n
}
func digest(t tree) string {
	h := sha256.New()
	for _, k := range names(t) {
		fmt.Fprintf(h, "%s  %s\n", hash(t[k]), k)
	}
	return hex.EncodeToString(h.Sum(nil))
}

func pkg() []byte {
	return []byte(strings.ReplaceAll(`<?xml version="1.0" encoding="utf-8"?>
<Civ5Package>
  <GUID>{b5932ae4-0f4f-498f-9333-e2d31b20e095}</GUID>
	<SteamApp>235580</SteamApp>
  <Version>1</Version>
  <Priority>300</Priority>
  <Key>bf6d34a0074b7ad4b1d1716475f7f7fe</Key>
  <PTags>
	<Tag>Version</Tag>
  </PTags>
  <Name>
	<Value language="en_US">MP ModsPack</Value>
  </Name>
  <Description>
	<Value language="en_US">Multiplayer Modspack</Value>
  </Description>
  <UISkin name="Expansion2Primary" set="Expansion2" platform="Common">
	<GameplaySkin>
		<Directory>UI</Directory>
		<Directory>Mods</Directory>
	</GameplaySkin>
  </UISkin>	
</Civ5Package>
`, "\n", "\r\n"))
}
func unpack(b []byte, label string) tree {
	if label == original {
		require(hash(b) == origHash, "Damaged legacy archive.")
	} else {
		require(label == profile || label == fresh || label == offline || label == enhanced, "Unknown pack")
	}
	z, e := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	check(e)
	require(len(z.File) < 5000, "Too many files")
	var size uint64
	t := tree{}
	seen := map[string]bool{}
	for _, f := range z.File {
		if f.FileInfo().IsDir() {
			continue
		}
		p, ok := strings.CutPrefix(f.Name, pack+"/")
		k := strings.ToLower(p)
		require(ok && filepath.IsLocal(p) && !strings.ContainsAny(p, "\\:") && filepath.ToSlash(filepath.Clean(p)) == p && f.Mode().IsRegular() && !seen[k], "Invalid ZIP entry %s", f.Name)
		require(label == original || label == enhanced || label == fresh || label == offline || p == descriptor || xmlPath(p), "Unexpected file %s", p)
		seen[k] = true
		require(f.UncompressedSize64 <= 32<<20, "Oversized entry")
		size += f.UncompressedSize64
		require(size <= 192<<20, "Too much uncompressed data")
		in, e := f.Open()
		check(e)
		raw, e := io.ReadAll(io.LimitReader(in, 32<<20+1))
		check(e)
		check(in.Close())
		require(len(raw) == int(f.UncompressedSize64), "Length mismatch")
		t[p] = raw
	}
	require(bytes.Equal(t[descriptor], pkg()), "Package descriptor differs")
	if label == original {
		require(len(t[coreName]) > 0, "Original pack is incomplete")
	} else if label == fresh || label == offline {
		require(len(t[masterXML]) > 0 && len(t["Override/CIV5Units_Mongol.xml"]) > 0 && len(t["UI/InGame.lua"]) > 0, "Missing export data")
		for p, raw := range t {
			ext := strings.ToLower(filepath.Ext(p))
			if p == descriptor {
				continue
			}
			if p == "CvGameCore_Expansion2.dll" {
				verifyCore(raw)
				continue
			}
			if strings.HasPrefix(p, "Mods/") && asset(p) {
				continue
			}
			if strings.HasPrefix(p, "Override/") && ext == ".xml" && strings.Count(p, "/") == 1 {
				continue
			}
			require(p == "UI/InGame.lua" || p == "UI/LeaderHeadRoot.lua" || p == "UI/CityView.lua", "Unexpected file %s", p)
		}
	} else if label == enhanced {
		b := t[masterXML]
		verifyXML(b)
		delete(t, masterXML)
		require(digest(t) == "833c2a20056ffdfcb102c63080aace48b9b358045b8c36c8149e46059afc8073", "Unexpected files in extended pack")
		t[masterXML] = b
	} else {
		require(len(t) >= 2, "No XML overrides")
		for p, b := range t {
			if p != descriptor {
				verifyXML(b)
			}
		}
	}
	return t
}
func xmlPath(p string) bool {
	name, ok := strings.CutPrefix(p, "Override/")
	return ok && len(name) < 180 && !strings.ContainsAny(name, "/\\") && strings.HasSuffix(strings.ToLower(name), ".xml") && strings.HasPrefix(strings.ToLower(name), "civ5")
}
func verifyXML(b []byte) {

	d := xml.NewDecoder(bytes.NewReader(b))
	level, roots := 0, 0
	for {
		tok, e := d.Token()
		if e == io.EOF {
			break
		}
		check(e)
		switch t := tok.(type) {
		case xml.StartElement:
			if level == 0 {
				roots++
				require(t.Name.Local == "GameData", "Not a Civ V gameplay XML file")
			}
			level++
		case xml.EndElement:
			level--
		case xml.Directive:
			panic(errors.New("XML directive in generated pack"))
		}
	}
	require(roots == 1 && level == 0, "Expected one GameData element")
}

const offline = "Offline build from 2023 profile"
const fresh = "Fresh database export"
const enhanced = "Legacy XML archive"
const masterXML = "Override/CIV5Units.xml"

func kind(b []byte) string {
	if hash(b) == origHash {
		return original
	}
	z, e := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	check(e)
	if z.Comment == "CIV5-OFFLINE-R4" {
		return offline
	}
	if z.Comment == "CIV5-FRESH-R3" {
		return fresh
	}
	if z.Comment == "CIV5-BASE8-R2" {
		return enhanced
	}
	return profile
}
