package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func off() bool { return false }
func fail(t *testing.T, f func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatal("expected update to stop")
		}
	}()
	f()
}
func fixture(t *testing.T, which string) string {
	t.Helper()
	root := t.TempDir()
	source := join("..", "cases", which)
	check(os.WriteFile(join(root, "CivilizationV.exe"), []byte("test"), 0644))
	check(filepath.WalkDir(source, func(p string, e fs.DirEntry, err error) error {
		check(err)
		rel, err := filepath.Rel(source, p)
		check(err)
		dest := join(pack(root), rel)
		if e.IsDir() {
			return os.MkdirAll(dest, 0755)
		}
		b, err := os.ReadFile(p)
		check(err)
		return os.WriteFile(dest, b, 0644)
	}))
	check(os.Mkdir(join(pack(root), "FrontEnd"), 0755))
	check(os.WriteFile(join(pack(root), "FrontEnd", "local.txt"), []byte("untouched"), 0644))
	return root
}
func TestBoth(t *testing.T) {
	for _, source := range []string{"v2", "v3"} {
		game := fixture(t, source)
		v := inspect(game)
		before := sha(join(pack(game), "FrontEnd", "local.txt"))
		p := update(game, v, "", off, move)
		if inspect(game) != target || backup(game) != p || version(p) != v {
			t.Fatal(source)
		}
		fail(t, func() { update(game, target, "", off, move) })
		saved := update(game, target, p, off, move)
		if inspect(game) != v || version(saved) != target || sha(join(pack(game), "FrontEnd", "local.txt")) != before {
			t.Fatal("undo")
		}
		fmt.Println(source, "upgrade and restore verified")
	}
}
func TestInterruptions(t *testing.T) {
	game := fixture(t, "v2")
	v := inspect(game)
	for i := 1; i <= 4; i++ {
		n := 0
		fail(t, func() {
			update(game, v, "", off, func(a, b string) error {
				n++
				if n == i {
					return errors.New("locked file")
				}
				return move(a, b)
			})
		})
		if n != i || inspect(game) != v {
			t.Fatalf("rollback %d", i)
		}
	}
}
func TestGuards(t *testing.T) {
	game := fixture(t, "v2")
	fail(t, func() { update(game, basev2, "", func() bool { return true }, move) })
	fail(t, func() { update(game, basev3, "", off, move) })
	f := join(pack(game), "Mods", "My custom file.txt")
	check(os.WriteFile(f, []byte("extra"), 0644))
	fail(t, func() { inspect(game) })
	check(os.Remove(f))
	data := content[4]
	content[4] ^= 1
	func() { defer func() { content[4] = data }(); fail(t, func() { update(game, basev2, "", off, move) }) }()
	if inspect(game) != basev2 {
		t.Fatal("changed game")
	}
	check(os.Remove(join(pack(game), "CvGameCore_Expansion2.dll")))
	fail(t, func() { inspect(game) })
}
