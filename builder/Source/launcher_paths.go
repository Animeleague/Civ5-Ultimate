package main

import "path/filepath"

// Never park a disabled pack below Assets. Civ V can still find DLC in
// unrelated subfolders there (notably Maps). Keep moves on the same volume.
func parkedPack(g string) string {
	return filepath.Join(g, "Civ5PackBackups", "Ultimate.off")
}
func installedPack(g string) string {
	active := pathInGame(g)
	shelf := filepath.Dir(parkedPack(g))
	if exists(shelf) {
		expectDir(shelf)
	}
	if exists(parkedPack(g)) {
		require(!exists(active), "Both active and disabled packs exist. Check the game folder. Neither was changed.")
		expectDir(parkedPack(g))
		return parkedPack(g)
	}
	return active
}
