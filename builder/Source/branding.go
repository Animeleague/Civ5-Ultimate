package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"path/filepath"
)

// Shared front-end asset. The internal name in Civ V omits the second i.
// No MainMenu XML or Lua from the base game is copied into the expansion.
const menuLogo = "CivilzationV_Logo.dds"

//go:embed Artwork/C5U_Menu.dds
var menuTexture []byte

//go:embed Artwork/Harbour.dds
var startTexture []byte

//go:embed Artwork/Title.dds
var titleTexture []byte

func setupMenus(game string, src tree) tree {
	t := goldMenus(game, src)
	// Leave non-game test trees alone. Read only metadata on actual menus.
	available := false
	for _, base := range []string{"UI", "DLC/Expansion/UI", "DLC/Expansion2/UI"} {
		if exists(filepath.Join(game, "Assets", base, "FrontEnd", "MainMenu.xml")) {
			available = true
			break
		}
	}
	if !available {
		return t
	}
	if !hasGoldMenu(src) {
		require(bytes.Equal(src[descriptor], pkg()), "Unexpected DLC descriptor")
		t = make(tree, len(src)+28)
		for k, v := range src {
			t[k] = v
		}
		t[descriptor] = frontSkin(src[descriptor])
	}
	// Keep the game's own MainMenu, Multiplayer and submenu controls. These
	// reference the same logo texture and supply their own layout and style.
	t["FrontEnd/"+menuLogo] = menuTexture
	// Background and title are drawn separately, so the scenery MUST be
	// text-free even when the engine falls back to an original title.
	for i := 1; i <= 24; i++ {
		t[fmt.Sprintf("FrontEnd/Loading_%d.dds", i)] = startTexture
	}
	for _, name := range []string{"Loading.dds", "Loading_en_US.dds", "Loading_en_GB.dds"} {
		t["FrontEnd/"+name] = titleTexture
	}
	return t
}

func frontSkin(b []byte) []byte {
	return bytes.Replace(b, []byte("<GameplaySkin>"), []byte("<Skin>\r\n\t\t<Directory>FrontEnd</Directory>\r\n\t</Skin>\r\n\t<GameplaySkin>"), 1)
}
