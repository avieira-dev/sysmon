package cpu

import (
	"errors"

	"github.com/avieira-dev/sysmon/internal/procfs"
)

type CPUUsage struct {
	WithoutIOWait       float64
	WithIOWait          float64
	WithIOWaitAvailable bool
}

func CalculateUsage(previous, current procfs.CPUStats) (CPUUsage, error) {
	if err := validateCounters(previous, current); err != nil {
		return CPUUsage{}, err
	}

	deltas := [7]uint64{
		current.User - previous.User,
		current.Nice - previous.Nice,
		current.System - previous.System,
		current.Idle - previous.Idle,
		current.IRQ - previous.IRQ,
		current.SoftIRQ - previous.SoftIRQ,
		current.Steal - previous.Steal,
	}

	var totalWithoutIOWait uint64

	for _, delta := range deltas {
		if delta > ^uint64(0)-totalWithoutIOWait {
			return CPUUsage{}, errors.New("CPU delta overflow detected")
		}

		totalWithoutIOWait += delta
	}

	if totalWithoutIOWait == 0 {
		return CPUUsage{}, errors.New("CPU delta without IOWait is zero")
	}

	deltaIdle := current.Idle - previous.Idle

	usage := CPUUsage{
		WithoutIOWait: float64(totalWithoutIOWait-deltaIdle) / float64(totalWithoutIOWait) * 100.0,
	}

	if current.IOWait < previous.IOWait {
		return usage, nil
	}

	deltaIOWait := current.IOWait - previous.IOWait

	if deltaIOWait > ^uint64(0)-totalWithoutIOWait {
		return CPUUsage{}, errors.New("CPU delta with IOWait overflow detected")
	}

	totalWithIOWait := totalWithoutIOWait + deltaIOWait

	usage.WithIOWait = float64(totalWithIOWait-deltaIdle) / float64(totalWithIOWait) * 100.0

	usage.WithIOWaitAvailable = true

	return usage, nil
}

func validateCounters(previous, current procfs.CPUStats) error {
	if current.User < previous.User {
		return errors.New("user counter decreased")
	}

	if current.Nice < previous.Nice {
		return errors.New("nice counter decreased")
	}

	if current.System < previous.System {
		return errors.New("system counter decreased")
	}

	if current.Idle < previous.Idle {
		return errors.New("idle counter decreased")
	}

	if current.IRQ < previous.IRQ {
		return errors.New("irq counter decreased")
	}

	if current.SoftIRQ < previous.SoftIRQ {
		return errors.New("softirq counter decreased")
	}

	if current.Steal < previous.Steal {
		return errors.New("steal counter decreased")
	}

	return nil
}
