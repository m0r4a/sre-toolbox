package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// dProcessInfo stores info about processes in D state (uninterruptible sleep)
type dProcessInfo struct {
	pid   string
	wchan string
}

// This function recieves a process number in a string form
// and returns it's state
func readProcessState(pid string) (string, error) {
	dat, err := os.ReadFile("/proc/" + pid + "/stat")
	if err != nil {
		fmt.Printf("Error reading the stat file of PID %s: %s", pid, err)
	}

	// This gets the third field of proc_pid_stat which is
	// the state of a process
	i := strings.LastIndexByte(string(dat), ')')
	return string(dat[i+2]), nil
}

func main() {
	dirs, err := os.ReadDir("/proc")
	if err != nil {
		fmt.Printf("Error reading /proc: %s", err)
	}

	psStates := make(map[string]int)
	var dat []byte
	var psState string
	var dProcesses []dProcessInfo

	for _, v := range dirs {
		pid := v.Name()

		// Break the loop if the file isn't a PID
		if _, err = strconv.Atoi(pid); err != nil {
			continue
		}

		psState, err = readProcessState(pid)
		if err != nil {
			fmt.Printf("Error reading the process state: %s", err)
		}

		// Add a count for whatever process state there is
		psStates[psState] += 1

		if psState == "D" {
			dat, err = os.ReadFile("/proc/" + pid + "/wchan")
			if err != nil {
				fmt.Printf("Error reading the wchan file of process %s: %s", pid, err)
			}

			dProcesses = append(dProcesses, dProcessInfo{pid: pid, wchan: string(dat)})
		}
	}

	for k, v := range psStates {
		fmt.Printf("%d  %s\n", v, k)
	}

	for _, v := range dProcesses {
		fmt.Printf("\nProcess with pid: %s, is sleeping at: %s\n", v.pid, v.wchan)
	}

	dat, err = os.ReadFile("/proc/loadavg")
	if err != nil {
		fmt.Printf("Error reading the load average: %s", err)
	}

	fmt.Printf("\nCurrent load average: %s", string(dat))

	dat, err = os.ReadFile("/proc/pressure/io")
	if err != nil {
		fmt.Printf("Error reading the i/o pressure: %s", err)
	}

	fmt.Printf("\nCurrent i/o pressure:\n%s", string(dat))
}
