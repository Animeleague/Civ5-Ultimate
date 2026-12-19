//go:build player

package main

import "strings"

// Show the fixed Foundation sales copy only for the complete feature set.
// This affects presentation only. Installation and verification use the full digest.
func isFoundationCover(files tree) bool {
	for _, name := range foundationManifests {
		if _, ok := files[name]; !ok {
			return false
		}
	}
	count := 0
	for name := range files {
		if strings.HasPrefix(name, "Mods/") && strings.Count(name, "/") == 2 && strings.HasSuffix(strings.ToLower(name), ".modinfo") {
			count++
		}
	}
	return count == len(foundationManifests)
}

var foundationManifests = [...]string{
	"Mods/Civilization IV Diplomatic Features (v 11)/Civilization IV Diplomatic Features (v 11).modinfo",
	"Mods/Convenient start (v 2)/Convenient start (v 2).modinfo",
	"Mods/DLL - Various Mod Components (v 92)/DLL - Various Mod Components (v 92).modinfo",
	"Mods/Extended City Radius (v 1)/Extended City Radius (v 1).modinfo",
	"Mods/More Luxuries (v 155)/More Luxuries (v 155).modinfo",
	"Mods/Strategic Buildings Pack (v 2)/Strategic Buildings Pack (v 2).modinfo",
	"Mods/Ultimate - Abandon City (v 1)/Ultimate - Abandon City (v 1).modinfo",
	"Mods/Ultimate - Arms Trading (v 1)/Ultimate - Arms Trading (v 1).modinfo",
	"Mods/Ultimate - Emergency Powers (v 1)/Ultimate - Emergency Powers (v 1).modinfo",
	"Mods/Ultimate - Forced March (v 3)/Ultimate - Forced March (v 3).modinfo",
	"Mods/Ultimate - Fortress Borders (v 3)/Ultimate - Fortress Borders (v 3).modinfo",
	"Mods/Ultimate - Frontier Development (v 1)/Ultimate - Frontier Development (v 1).modinfo",
	"Mods/Ultimate - Military Reserves (v 1)/Ultimate - Military Reserves (v 1).modinfo",
	"Mods/Ultimate - Scorched Earth (v 2)/Ultimate - Scorched Earth (v 2).modinfo",
	"Mods/Ultimate - Starting Gold (v 2)/Ultimate - Starting Gold (v 2).modinfo",
	"Mods/Ultimate - Territorial Expansion (v 1)/Ultimate - Territorial Expansion (v 1).modinfo",
	"Mods/Ultimate - War Economy (v 1)/Ultimate - War Economy (v 1).modinfo",
	"Mods/Unique Policy Buildings (v 4)/Unique Policy Buildings (v 4).modinfo",
	"Mods/Units - Colonists and Pioneers (v 2)/Units - Colonists and Pioneers (v 2).modinfo",
	"Mods/Units - Starting Scout (v 1)/Units - Starting Scout (v 1).modinfo",
}
