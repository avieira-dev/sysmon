package procfs

import "testing"

type testCPU struct {
	name     string
	stats    CPUStats
	expected uint64
	wantErr  bool
}

func TestCPUStatsTotal(t *testing.T) {
	testCases := []testCPU{
		{
			name:     "all_counters_zero",
			stats:    CPUStats{},
			expected: 0,
		},
		{
			name: "normal_sum",
			stats: CPUStats{
				User:      100,
				Nice:      20,
				System:    30,
				Idle:      450,
				IOWait:    5,
				IRQ:       2,
				SoftIRQ:   3,
				Steal:     1,
				Guest:     1,
				GuestNice: 1,
			},
			expected: 611,
		},
		{
			name: "maximum_uint64",
			stats: CPUStats{
				User:      9_000_000_000_000_000_000,
				Nice:      9_446_744_073_709_551_615,
				System:    0,
				Idle:      0,
				IOWait:    0,
				IRQ:       0,
				SoftIRQ:   0,
				Steal:     0,
				Guest:     0,
				GuestNice: 0,
			},
			expected: 18_446_744_073_709_551_615,
		},
		{
			name: "overflow_detected",
			stats: CPUStats{
				User:      9_000_000_000_000_000_000,
				Nice:      9_446_744_073_709_551_640,
				System:    0,
				Idle:      0,
				IOWait:    0,
				IRQ:       0,
				SoftIRQ:   0,
				Steal:     0,
				Guest:     0,
				GuestNice: 0,
			},
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			total, err := tc.stats.Total()

			if err != nil {
				if !tc.wantErr {
					t.Fatalf("Total() returned unexpected error: %v", err)
				}

				return
			}

			if tc.wantErr {
				t.Fatal("Total() expected an error, got nil")
			}

			if total != tc.expected {
				t.Fatalf("Total() = %d, want %d", total, tc.expected)
			}
		})
	}
}
