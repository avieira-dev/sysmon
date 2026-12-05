package main

import (
	"fmt"
	"time"

	"github.com/avieira-dev/sysmon/internal/cpu"
	"github.com/avieira-dev/sysmon/internal/procfs"
)

func main() {
	previousStats, err := procfs.ReadCPUStats()
	if err != nil {
		fmt.Println("[ERROR]", err)
		return
	}

	time.Sleep(time.Second)

	currentStats, err := procfs.ReadCPUStats()
	if err != nil {
		fmt.Println("[ERROR]", err)
		return
	}

	usage, err := cpu.CalculateUsage(previousStats, currentStats)
	if err != nil {
		fmt.Println("[ERROR]", err)
		return
	}

	fmt.Printf("CPU Usage (without IOWait): %.2f%%\n", usage.WithoutIOWait)

	if usage.WithIOWaitAvailable {
		fmt.Printf("CPU usage (with IOWait): %.2f%%\n", usage.WithIOWait)
	} else {
		fmt.Printf("CPU usage (with IOWait): unavailable")
	}
}
