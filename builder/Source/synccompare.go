//go:build player

package main

import (
	"bufio"
	"fmt"

	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const prime int64 = 2147483629

func syncDigest(line string) int64 {
	h := int64(1)
	for i := 0; i < len(line); i++ {
		h = (h*65599 + int64(line[i]) + 101) % prime
	}
	return h
}

var labels = map[string]string{
	"WarEconomy": "history_hash", "WarCity": "active", "Territory": "selection_hash", "Abandon": "remaining_turns serial_hash",
	"Capital": "original_owner remaining_raze_turns", "CapitalRecord": "raze_record",
	"Reserve": "reserve_history", "ReserveUpkeep": "exemptions unit_cost",
	"Emergency":  "modern_cutoff_turn",
	"Powers":     "empire_conscriptions empire_fundings",
	"Production": "unit building progress_in_hundredths emergency_history",
	"Unit":       "type owner X Y HP moves_in_60ths created XP level march_record",
	"Player":     "gold improvement_upkeep grant_paid trade_record cities units",
	"City":       "X Y population workable_plots worked_tiles_hash",
	"Gold":       "starting_grant",
	"Diplomacy":  "team master_team wars_hash human",
	"Outpost":    "owner ungarrisoned_turns guard_owner claims_hash side0 side1 side2 side3 side4 side5",
	"Map":        "ownership_hash outposts",
}
var eventPatterns = []struct {
	name string
	re   *regexp.Regexp
}{
	{"Establish", regexp.MustCompile(`^\[C5UFD1\] Establish (\d+) (\d+) (\d+) (\d+) (\d+)$`)},
	{"Reserve", regexp.MustCompile(`^\[C5UR1\] Reserve (\d+) (\d+) (\d+) (\d+) (\d+)$`)},
	{"Mobilise", regexp.MustCompile(`^\[C5UR1\] Mobilise (\d+) (\d+) (\d+) (\d+) (\d+)$`)},
	{"Rush", regexp.MustCompile(`^\[C5UR1\] Rush (\d+) (\d+) (\d+) (\d+) (\d+)$`)},
	{"Ready", regexp.MustCompile(`^\[C5UR1\] Ready (\d+) (\d+) (\d+) (\d+) (\d+)$`)},
	{"March", regexp.MustCompile(`^\[C5UFM3\] Applied (\d+)/(\d+) turn (\d+) HP (\d+) movement (\d+) -> (\d+)$`)},
	{"Rest", regexp.MustCompile(`^\[C5UFM3\] Removed (\d+) HP recovery for (\d+)/(\d+) at turn (\d+)$`)},
	{"Offer", regexp.MustCompile(`^\[C5UArms1\] Offer (\d+) from (\d+) to (\d+) price (\d+)$`)},
	{"Sale", regexp.MustCompile(`^\[C5UArms1\] Sold (\d+) unit (\d+) from (\d+) to (\d+) new unit (\d+) price (\d+)$`)},
	{"Close", regexp.MustCompile(`^\[C5UArms1\] Closed (\d+) `)},
	{"Conscript", regexp.MustCompile(`^\[C5UEP1\] Conscript (\d+) (\d+) (\d+) (\d+) (\d+) (\d+)$`)},
	{"Fund", regexp.MustCompile(`^\[C5UEP1\] Fund (\d+) (\d+) (\d+) (\d+) (\d+) (\d+)$`)},
	{"Fort", regexp.MustCompile(`^\[C5UFB\] turn=(\d+) plot=(\d+) owner=(-?\d+) ring=(\d+)$`)},
}
var clean = regexp.MustCompile(`^(LOAD 1|PACK [a-f0-9]{64}|[BE]( -?[0-9]+){3,5}|D [A-Za-z]+(/[0-9]+){0,2}( -?[0-9]+){1,16}|X -?[0-9]+ (start|player|map|treasury|cities|storage|units|diplomacy|outposts))$`)
var failure = regexp.MustCompile(`^\[C5U(FM3|Arms1|FB|EP1|FD1|R1|RC1|WE1|AC1|TE1)\] (Order error|Save read failed|Save write failed|Order check failed|Movement or damage rejected|Could not restore|Gift not confirmed|Treasury mismatch|Expiry error|UI error|Missing database rows|No echo)`)
var normalEvent = regexp.MustCompile(`^A (March|Rest|Offer|Sale|Close|Fort|Conscript|Fund|Establish|Reserve|Mobilise|Rush|Ready)( -?\d+){1,6}$`)

func syncExtract(r io.Reader) string {
	var out strings.Builder
	syncScan(r, func(line string) {
		i := strings.Index(line, "[C5U")
		if i < 0 {
			return
		}
		v := strings.TrimSpace(line[i:])
		if s, ok := strings.CutPrefix(v, "[C5US1] "); ok {
			if !clean.MatchString(s) {
				s = "BAD"
			}
			fmt.Fprintln(&out, s)
			return
		}
		for _, p := range eventPatterns {
			if m := p.re.FindStringSubmatch(v); m != nil {
				fmt.Fprintln(&out, "A", p.name, strings.Join(m[1:], " "))
				return
			}
		}
		if m := failure.FindStringSubmatch(v); m != nil {
			fmt.Fprintln(&out, "WARN", m[1], m[2])
		}
	})
	return out.String()
}
func syncScan(r io.Reader, f func(string)) {
	s := bufio.NewScanner(io.LimitReader(r, 512<<20))
	s.Buffer(make([]byte, 4096), 8<<20)
	for s.Scan() {
		f(strings.TrimSpace(s.Text()))
	}
	check(s.Err())
}

type syncFrame struct {
	turn, anchor int
	rows         map[string]string
	complete     bool
	sum          int64
}
type syncRun struct {
	pack    string
	world   string
	frames  []*syncFrame
	actions map[string]int
	times   map[string]int
	counts  map[string]int
}
type trace struct {
	pid    int
	runs   []*syncRun
	issues []string
	total  int
}

func syncNumber(s string) int {
	n, e := strconv.Atoi(s)
	if e != nil {
		return -9999999
	}
	return n
}
func (t *trace) warn(s string) {
	if len(t.issues) < 16 {
		t.issues = append(t.issues, s)
	}
}
func syncParse(data string) *trace {
	t := &trace{pid: -1}
	var r *syncRun
	var f *syncFrame
	when := -1
	syncScan(strings.NewReader(data), func(line string) {
		if line == "" {
			return
		}
		v := strings.Fields(line)
		switch v[0] {
		case "LOAD":
			if line != "LOAD 1" {
				t.warn("Unsupported format")
				return
			}
			if f != nil {
				t.warn("Reload during a checkpoint")
			}
			f = nil
			when = -1
			r = &syncRun{actions: map[string]int{}, times: map[string]int{}, counts: map[string]int{}}
			t.runs = append(t.runs, r)
			return
		case "PACK":
			if r == nil || !clean.MatchString(line) || r.pack != "" || len(r.frames) > 0 {
				t.warn("Invalid build marker")
				return
			}
			r.pack = v[1]
			return
		case "WARN":
			t.warn(fmt.Sprintf("Mod warning near turn %d: %.80s", when, line))
			return
		case "X", "BAD":
			t.warn("Monitor error: " + line)
			return
		}
		if r == nil {
			t.warn("Missing monitor load marker")
			return
		}
		if v[0] == "A" && normalEvent.MatchString(line) {
			r.actions[line]++
			r.counts[v[1]]++
			turn := when
			if v[1] == "March" && len(v) == 8 {
				turn = syncNumber(v[4])
			}
			if (len(v) == 7 && (v[1] == "Reserve" || v[1] == "Mobilise" || v[1] == "Rush" || v[1] == "Ready")) || (v[1] == "Establish" && len(v) == 7) || (v[1] == "Fort" && len(v) == 6) || ((v[1] == "Conscript" || v[1] == "Fund") && len(v) == 8) {
				turn = syncNumber(v[2])
			}
			if v[1] == "Rest" && len(v) == 6 {
				turn = syncNumber(v[5])
			}
			if _, ok := r.times[line]; !ok {
				r.times[line] = turn
			}
			return
		}
		if !clean.MatchString(line) {
			t.warn("Unrecognised or partial row")
			return
		}
		if v[0] == "B" && len(v) == 5+1 {
			if f != nil {
				t.warn("Missing checkpoint end marker")
			}
			turn, pid := syncNumber(v[1]), syncNumber(v[2])
			when = turn
			if turn < 0 || pid < 0 || pid >= 64 || v[5] != "1" {
				t.warn("Invalid player slot or non-network session")
			}
			if t.pid < 0 {
				t.pid = pid
			} else if t.pid != pid {
				t.warn("Local player changed")
			}
			if r.world != "" && r.world != v[3] {
				t.warn("Map identifier changed")
			}
			r.world = v[3]
			if n := len(r.frames); n > 0 && r.frames[n-1].turn+1 != turn {
				t.warn(fmt.Sprintf("Skipped or repeated turn before %d", turn))
			}
			f = &syncFrame{turn: turn, anchor: syncNumber(v[4]), rows: map[string]string{}}
			r.frames = append(r.frames, f)
			return
		}
		if f == nil {
			t.warn("Record outside checkpoint")
			return
		}
		if v[0] == "D" {
			kind, _, _ := strings.Cut(v[1], "/")
			names, ok := labels[kind]
			if !ok || len(v)-2 != len(strings.Fields(names)) {
				t.warn("Unknown or incomplete " + kind + " row")
				return
			}
			if _, dup := f.rows[v[1]]; dup {
				t.warn("Duplicate " + v[1])
				return
			}
			f.rows[v[1]] = strings.Join(v[2:], " ")
			f.sum = (f.sum + syncDigest(line[2:])) % prime
			return
		}
		if v[0] == "E" && len(v) == 4 {
			ok := syncNumber(v[1]) == f.turn && syncNumber(v[2]) == len(f.rows) && syncNumber(v[3]) == int(f.sum)
			for _, k := range []string{"Gold", "Map", fmt.Sprintf("Player/%d", t.pid), fmt.Sprintf("Player/%d", f.anchor)} {
				if f.rows[k] == "" {
					ok = false
				}
			}
			humans := 0
			for k := range f.rows {
				if strings.HasPrefix(k, "Player/") {
					humans++
				}
			}
			if !ok || humans < 2 {
				t.warn(fmt.Sprintf("Incomplete checkpoint or fewer than two humans on turn %d", f.turn))
			} else {
				f.complete = true
				t.total++
			}
			f = nil
			return
		}
		t.warn("Unexpected checkpoint record")
	})
	if f != nil {
		t.warn("Truncated final checkpoint")
	}
	if len(t.runs) == 0 || t.total == 0 {
		t.warn("No complete multiplayer turn recorded")
	}
	for _, r := range t.runs {
		if len(r.frames) == 0 {
			t.warn("Loaded session without a checkpoint")
		}
	}
	return t
}

type syncChange struct {
	session, turn int
	detail        string
}

func syncKeys[T any](a, b map[string]T) []string {
	var result []string
	for k := range a {
		result = append(result, k)
	}
	for k := range b {
		if _, exists := a[k]; !exists {
			result = append(result, k)
		}
	}
	sort.Strings(result)
	return result
}
func syncCompare(a, b *trace) string {
	var body strings.Builder
	fmt.Fprintf(&body, "A = player %d (%d complete checkpoints)\nB = player %d (%d complete checkpoints)\n", a.pid, a.total, b.pid, b.total)
	var errors []string
	for _, s := range a.issues {
		errors = append(errors, "A: "+s)
	}
	for _, s := range b.issues {
		errors = append(errors, "B: "+s)
	}
	if a.pid == b.pid {
		errors = append(errors, "Both files are from the same player slot.")
	}
	if len(a.runs) != len(b.runs) {
		errors = append(errors, "Different numbers of loads. Compare the same play session.")
	}
	changes := []syncChange{}
	total, common := 0, 0
	lastShared, lastClean := "none", "none"
	cleanRun := true
	for i := 0; i < min(len(a.runs), len(b.runs)); i++ {
		x, y := a.runs[i], b.runs[i]
		if x.pack != y.pack {
			errors = append(errors, fmt.Sprintf("Load %d uses different builds. Check the installed packs first.", i+1))
			continue
		}
		if x.world != y.world {
			errors = append(errors, fmt.Sprintf("Load %d has different map or civilisation identifiers.", i+1))
			continue
		}
		aa, bb := map[int]*syncFrame{}, map[int]*syncFrame{}
		for _, f := range x.frames {
			if f.complete {
				aa[f.turn] = f
			}
		}
		for _, f := range y.frames {
			if f.complete {
				bb[f.turn] = f
			}
		}
		var turns []int
		for n := range aa {
			turns = append(turns, n)
		}
		for n := range bb {
			if aa[n] == nil {
				turns = append(turns, n)
			}
		}
		sort.Ints(turns)
		if len(turns) > 0 {
			fmt.Fprintf(&body, "Load %d, turns %d to %d. Events A/B: ", i+1, turns[0], turns[len(turns)-1])
			for _, k := range []string{"March", "Offer", "Sale", "Fort", "Rest", "Close", "Conscript", "Fund", "Establish", "Reserve", "Mobilise", "Rush", "Ready"} {
				fmt.Fprintf(&body, "%s %d/%d  ", k, x.counts[k], y.counts[k])
			}
			fmt.Fprintln(&body)
		}
		add := func(turn int, msg string) {
			total++
			if len(changes) < 250 {
				changes = append(changes, syncChange{i + 1, turn, msg})
			} else if changes[249].session == i+1 && turn < changes[249].turn {
				changes[249] = syncChange{i + 1, turn, msg}
			}
		}
		for _, n := range turns {
			p, q := aa[n], bb[n]
			if p == nil || q == nil || p.anchor != q.anchor {
				cleanRun = false
				if len(errors) < 48 {
					errors = append(errors, fmt.Sprintf("Load %d, turn %d missing or sampled at different player turns.", i+1, n))
				}
				continue
			}
			common++
			lastShared = fmt.Sprintf("load %d, turn %d", i+1, n)
			beforeDiff := total
			for _, k := range syncKeys(p.rows, q.rows) {
				left, right := p.rows[k], q.rows[k]
				if left == right {
					continue
				}
				if left == "" || right == "" {
					side := "A"
					if right == "" {
						side = "B"
					}
					add(n, k+" missing on "+side)
					continue
				}
				kind, _, _ := strings.Cut(k, "/")
				l, r := strings.Fields(left), strings.Fields(right)
				for j, label := range strings.Fields(labels[kind]) {
					if l[j] != r[j] {
						add(n, fmt.Sprintf("%s %s   A=%s   B=%s", k, label, l[j], r[j]))
					}
				}
			}
			if total != beforeDiff {
				cleanRun = false
			}
			if cleanRun {
				lastClean = lastShared
			}
		}
		for _, k := range syncKeys(x.actions, y.actions) {
			if x.actions[k] == y.actions[k] {
				continue
			}
			n, found := x.times[k]
			if !found {
				n = y.times[k]
			}
			add(n, fmt.Sprintf("Event near this turn: %s   counts A=%d B=%d", k[2:], x.actions[k], y.actions[k]))
		}
	}
	sort.SliceStable(changes, func(i, j int) bool {
		x, y := changes[i], changes[j]
		return x.session < y.session || x.session == y.session && x.turn < y.turn
	})
	status := "MATCH ON RECORDED CHECKS"
	if common < 2 {
		errors = append(errors, "Need at least two shared complete checkpoints.")
	}
	if len(errors) > 0 {
		status = "INCONCLUSIVE"
	}
	if total > 0 && a.pid != b.pid && common > 0 {
		status = "DIFFERENCES FOUND"
		if len(errors) > 0 {
			status += " / INCOMPLETE COVERAGE"
		}
	}
	fmt.Fprintf(&body, "Last shared checkpoint: %s. Last matching snapshot before a gap or difference: %s.\n", lastShared, lastClean)
	fmt.Fprintf(&body, "Shared checkpoints: %d. Differences: %d.\n", common, total)
	for _, e := range errors {
		fmt.Fprintln(&body, "! "+e)
	}
	for _, d := range changes {
		fmt.Fprintf(&body, "Load %d, turn %d   %s\n", d.session, d.turn, d.detail)
	}
	if total > len(changes) {
		fmt.Fprintln(&body, "Detail capped at 250 entries.")
	}
	fmt.Fprintln(&body, "\nUnit/owner/ID. Movement uses 60 points per normal move. Fort = outpost ownership event.\nEvent timing is approximate. Matching samples do not rule out a temporary divergence.\nZero events on both PCs gives no evidence that the action worked.")
	return status + "\n\n" + body.String()
}
