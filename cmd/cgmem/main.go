package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"
)

type CgroupStats struct {
	MemCurrent int64
	MemMax     string // number in a string form or "max"
	MemEvents  map[string]int64
	MemStat    map[string]int64
	CPUMax     string
	CPUStat    map[string]int64
}

func readCgroupStats(basePath string) CgroupStats {
	return CgroupStats{
		MemCurrent: readIntFile(path.Join(basePath, "memory.current")),
		MemMax:     readStringFile(path.Join(basePath, "memory.max")),
		MemEvents:  readKVFile(path.Join(basePath, "memory.events")),
		MemStat:    readKVFile(path.Join(basePath, "memory.stat")),
		CPUMax:     readStringFile(path.Join(basePath, "cpu.max")),
		CPUStat:    readKVFile(path.Join(basePath, "cpu.stat")),
	}
}

func readStringFile(path string) string {
	dat, err := os.ReadFile(path)
	if err != nil {
		return "N/A"
	}
	return strings.TrimSpace(string(dat))
}

func readIntFile(path string) int64 {
	val, err := strconv.ParseInt(readStringFile(path), 10, 64)
	if err != nil {
		return 0
	}
	return val
}

func mapKVFile(fileData []byte) map[string]int64 {
	parsedFile := make(map[string]int64)
	kvLineRe := regexp.MustCompile(`^(?P<key>[\w.]+)\s(?P<value>\d+)$`)
	keyIdx := kvLineRe.SubexpIndex("key")
	valIdx := kvLineRe.SubexpIndex("value")

	for line := range bytes.SplitSeq(bytes.TrimSpace(fileData), []byte("\n")) {
		match := kvLineRe.FindStringSubmatch(string(line))
		key := string(match[keyIdx])

		val, err := strconv.ParseInt(match[valIdx], 10, 64)
		if err != nil {
			continue
		}
		parsedFile[key] = val
	}

	return parsedFile
}

func readKVFile(path string) map[string]int64 {
	dat, err := os.ReadFile(path)
	if err != nil {
		return map[string]int64{}
	}
	return mapKVFile(dat)
}

func formatBytes(b int64) string {
	const (
		KiB = 1024
		MiB = KiB * 1024
		GiB = MiB * 1024
	)

	switch {
	case b >= GiB:
		return fmt.Sprintf("%.2f GiB", float64(b)/float64(GiB))
	case b >= MiB:
		return fmt.Sprintf("%.2f MiB", float64(b)/float64(MiB))
	case b >= KiB:
		return fmt.Sprintf("%.2f KiB", float64(b)/float64(KiB))
	default:
		return fmt.Sprintf("%d B", b)
	}
}

func formatLimit(val string) string {
	if val == "max" || val == "N/A" {
		return val
	}
	b, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return val
	}
	return formatBytes(b)
}

func main() {
	pidPtr := flag.Int("p", 0, "Type the PID you want")
	flag.Parse()

	if *pidPtr == 0 {
		fmt.Println("Please provide a pid value with -p flag")
		return
	}

	cgroupFile, err := os.ReadFile("/proc/" + strconv.Itoa(*pidPtr) + "/cgroup")
	if err != nil {
		fmt.Println("Error reading the cgroup file of pid", *pidPtr)
	}

	var cgroupRelPath []byte
	for line := range bytes.SplitSeq(cgroupFile, []byte("\n")) {
		if v, found := bytes.CutPrefix(line, []byte("0::")); found {
			cgroupRelPath = v
			break
		}
	}

	basePath := path.Join("/sys/fs/cgroup/" + string(cgroupRelPath) + "/")
	cgroupStats := readCgroupStats(basePath)

	memWorkingSet := formatBytes(max(cgroupStats.MemCurrent - cgroupStats.MemStat["inactive_file"]))

	fmt.Printf("Memory working set: %s\n", memWorkingSet)
	fmt.Println("nr_throttled:", cgroupStats.CPUStat["nr_throttled"])
	fmt.Println("throttled_userc:", cgroupStats.CPUStat["throttled_userc"])
}
