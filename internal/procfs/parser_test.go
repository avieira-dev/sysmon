package procfs

import "testing"

type testCase struct {
	name          string
	input         string
	expected      CPUStats
	expectedError bool
}

func TestParseCPUStats(t *testing.T) {
	testCases := []testCase{
		{
			name:  "valid_input",
			input: "cpu 100 20 30 450 5 2 3 1 0 0",
			expected: CPUStats{
				User:      100,
				Nice:      20,
				System:    30,
				Idle:      450,
				IOWait:    5,
				IRQ:       2,
				SoftIRQ:   3,
				Steal:     1,
				Guest:     0,
				GuestNice: 0,
			},
		},
		{
			name:          "invalid_identifier",
			input:         "processor 100 20 30 450 5 2 3 1 0 0",
			expectedError: true,
		},
		{
			name:          "insufficient_fields",
			input:         "cpu 100 20 30 450 0",
			expectedError: true,
		},
		{
			name:          "non_numeric_value",
			input:         "cpu 100 20 abc 450 5 2 3 1 0 0",
			expectedError: true,
		},
		{
			name:          "value_overflow",
			input:         "cpu 18446744073709551616 20 30 450 5 2 3 1 0 0",
			expectedError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := parseCPUStats(tc.input)

			if tc.expectedError {
				if err == nil {
					t.Fatal("expected an error, but got nil")
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if result != tc.expected {
				t.Errorf("expected %+v, got %+v", tc.expected, result)
			}
		})
	}
}
