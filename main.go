package main

import (
	"fmt"
	"os"
	"time"
)

func help() {
	fmt.Println(`Usage: checky [option] [--long]

Options:
-cpu     Show CPU usage
-mem     Show memory usage
--long   Show detailed information
--help   Display help text`)
}

func getCPUUsage() (float32, error) {
	tot1, idle1, err := cpuInfo()
	if err != nil {
		return 0, err
	}

	time.Sleep(time.Second)

	tot2, idle2, err := cpuInfo()
	if err != nil {
		return 0, err
	}
	tot := tot2 - tot1
	idle := idle2 - idle1

	return float32(tot-idle) / float32(tot) * 100, nil
}

func main() {
	if len(os.Args) < 2 || len(os.Args) > 3 {
		help()
		return
	}

	command := os.Args[1]
	long := false

	if len(os.Args) == 3 {
		if os.Args[2] != "--long" {
			fmt.Println("Unknown option:", os.Args[2])
			help()
			return
		}
		long = true
	}

	switch command {
	case "-cpu":
		data, err := getCPUUsage()
		if err != nil {
			fmt.Println("Error getting CPU info:", err)
			return
		}
		if long {
			fmt.Printf("CPU Usage: %.2f%%\n", data)
		} else {
			fmt.Printf("%.2f%%\n", data)
		}
	case "-mem":
		data, err := memInfo()
		if err != nil {
			fmt.Println("Error getting memory info:", err)
			return
		}
		available := data[0]
		used := data[1]
		total := available + used

		if total <= 0 {
			fmt.Println("Invalid memory information")
			return
		}
		usage := float64(used) / float64(total) * 100

		if long {
			fmt.Printf("Total Memory: %.2f GiB\n", float64(total)/1048576)
			fmt.Printf("Used Memory: %.2f GiB\n", float64(used)/1048576)
			fmt.Printf("Available Memory: %.2f GiB\n", float64(available)/1048576)
			fmt.Printf("Memory Usage: %.2f%%\n", usage)
		} else {
			fmt.Printf("%.2f%%\n", usage)
		}

	case "--help":
		if len(os.Args) == 2 {
			help()
		} else {
			fmt.Println("Unknown option: --long")
			help()
		}

	default:
		fmt.Printf("Unknown option: [%s]\n", command)
		help()
	}
}
