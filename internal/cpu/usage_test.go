package cpu

import (
	"math"
	"testing"

	"github.com/avieira-dev/sysmon/internal/procfs"
)

type testCPUUsage struct {
	name     string
	previous procfs.CPUStats
	current  procfs.CPUStats
	expected CPUUsage
	wantErr  bool
}

func TestCalculateUsage(t *testing.T) {
	maxUint64 := ^uint64(0)

	testCases := []testCPUUsage{
		{
			name:     "usage_80_percent",
			previous: procfs.CPUStats{},
			current: procfs.CPUStats{
				User: 80,
				Idle: 20,
			},
			expected: CPUUsage{
				WithoutIOWait:       80.0,
				WithIOWait:          80.0,
				WithIOWaitAvailable: true,
			},
		},
		{
			name:     "usage_zero_percent",
			previous: procfs.CPUStats{},
			current: procfs.CPUStats{
				Idle: 100,
			},
			expected: CPUUsage{
				WithoutIOWait:       0.0,
				WithIOWait:          0.0,
				WithIOWaitAvailable: true,
			},
		},
		{
			name:     "usage_100_percent",
			previous: procfs.CPUStats{},
			current: procfs.CPUStats{
				User: 100,
			},
			expected: CPUUsage{
				WithoutIOWait:       100.0,
				WithIOWait:          100.0,
				WithIOWaitAvailable: true,
			},
		},
		{
			name:     "usage_fractional_with_iowait",
			previous: procfs.CPUStats{},
			current: procfs.CPUStats{
				User:   30,
				Idle:   40,
				IOWait: 10,
			},
			expected: CPUUsage{
				WithoutIOWait:       30.0 / 70.0 * 100.0,
				WithIOWait:          50.0,
				WithIOWaitAvailable: true,
			},
		},
		{
			name: "iowait_counter_unchanged",
			previous: procfs.CPUStats{
				User:   100,
				Idle:   100,
				IOWait: 50,
			},
			current: procfs.CPUStats{
				User:   150,
				Idle:   150,
				IOWait: 50,
			},
			expected: CPUUsage{
				WithoutIOWait:       50.0,
				WithIOWait:          50.0,
				WithIOWaitAvailable: true,
			},
		},
		{
			name: "iowait_counter_decreased",
			previous: procfs.CPUStats{
				User:   100,
				Idle:   100,
				IOWait: 50,
			},
			current: procfs.CPUStats{
				User:   150,
				Idle:   150,
				IOWait: 20,
			},
			expected: CPUUsage{
				WithoutIOWait:       50.0,
				WithIOWaitAvailable: false,
			},
		},
		{
			name: "zero_cpu_delta_without_iowait",
			previous: procfs.CPUStats{
				IOWait: 10,
			},
			current: procfs.CPUStats{
				IOWait: 20,
			},
			wantErr: true,
		},
		{
			name: "user_counter_decreased",
			previous: procfs.CPUStats{
				User: 1,
			},
			current: procfs.CPUStats{},
			wantErr: true,
		},
		{
			name: "nice_counter_decreased",
			previous: procfs.CPUStats{
				Nice: 1,
			},
			current: procfs.CPUStats{},
			wantErr: true,
		},
		{
			name: "system_counter_decreased",
			previous: procfs.CPUStats{
				System: 1,
			},
			current: procfs.CPUStats{},
			wantErr: true,
		},
		{
			name: "idle_counter_decreased",
			previous: procfs.CPUStats{
				Idle: 1,
			},
			current: procfs.CPUStats{},
			wantErr: true,
		},
		{
			name: "irq_counter_decreased",
			previous: procfs.CPUStats{
				IRQ: 1,
			},
			current: procfs.CPUStats{},
			wantErr: true,
		},
		{
			name: "softirq_counter_decreased",
			previous: procfs.CPUStats{
				SoftIRQ: 1,
			},
			current: procfs.CPUStats{},
			wantErr: true,
		},
		{
			name: "steal_counter_decreased",
			previous: procfs.CPUStats{
				Steal: 1,
			},
			current: procfs.CPUStats{},
			wantErr: true,
		},
		{
			name:     "without_iowait_delta_overflow",
			previous: procfs.CPUStats{},
			current: procfs.CPUStats{
				User: maxUint64,
				Nice: 1,
			},
			wantErr: true,
		},
		{
			name:     "with_iowait_delta_overflow",
			previous: procfs.CPUStats{},
			current: procfs.CPUStats{
				User:   maxUint64 - 1,
				System: 1,
				IOWait: 1,
			},
			wantErr: true,
		},
		{
			name:     "guest_counters_not_double_counted",
			previous: procfs.CPUStats{},
			current: procfs.CPUStats{
				User:  100,
				Guest: 80,
			},
			expected: CPUUsage{
				WithoutIOWait:       100.0,
				WithIOWait:          100.0,
				WithIOWaitAvailable: true,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			usage, err := CalculateUsage(tc.previous, tc.current)

			if err != nil {
				if !tc.wantErr {
					t.Fatalf("CalculateUsage() returned unexpected error: %v", err)
				}

				return
			}

			if tc.wantErr {
				t.Fatal("CalculateUsage() expected an error, got nil")
			}

			if math.Abs(usage.WithoutIOWait-tc.expected.WithoutIOWait) > 1e-9 {
				t.Fatalf("CalculateUsage().WithoutIOWait = %f, want %f",
					usage.WithoutIOWait, tc.expected.WithoutIOWait)
			}

			if usage.WithIOWaitAvailable != tc.expected.WithIOWaitAvailable {
				t.Fatalf("CalculateUsage().WithIOWaitAvailable = %t, want %t",
					usage.WithIOWaitAvailable, tc.expected.WithIOWaitAvailable)
			}

			if usage.WithIOWaitAvailable &&
				math.Abs(usage.WithIOWait-tc.expected.WithIOWait) > 1e-9 {
				t.Fatalf("CalculateUsage().WithIOWait = %f, want %f",
					usage.WithIOWait, tc.expected.WithIOWait)
			}
		})
	}
}
