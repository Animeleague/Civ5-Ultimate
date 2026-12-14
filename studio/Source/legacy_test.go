//go:build !player

package main

import (
	_ "embed"
	"encoding/json"
	"sort"
)

//go:embed checks.json
var reference []byte

var baseline struct{ Files, Sources map[string]string }

func init() {
	check(json.Unmarshal(reference, &baseline))
	require(len(baseline.Files) == 798 && len(baseline.Sources) == 8, "Missing validation hashes")
}
func known(m source) bool { return baseline.Sources[m.ID] == m.Hash+":"+digest(m.Files) }

type difference struct{ Path, Expected, Actual string }
type comparison struct {
	Same, Changed, Missing, Extra int
	Identical                     bool
	Differences                   []difference
}

func compare(t tree) comparison {
	var c comparison
	for p, ref := range baseline.Files {
		b, ok := t[p]
		sum := hash(b)
		if !ok {
			c.Missing++
			sum = ""
		} else if sum == ref {
			c.Same++
			continue
		} else {
			c.Changed++
		}
		c.Differences = append(c.Differences, difference{p, ref, sum})
	}
	for p, b := range t {
		if _, ok := baseline.Files[p]; !ok {
			c.Extra++
			c.Differences = append(c.Differences, difference{p, "", hash(b)})
		}
	}
	sort.Slice(c.Differences, func(i, j int) bool { return c.Differences[i].Path < c.Differences[j].Path })
	c.Identical = len(c.Differences) == 0
	return c
}
