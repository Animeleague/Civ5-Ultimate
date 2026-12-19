//go:build player

package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Upgrade only exact copies of our previous distributions.
const testFiveLauncher = "6c42e73da3d2471048884046486af69b946c689f0e0f54b95f703b392df15e44"
const testFourLauncher = "5e107f7ef75bae8562a4dbf566e6f6c31e2a8e328f048ba9b74d7408355f82b4"
const testThreeLauncher = "007a763a865e2135873174b365bd0f6550210fbb19a05ab3c8c94d357a2073fe"
const testTwoLauncher = "6cd937ee1d08af3b86bcab0c9e50f89121ec489cdf9b31669fb07002ed657343"
const previousLauncher = "7197e73632687d78e6059e831116dc3ea4bf106ea63ee8d3e95a27f93139069e"

func chooserAvailable(g string) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	expectDir(appFolder(g))
	return bytes.Equal(get(appPath(g), 64<<20), get(steamPath(g), 64<<20))
}

// A missing chooser must not turn a parked copy into a Standard launch.
// A completed uninstall is the only normal exception.
func defaultGame(g string, args []string) {
	require(len(args) > 0, "Run Civilization V through Steam.")
	var done <-chan error
	withPackLock(g, func() {
		require(!pending(g), "Another launch is in progress.")
		v := inspectModes(g)
		setMode(g, v, v.Match, func() { done = runGame(g, args) })
	})
	check(<-done)
}

// Called by the owner of this exact Standard session. Never swap DLC
// under a running game, a fresh installation or a later Steam request.
func returnUltimate(g, stamp string) {
	if stamp == "" {
		return
	}
	for playing() {
		time.Sleep(time.Second)
	}
	withPackLock(g, func() {
		if pending(g) {
			return
		}
		v := inspectModes(g)
		if !v.Parked {
			return
		}
		require(v.Stamp == stamp, "The Standard session ended with different pack files. Run setup.")
		setMode(g, v, true, func() {})
	})
}

func watchChild(g, stamp string, done <-chan error) <-chan error {
	if stamp == "" {
		return done
	}
	result := make(chan error, 1)
	go func() {
		defer func() {
			if x := recover(); x != nil {
				result <- fmt.Errorf("Check Ultimate before multiplayer. %v", x)
			}
		}()
		err := <-done
		returnUltimate(g, stamp)
		result <- err
	}()
	return result
}

func (s *welcomeScreen) finishLaunch() {
	if s.done != nil {
		err := <-s.done
		returnUltimate(s.Game, s.restoreStamp)
		check(err)
		return
	}
	g := s.pendingGame
	if g == "" {
		return
	}
	// When Steam uses the wrapper it consumes the ticket and owns cleanup.
	// Without Steam integration we observe the game from the desktop launcher.
	p := ticketPath(g)
	for pending(g) && !playing() {
		time.Sleep(250 * time.Millisecond)
	}
	// Steam may take the ticket as the timeout expires. A consumed
	// ticket belongs to the wrapper even when the child exits immediately.
	for i := 0; i < 50 && exists(p) && exists(filepath.Join(g, "Civ5PackBackups", "in-progress")); i++ {
		time.Sleep(100 * time.Millisecond)
	}
	if !exists(p) {
		return
	}
	if string(get(p, 128)) != s.handoff {
		return
	}
	if e := os.Remove(p); os.IsNotExist(e) {
		return
	} else {
		check(e)
	}
	returnUltimate(g, s.restoreStamp)
}
