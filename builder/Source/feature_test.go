//go:build player

package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFeatureExtraction(t *testing.T) {
	read := func(teaser, description string) feature {
		return readFeature("Test (v 4)", []byte("<Mod><Properties><Name>Test</Name><Teaser>"+teaser+"</Teaser><Description>"+description+"</Description></Properties></Mod>"))
	}
	if f := read("Brief", "[COLOR_RED]One[ENDCOLOR][NEWLINE][ICON_BULLET]Two &amp;amp; three"); f.Short != "Brief" || f.Full != "One\n• Two & three" {
		t.Fatal(f)
	}
	if f := read("Useful summary", "Please see this mod's Steam Workshop page."); f.Full != f.Short || f.Full != "Useful summary" {
		t.Fatal(f)
	}
	if f := read("Test", "[NEWLINE]Grants gold."); f.Short != "Grants gold." {
		t.Fatal(f)
	}
	if f := read("TXT_KEY_TEST", ""); f.Full != "" || f.Short != "" {
		t.Fatal(f)
	}
	if f := readFeature("Fallback (v 8)", []byte("broken")); f.Title != "Fallback" {
		t.Fatal(f)
	}
	if f := read("", strings.Repeat("あ", 300)); len([]rune(f.Short)) != 145 || len([]rune(f.Full)) != 300 {
		t.Fatal(f)
	}
	if f := read("A short note", ""); f.Short != f.Full {
		t.Fatal(f)
	}
}
func TestBundledDescriptions(t *testing.T) {
	files, err := filepath.Glob("../Recommended/Civ5 Ultimate/*/*.modinfo")
	if err != nil || len(files) == 0 {
		t.Fatal(err, len(files))
	}
	for _, p := range files {
		f := readFeature(filepath.Base(filepath.Dir(p)), get(p, 4<<20))
		if f.Title == "" || f.Short == "" || f.Full == "" || strings.Contains(f.Full, "[NEWLINE]") || strings.Contains(f.Full, "[COLOR_") {
			t.Fatal(f)
		}
		switch f.Title {
		case "Starting Gold":
			if !strings.Contains(f.Short, "500") {
				t.Fatal(f)
			}
		case "More Luxuries":
			if !strings.Contains(f.Full, "nine more") {
				t.Fatal(f)
			}
		case "Unique Policy Buildings":
			if !strings.Contains(f.Full, "Patent Office") {
				t.Fatal(f)
			}
		}
	}
}
