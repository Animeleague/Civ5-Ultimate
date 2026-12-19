//go:build player

package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

const testOneAdminLauncher = "e102198f38ab4919108f6b612a89a30d3d6a759d112b097e06be271f2d1790f5"
const testSixDELauncher = "36a5310e79efbf8f63af940b29d719df4acb358516d9bd7eb5525612439f08ce"
const foundationFourLauncher = "cc7d9c6e47495b834c01d8d109ea4ad33eeea40286845de91aa03f1870d31c3a"
const foundationThreeLauncher = "4675db032e435d0e770e6c2bc2d4018f4d1a0041dd03b93bdfb6105c54184e99"
const testEightLauncher = "46a9530c5c55c0be675b9b35d184e994f80a0476d22ad12392d3147f6d95155b"
const testSevenLauncher = "f09d72f6f0a62d4b7b02dd8501062e7ec3ea5ae5b14928f0126f99ad9593dcf3"
const testSixLauncher = "e87cb482d7e09306f7fbc81aa3f68483e26cef48c5ca81c1c40caddc36fa97f7"

type entryChange struct {
	dest, staged, backup string
	before               []byte
	saved, published     bool
}

type moveEntry func(string, string) error

// Both moves must refuse an existing destination. On Windows moveLink uses
// MoveFileW, avoiding replace-over-existing on an executable mapped by Windows.
func retryMove(move moveEntry, from, to string) error {
	for attempt := 0; ; attempt++ {
		err := move(from, to)
		if err == nil || attempt >= 6 || !(errors.Is(err, os.ErrPermission) || errors.Is(err, syscall.Errno(32)) || errors.Is(err, syscall.Errno(33))) {
			return err
		}
		time.Sleep(time.Duration(attempt+1) * 100 * time.Millisecond)
	}
}

func (c *entryChange) undo(move moveEntry) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	if c.published {
		if !bytes.Equal(get(c.dest, 64<<20), launcherImage) || retryMove(move, c.dest, c.staged) != nil {
			return false
		}
	}
	if c.saved {
		return retryMove(move, c.backup, c.dest) == nil
	}
	return true
}

func installEntries(g string, move moveEntry, running func(string) bool) {
	var changes []*entryChange
	for _, dest := range []string{appPath(g), steamPath(g)} {
		c := &entryChange{dest: dest}
		if exists(dest) {
			c.before = get(dest, 64<<20)
			if bytes.Equal(c.before, launcherImage) {
				continue
			}
			sum := hash(c.before)
			require((dest == appPath(g) && sum == previousLauncher) || sum == testTwoLauncher || sum == testThreeLauncher || sum == testFourLauncher || sum == testFiveLauncher || sum == testSixLauncher || sum == testSevenLauncher || sum == testEightLauncher || sum == foundationThreeLauncher || sum == foundationFourLauncher || sum == testSixDELauncher || sum == testOneAdminLauncher, "Unknown %s. It was left alone.", filepath.Base(dest))
		}
		changes = append(changes, c)
	}
	if len(changes) == 0 {
		return
	}
	dir, e := os.MkdirTemp(appFolder(g), "setup-")
	check(e)
	defer os.Remove(dir)
	for _, c := range changes {
		c.staged = filepath.Join(dir, filepath.Base(c.dest))
		c.backup = c.staged + ".previous"
		save(c.staged, launcherImage)
		defer os.Remove(c.staged)
		require(bytes.Equal(get(c.staged, 64<<20), launcherImage), "Launcher copy failed.")
	}
	for _, c := range changes {
		if c.before != nil {
			name := filepath.Base(c.dest)
			for i := 0; i < 8 && running(name); i++ {
				time.Sleep(250 * time.Millisecond)
			}
			require(!running(name), "%s is still running. Close the chooser, then retry. If it stays open, restart Windows and run setup before opening the game.", name)
		}
	}
	require(!playing() && !pending(g), "Close Civ V and wait for Steam to finish starting, then retry.")
	defer func() {
		if problem := recover(); problem != nil {
			ok := true
			for i := len(changes) - 1; i >= 0; i-- {
				if !changes[i].undo(move) {
					ok = false
				}
			}
			if !ok {
				panic(fmt.Errorf("Launcher rollback incomplete. Keep %s and rerun setup before playing.", dir))
			}
			panic(problem)
		}
	}()
	for _, c := range changes {
		name := filepath.Base(c.dest)
		blocked := func(err error) {
			if err != nil {
				panic(fmt.Errorf("Windows could not move %s. Close the chooser and retry. If this persists, restart Windows and check folder permissions. (%v)", name, err))
			}
		}
		if c.before != nil {
			require(bytes.Equal(get(c.dest, 64<<20), c.before), "Launcher changed during update.")
			blocked(retryMove(move, c.dest, c.backup))
			c.saved = true
			require(bytes.Equal(get(c.backup, 64<<20), c.before), "Launcher changed during update.")
		}
		blocked(retryMove(move, c.staged, c.dest))
		c.published = true
	}
	require(launcherInstalled(g), "Launcher verification failed. Retry setup.")
	for _, c := range changes {
		if c.saved {
			os.Remove(c.backup)
		}
	}
}
