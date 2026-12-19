package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"

	"fmt"
	"os"

	"strings"
	"time"
)

const footer = "CIV5PACK-1C-R2!"

var keyboard = bufio.NewReader(os.Stdin)

func prompt(msg string) string {
	fmt.Print(msg, ": ")
	s, _ := keyboard.ReadString('\n')
	s = strings.Trim(strings.TrimSpace(s), "\"")
	require(s != "", "No selection")
	return s
}
func confirm(q string) bool {
	fmt.Print(q, " [y/N] ")
	s, _ := keyboard.ReadString('\n')
	s = strings.ToLower(strings.TrimSpace(s))
	return s == "y" || s == "yes"
}
func combine(stub, archive []byte) []byte {
	data := append(bytes.Clone(stub), archive...)
	h := sha256.Sum256(archive)
	data = append(data, h[:]...)
	data = binary.LittleEndian.AppendUint64(data, uint64(len(archive)))
	return append(data, footer...)
}
func embedded(exe []byte) []byte {
	if !bytes.HasSuffix(exe, []byte(footer)) {
		return nil
	}
	n := len(exe) - len(footer) - 40
	require(n >= 0, "Incomplete installer")
	size := binary.LittleEndian.Uint64(exe[n+32 : n+40])
	require(size > 0 && size < uint64(n) && size <= 96<<20, "Damaged installer length")
	data := exe[n-int(size) : n]
	actual := sha256.Sum256(data)
	require(bytes.Equal(actual[:], exe[n:n+32]), "Damaged installer payload")
	return data
}
func execute() (code int) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println("\nStopped:", e)
			code = 1
		}
	}()
	run()
	return
}
func main() {
	c := execute()
	if pauseOnExit(c) {
		fmt.Print("\nPress Enter to close.")
		keyboard.ReadString('\n')
	} else if c == 0 && len(os.Args) == 1 {
		time.Sleep(2200 * time.Millisecond)
	}
	os.Exit(c)
}
