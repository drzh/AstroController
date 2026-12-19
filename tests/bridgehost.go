//go:build ignore

// Desktop test harness for the same exported lifecycle that Kotlin calls.
package main

import (
	"astrocontroller/platform/android/bridge"
	"bufio"
	"fmt"
	"os"
)

func main() {
	defer bridge.Stop()
	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		switch in.Text() {
		case "resume", "inspect":
			start := bridge.Start
			if in.Text() == "inspect" {
				start = bridge.StartReadOnly
			}
			address, err := start(os.Args[1])
			if err != nil {
				panic(err)
			}
			fmt.Println(address)
		case "pause":
			bridge.Stop()
			fmt.Println("paused")
		}
	}
}
