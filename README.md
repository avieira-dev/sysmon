<div align="center">
    <h1>sysmon</h1>
    <p>A Linux system monitoring tool written in Go, designed to collect and analyze system resource information.</p>
    <p>
        <img src="https://img.shields.io/badge/status-in%20development-yellow?style=flat-square" />
        <img src="https://img.shields.io/badge/platform-Linux-FCC624?style=flat-square&logo=linux&logoColor=black" />
        <img src="https://img.shields.io/badge/language-Go-00ADD8?style=flat-square&logo=go&logoColor=white" />
        <img src="https://img.shields.io/badge/interface-CLI-1f6feb?style=flat-square" />
    </p>
</div>

---

## Table of Contents

- [Overview](#overview)
- [Features](#features)
- [Installation](#installation)
    - [Requirements](#requirements)
    - [Steps](#steps)
        - [Clone](#1-clone-the-repository)
        - [Build](#2-build-the-project)
- [Usage](#usage)
- [CPU Monitoring](#cpu-monitoring)
    - [CPU Statistics](#cpu-statistics)
    - [CPU Utilization](#cpu-utilization)
    - [IOWait Considerations](#iowait-considerations)
- [Architecture](#architecture)
- [Running Tests](#running-tests)
- [Project Structure](#project-structure)
- [Roadmap](#roadmap)
- [Author](#author)
- [License](#license)

---

## Overview

**Sysmon** is a Linux system monitoring tool developed in Go. Its goal is to collect, process, and present system resource information through a lightweight command-line interface.

By combining low-level system information with Go's capabilities, Sysmon aims to provide a foundation for monitoring system resources and analyzing system activity.

> [!WARNING]
> **Sysmon is currently under active development.**
>
> The project is in its early stages. Features, architecture, and interfaces may change as development progresses. Only the functionality explicitly documented as implemented should be considered available.

---

## Features

- **CPU Statistics Collection:** Reads aggregate CPU time counters from the Linux `/proc/stat` interface.
- **CPU Data Parsing:** Extracts and converts the ten CPU counters into a structured Go representation.
- **CPU Utilization Calculation:** Calculates CPU utilization using consecutive samples of CPU time counters.
- **Multiple CPU Metrics:** Provides CPU utilization calculations with and without IOWait.
- **Input Validation:** Checks CPU identifiers, field quantities, numeric values, and counter consistency.
- **Overflow Detection:** Detects unsigned integer overflow during CPU counter aggregation and utilization calculations.
- **Error Handling:** Provides contextual errors when reading, parsing, or processing CPU statistics fails.
- **Unit Testing:** Includes automated tests covering parsing, validation, CPU utilization, and arithmetic edge cases.
- **Lightweight Architecture:** Separates system information reading, data parsing, CPU statistics, and utilization calculations.

---

## Installation

### Requirements

- Linux-based operating system.
- Go 1.26.8 or later.
- Git.

### Steps

#### 1. Clone the repository

```bash
git clone https://github.com/avieira-dev/sysmon.git
cd sysmon
```

#### 2. Build the project

```bash
go build -o sysmon ./cmd/sysmon
```

> [!NOTE]
> The executable will be generated in the project root directory.

---

## Usage

During the current development stage, Sysmon can be executed directly using Go:

```bash
go run ./cmd/sysmon
```

Alternatively, build the project and run the generated executable:

```bash
go build -o sysmon ./cmd/sysmon
./sysmon
```

The current implementation:

1. Reads an initial snapshot of aggregate CPU time counters from `/proc/stat`.
2. Waits for one second.
3. Reads a second snapshot.
4. Calculates CPU utilization based on the differences between both samples.
5. Displays the resulting CPU utilization metrics.

Example output:

```text
CPU Usage (without IOWait): 5.23%
CPU Usage (with IOWait): 6.07%
```

The values above are illustrative. Actual results depend on system activity and sampling conditions.

> [!NOTE]
> Starting with the first release, installation instructions will be provided to make Sysmon available as a system-wide command, allowing it to be executed from any directory in the terminal.

---

## CPU Monitoring

Sysmon currently implements aggregate CPU monitoring using the Linux `/proc/stat` interface.

The file provides cumulative CPU time counters, which represent the amount of time spent in different CPU execution states since the system started.

### CPU Statistics

The current implementation extracts the following ten CPU counters:

| Field       | Description                                                                                         |
|:------------|:----------------------------------------------------------------------------------------------------|
| `User`      | Time spent executing user-space processes.                                                          |
| `Nice`      | Time spent executing user-space processes with adjusted nice priority.                              |
| `System`    | Time spent executing kernel code.                                                                   |
| `Idle`      | Time the CPU spent idle.                                                                            |
| `IOWait`    | Time CPUs spent waiting for I/O to complete.                                                        |
| `IRQ`       | Time spent processing hardware interrupts.                                                          |
| `SoftIRQ`   | Time spent processing software interrupts.                                                          |
| `Steal`     | Time a virtual CPU was unable to run because the hypervisor was executing another virtual machine.  |
| `Guest`     | Time spent running virtual CPUs for guest operating systems.                                        |
| `GuestNice` | Time spent running niced guest virtual CPUs.                                                        |

> [!IMPORTANT]
> These values represent accumulated CPU time counters, not CPU utilization percentages.
>
> CPU utilization is calculated by comparing two consecutive samples rather than interpreting an individual counter as a percentage.

The `Guest` and `GuestNice` counters are already included in `User` and `Nice`, respectively. Therefore, they must not be added again when calculating total CPU time, as this would result in double counting.

### CPU Utilization

CPU utilization is calculated by comparing two consecutive readings of `/proc/stat`.

The values provided by `/proc/stat` are cumulative counters. This means they increase as the system operates. A single reading cannot tell us how much time the CPU spent in each state during a specific interval.

To calculate CPU utilization, Sysmon takes two samples:

- **Previous sample:** the initial CPU counters.
- **Current sample:** the CPU counters collected after the sampling interval.

The difference between these samples tells us how much time was accumulated in each CPU state during that interval.

#### Understanding the calculation

Consider the following example with two samples collected one second apart:

| CPU Counter | Previous Sample | Current Sample | Time Accumulated |
|:------------|----------------:|---------------:|-----------------:|
| User        |           1,000 |          1,080 |               80 |
| Nice        |             100 |            110 |               10 |
| System      |             500 |            530 |               30 |
| Idle        |           2,000 |          2,050 |               50 |
| IOWait      |             200 |            220 |               20 |
| IRQ         |              50 |             55 |                5 |
| SoftIRQ     |             100 |            110 |               10 |
| Steal       |               0 |              0 |                0 |

The last column represents the difference between the current and previous samples.

For example, the `User` counter increased from 1,000 to 1,080. Therefore, 80 units of CPU time were accumulated in that state during the interval.

Sysmon performs this same calculation for each CPU counter.

The following example uses these differences to calculate the two CPU utilization metrics.

#### 1. CPU Usage Without IOWait

This metric excludes IOWait from the calculation.

First, Sysmon adds the accumulated time from the seven relevant counters:

- User: 80
- Nice: 10
- System: 30
- Idle: 50
- IRQ: 5
- SoftIRQ: 10
- Steal: 0

The sum is:

```text
80 + 10 + 30 + 50 + 5 + 10 + 0 = 185
```

This gives us a total of 185 units of CPU time, excluding IOWait.

Next, we identify how much of that time was spent outside the idle state.

Since 50 units were spent in `Idle`, we subtract them from the total:

```text
185 - 50 = 135
```

Now we have two values:

- Total CPU time considered: 185.
- CPU time outside the idle state: 135.

To obtain the utilization percentage, we divide the time outside the idle state by the total CPU time and multiply by 100:

```text
(135 / 185) * 100 = 72.97%
```

Therefore, **CPU Usage Without IOWait is approximately 72.97%**.

#### 2. CPU Usage With IOWait

This metric includes IOWait in the calculation and treats it as non-idle time.

We start with the total calculated previously:

```text
Total CPU time without IOWait = 185
```

Then, we add the accumulated IOWait time:

```text
185 + 20 = 205
```

The new total is 205 units of CPU time.

Because IOWait is considered non-idle time in this metric, we do not subtract it from the total. We only subtract the time spent in `Idle`:

```text
205 - 50 = 155
```

Now we have:

- Total CPU time considered: 205.
- CPU time outside the idle state: 155.

We calculate the utilization percentage in the same way:

```text
(155 / 205) * 100 = 75.61%
```

Therefore, **CPU Usage With IOWait is approximately 75.61%**.

#### Comparing both metrics

Using the same samples, we obtained:

| Metric         | Total CPU Time | Time Outside Idle | Utilization |
|:---------------|---------------:|------------------:|------------:|
| Without IOWait |            185 |               135 |      72.97% |
| With IOWait    |            205 |               155 |      75.61% |

The difference exists because each metric considers a different amount of total CPU time.

- `WithoutIOWait` excludes the time accumulated in IOWait.
- `WithIOWait` includes the time accumulated in IOWait and treats it as non-idle time.

These metrics provide two different interpretations of CPU utilization. They should not be treated as interchangeable measurements.

### IOWait Considerations

The Linux kernel documentation warns that the IOWait counter is not reliable in all circumstances and may decrease under certain conditions.

Consequently, Sysmon handles IOWait separately from the other CPU counters:

- A decrease in IOWait does not invalidate the other CPU utilization calculation.
- `WithoutIOWait` remains available as long as its required counters are valid.
- `WithIOWait` is marked unavailable when the IOWait counter decreases.
- If IOWait remains unchanged, both metrics are available and produce the same result.

> [!IMPORTANT]
> The CPU time counters are provided in units defined by the Linux kernel (`USER_HZ`), not directly in milliseconds. However, the utilization calculation uses differences between counters, so the time unit cancels out when calculating the percentage.

For further technical details, refer to the official Linux kernel documentation:

- [The `/proc/stat` documentation](https://docs.kernel.org/filesystems/proc.html#miscellaneous-kernel-statistics-in-proc-stat)

---

## Architecture

Sysmon separates system data collection, parsing, and CPU utilization calculations into distinct packages.

### `internal/procfs`

Responsible for interacting with the Linux `/proc` filesystem.

Its responsibilities include:

- Reading CPU statistics from `/proc/stat`.
- Parsing the CPU counters.
- Converting counter values into the `CPUStats` structure.
- Validating input data and detecting invalid values.
- Providing CPU counter aggregation through the `CPUStats.Total()` method, including overflow detection.

### `internal/cpu`

Responsible for CPU utilization calculations.

Its responsibilities include:

- Comparing consecutive CPU statistics samples.
- Calculating CPU counter differences.
- Validating counter consistency.
- Detecting arithmetic overflow.
- Calculating CPU utilization with and without IOWait.

### `cmd/sysmon`

Contains the application's entry point.

It coordinates CPU statistics collection, sampling intervals, utilization calculations, and output presentation.

---

## Running Tests

Run all project tests with:

```bash
go test ./...
```

To display detailed test execution, run:

```bash
go test ./internal/procfs -v
go test ./internal/cpu -v
```

The current test suite covers:

**CPU Statistics Parsing**

- Valid CPU statistics input.
- Invalid CPU identifiers.
- Insufficient input fields.
- Non-numeric CPU values.
- Values exceeding the `uint64` limit.

**CPU Statistics Aggregation**

- Zero-valued counters.
- Normal counter aggregation.
- Maximum `uint64` values.
- Integer overflow detection.

**CPU Utilization**

- Zero, fractional, and 100% utilization.
- CPU utilization with and without IOWait.
- Unchanged and decreased IOWait counters.
- Zero CPU counter deltas.
- Decreased CPU counters.
- Integer overflow during delta aggregation.
- IOWait delta overflow.
- Guest counters not being double-counted.

---

## Project Structure

```text
sysmon/
├── cmd/
│   └── sysmon/
│       └── main.go
├── internal/
│   ├── cpu/
│   │   ├── usage_test.go
│   │   └── usage.go
│   └── procfs/
│       ├── cpu_test.go
│       ├── cpu.go
│       ├── parser_test.go
│       ├── parser.go
│       └── reader.go
├── .gitignore
├── go.mod
├── LICENSE
└── README.md
```

---

## Roadmap

The roadmap represents the current development vision for Sysmon. Planned features and priorities may change as the project evolves, and new features may be added over time.

| Feature                                    | Status                      |
|:-------------------------------------------|:----------------------------|
| **CPU Monitoring**                         |                             |
| Linux `/proc/stat` CPU data collection     | ████████████████████ `100%` |
| CPU statistics parsing and validation      | ████████████████████ `100%` |
| Automated parser unit tests                | ████████████████████ `100%` |
| CPU utilization calculation                | ████████████████████ `100%` |
| CPU utilization with and without IOWait    | ████████████████████ `100%` |
| Automated CPU utilization tests            | ████████████████████ `100%` |
| Per-core CPU monitoring                    | ░░░░░░░░░░░░░░░░░░░░ `0%`   |
| **Memory Monitoring**                      |                             |
| RAM usage monitoring                       | ░░░░░░░░░░░░░░░░░░░░ `0%`   |
| Swap usage monitoring                      | ░░░░░░░░░░░░░░░░░░░░ `0%`   |
| Memory usage statistics                    | ░░░░░░░░░░░░░░░░░░░░ `0%`   |
| **Storage Monitoring**                     |                             |
| Disk usage monitoring                      | ░░░░░░░░░░░░░░░░░░░░ `0%`   |
| Filesystem information                     | ░░░░░░░░░░░░░░░░░░░░ `0%`   |
| Disk I/O statistics                        | ░░░░░░░░░░░░░░░░░░░░ `0%`   |
| **Network Monitoring**                     |                             |
| Network interface information              | ░░░░░░░░░░░░░░░░░░░░ `0%`   |
| Network traffic monitoring                 | ░░░░░░░░░░░░░░░░░░░░ `0%`   |
| Network throughput statistics              | ░░░░░░░░░░░░░░░░░░░░ `0%`   |
| **Process Monitoring**                     |                             |
| Process listing                            | ░░░░░░░░░░░░░░░░░░░░ `0%`   |
| Per-process CPU usage                      | ░░░░░░░░░░░░░░░░░░░░ `0%`   |
| Per-process memory usage                   | ░░░░░░░░░░░░░░░░░░░░ `0%`   |
| Process information and details            | ░░░░░░░░░░░░░░░░░░░░ `0%`   |
| **Terminal Interface**                     |                             |
| Interactive terminal interface             | ░░░░░░░░░░░░░░░░░░░░ `0%`   |
| Real-time monitoring and automatic refresh | ░░░░░░░░░░░░░░░░░░░░ `0%`   |
| Customizable display options               | ░░░░░░░░░░░░░░░░░░░░ `0%`   |
| **Distribution and Configuration**         |                             |
| Global command-line installation           | ░░░░░░░░░░░░░░░░░░░░ `0%`   |
| Configuration file support                 | ░░░░░░░░░░░░░░░░░░░░ `0%`   |
| Command-line arguments and flags           | ░░░░░░░░░░░░░░░░░░░░ `0%`   |
| Cross-distribution compatibility           | ░░░░░░░░░░░░░░░░░░░░ `0%`   |

> [!NOTE]
> The roadmap is subject to change as the project evolves. Features and topics may be added, modified, or removed at any time.

---

## Author

**Alexandre Vieira**  
GitHub: [@avieira-dev](https://github.com/avieira-dev)

---

## License

Distributed under the `MIT License`. See the [LICENSE](LICENSE) file for details.