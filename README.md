# Histree

A command-line tool for managing directory history with interactive time-based navigation.

## Commands

- `histree list` - List available time points with interactive TUI
- `histree goto [id/date]` - Restore directory to a time point in sandbox
- `histree diff [id/date]` - Diff current directory against a time point

## Usage

```bash
# List all time points
histree list

# Go to a specific time point (interactive if no ID provided)
histree goto abc123
histree goto 2024-01-15

# Diff against a time point (interactive if no ID provided)
histree diff abc123
histree diff 2024-01-15
```

## Features

- Interactive TUI for time point selection
- Sandbox restoration for safe time travel
- Diff functionality to see changes
- Date and ID-based time point identification
