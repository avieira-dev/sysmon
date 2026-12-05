package procfs

import "errors"

type CPUStats struct {
	User      uint64
	Nice      uint64
	System    uint64
	Idle      uint64
	IOWait    uint64
	IRQ       uint64
	SoftIRQ   uint64
	Steal     uint64
	Guest     uint64
	GuestNice uint64
}

func (s CPUStats) Total() (uint64, error) {
	stats := [8]uint64{s.User, s.Nice, s.System, s.Idle, s.IOWait, s.IRQ, s.SoftIRQ, s.Steal}

	var total uint64

	for _, value := range stats {
		if value > ^uint64(0)-total {
			return 0, errors.New("overflow detected")
		}

		total += value
	}

	return total, nil
}
