# Pomodoro Timer Project

## Build Commands
```bash
go mod tidy          # Download dependencies
go build -o pomodoro-timer  # Build executable
```

## Run Commands
```bash
./pomodoro-timer              # Start with normal progress bars
./pomodoro-timer --rainbow    # Start with rainbow progress bars
./pomodoro-timer --help       # Show help menu
```

## Dependencies
- `github.com/charmbracelet/bubbletea` - TUI framework
- `github.com/charmbracelet/lipgloss` - Styling and layout

## Project Structure
- `main.go` - Main application with bubbletea TUI
- `go.mod` - Go module definition

## Features
- Interactive pomodoro timer with work/break cycles
- Customizable work and break durations
- Progress bars (normal or rainbow colored)
- Pause/resume functionality
- Continuous cycling (doesn't stop after one cycle)
- Cycle counter to track completed pomodoros
- Centered UI layout
- Command-line help system

## Controls
- Enter: Confirm input/restart
- Space: Pause/resume timer
- r: Restart and set new durations
- q/Ctrl+C: Quit application