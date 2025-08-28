package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FF6B6B")).
		Align(lipgloss.Center).
		MarginBottom(1)

	timerStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#4ECDC4")).
		Align(lipgloss.Center).
		Border(lipgloss.RoundedBorder()).
		Padding(1, 2).
		MarginBottom(1)

	statusStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#95E1D3")).
		Align(lipgloss.Center).
		MarginBottom(1)

	inputStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFE66D")).
		Border(lipgloss.NormalBorder()).
		Padding(0, 1).
		Align(lipgloss.Center)

	progressStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#4ECDC4")).
		Align(lipgloss.Center).
		MarginBottom(1)

	breakProgressStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFE66D")).
		Align(lipgloss.Center).
		MarginBottom(1)

	helpStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#A8E6CF")).
		Align(lipgloss.Center).
		MarginTop(1)

	containerStyle = lipgloss.NewStyle().
		Align(lipgloss.Center).
		PaddingTop(2).
		PaddingBottom(2)
)

type state int

const (
	workInputState state = iota
	breakInputState
	workRunningState
	workPausedState
	breakRunningState
	breakPausedState
	completedState
)

type model struct {
	state        state
	workInput    string
	breakInput   string
	workDuration time.Duration
	breakDuration time.Duration
	remaining    time.Duration
	totalDuration time.Duration
	isBreak      bool
	cycleCount   int
	cursor       int
	useRainbow   bool
}

type tickMsg time.Time

func tick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func renderProgressBar(current, total time.Duration, width int, isBreak bool, useRainbow bool) string {
	if total == 0 {
		return ""
	}
	
	progress := float64(total-current) / float64(total)
	filled := int(progress * float64(width))
	
	var bar strings.Builder
	bar.WriteString("[")
	
	if useRainbow {
		// Rainbow colors for the progress bar
		rainbowColors := []string{
			"#FF0000", // Red
			"#FF7F00", // Orange
			"#FFFF00", // Yellow
			"#00FF00", // Green
			"#0000FF", // Blue
			"#4B0082", // Indigo
			"#9400D3", // Violet
		}
		
		for i := 0; i < width; i++ {
			if i < filled {
				// Calculate which color to use based on position
				colorIndex := int(float64(i) / float64(width) * float64(len(rainbowColors)))
				if colorIndex >= len(rainbowColors) {
					colorIndex = len(rainbowColors) - 1
				}
				
				colorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(rainbowColors[colorIndex]))
				if isBreak {
					// bar.WriteString(colorStyle.Render("●"))
					bar.WriteString(colorStyle.Render("█"))
				} else {
					bar.WriteString(colorStyle.Render("█"))
				}
			} else {
				bar.WriteString("░")
			}
		}
	} else {
		// Normal single-color progress bar
		for i := 0; i < width; i++ {
			if i < filled {
				if isBreak {
					// bar.WriteString("●")
					bar.WriteString("█")
				} else {
					bar.WriteString("█")
				}
			} else {
				bar.WriteString("░")
			}
		}
	}
	
	bar.WriteString("]")
	
	percentage := int(progress * 100)
	result := fmt.Sprintf("%s %d%%", bar.String(), percentage)
	
	if isBreak {
		return breakProgressStyle.Render(result)
	}
	return progressStyle.Render(result)
}
func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch m.state {
		case workInputState:
			switch msg.String() {
			case "ctrl+c", "q":
				return m, tea.Quit
			case "enter":
				if m.workInput == "" {
					return m, nil
				}
				minutes, err := strconv.Atoi(m.workInput)
				if err != nil || minutes <= 0 {
					m.workInput = ""
					return m, nil
				}
				m.workDuration = time.Duration(minutes) * time.Minute
				m.state = breakInputState
				return m, nil
			case "backspace":
				if len(m.workInput) > 0 {
					m.workInput = m.workInput[:len(m.workInput)-1]
				}
			default:
				if len(msg.String()) == 1 && msg.String()[0] >= '0' && msg.String()[0] <= '9' {
					m.workInput += msg.String()
				}
			}
		case breakInputState:
			switch msg.String() {
			case "ctrl+c", "q":
				return m, tea.Quit
			case "enter":
				if m.breakInput == "" {
					return m, nil
				}
				minutes, err := strconv.Atoi(m.breakInput)
				if err != nil || minutes <= 0 {
					m.breakInput = ""
					return m, nil
				}
				m.breakDuration = time.Duration(minutes) * time.Minute
				m.remaining = m.workDuration
				m.totalDuration = m.workDuration
				m.isBreak = false
				m.state = workRunningState
				return m, tick()
			case "backspace":
				if len(m.breakInput) > 0 {
					m.breakInput = m.breakInput[:len(m.breakInput)-1]
				}
			default:
				if len(msg.String()) == 1 && msg.String()[0] >= '0' && msg.String()[0] <= '9' {
					m.breakInput += msg.String()
				}
			}
		case workRunningState, workPausedState, breakRunningState, breakPausedState:
			switch msg.String() {
			case "ctrl+c", "q":
				return m, tea.Quit
			case " ":
				if m.state == workRunningState {
					m.state = workPausedState
					return m, nil
				} else if m.state == workPausedState {
					m.state = workRunningState
					return m, tick()
				} else if m.state == breakRunningState {
					m.state = breakPausedState
					return m, nil
				} else if m.state == breakPausedState {
					m.state = breakRunningState
					return m, tick()
				}
			case "r":
				m.state = workInputState
				m.workInput = ""
				m.breakInput = ""
				m.remaining = 0
				m.cycleCount = 0
				return m, nil
			}
		case completedState:
			switch msg.String() {
			case "ctrl+c", "q":
				return m, tea.Quit
			case "r", "enter":
				m.state = workInputState
				m.workInput = ""
				m.breakInput = ""
				m.remaining = 0
				return m, nil
			}
		}

	case tickMsg:
		if m.state == workRunningState || m.state == breakRunningState {
			m.remaining -= time.Second
			if m.remaining <= 0 {
				if m.state == workRunningState {
					m.remaining = m.breakDuration
					m.totalDuration = m.breakDuration
					m.isBreak = true
					m.state = breakRunningState
					return m, tick()
				} else {
					m.cycleCount++
					m.remaining = m.workDuration
					m.totalDuration = m.workDuration
					m.isBreak = false
					m.state = workRunningState
					return m, tick()
				}
			}
			return m, tick()
		}
	}

	return m, nil
}

func (m model) View() string {
	var content strings.Builder

	title := titleStyle.Render("🍅 Pomodoro Timer")
	content.WriteString(title + "\n\n")

	switch m.state {
	case workInputState:
		content.WriteString(statusStyle.Render("Enter work duration in minutes:"))
		content.WriteString("\n\n")
		
		input := inputStyle.Render(m.workInput + "█")
		content.WriteString(lipgloss.NewStyle().Align(lipgloss.Center).Render(input))
		content.WriteString("\n\n")
		
		help := helpStyle.Render("Press Enter to continue • Ctrl+C or q to quit")
		content.WriteString(help)

	case breakInputState:
		content.WriteString(statusStyle.Render("Enter break duration in minutes:"))
		content.WriteString("\n\n")
		
		input := inputStyle.Render(m.breakInput + "█")
		content.WriteString(lipgloss.NewStyle().Align(lipgloss.Center).Render(input))
		content.WriteString("\n\n")
		
		help := helpStyle.Render("Press Enter to start timer • Ctrl+C or q to quit")
		content.WriteString(help)

	case workRunningState:
		minutes := int(m.remaining.Minutes())
		seconds := int(m.remaining.Seconds()) % 60
		timeStr := fmt.Sprintf("%02d:%02d", minutes, seconds)
		
		timer := timerStyle.Render(timeStr)
		content.WriteString(lipgloss.NewStyle().Align(lipgloss.Center).Render(timer))
		content.WriteString("\n")
		
		progressBar := renderProgressBar(m.remaining, m.totalDuration, 30, false, m.useRainbow)
		content.WriteString(progressBar)
		content.WriteString("\n")
		
		status := statusStyle.Render(fmt.Sprintf("🔥 Working... Stay focused! (Cycle %d)", m.cycleCount+1))
		content.WriteString(status)
		content.WriteString("\n\n")
		
		help := helpStyle.Render("Space to pause • r to restart • Ctrl+C or q to quit")
		content.WriteString(help)

	case workPausedState:
		minutes := int(m.remaining.Minutes())
		seconds := int(m.remaining.Seconds()) % 60
		timeStr := fmt.Sprintf("%02d:%02d", minutes, seconds)
		
		timer := timerStyle.Render(timeStr)
		content.WriteString(lipgloss.NewStyle().Align(lipgloss.Center).Render(timer))
		content.WriteString("\n")
		
		progressBar := renderProgressBar(m.remaining, m.totalDuration, 30, false, m.useRainbow)
		content.WriteString(progressBar)
		content.WriteString("\n")
		
		status := statusStyle.Render(fmt.Sprintf("⏸️  Work Paused (Cycle %d)", m.cycleCount+1))
		content.WriteString(status)
		content.WriteString("\n\n")
		
		help := helpStyle.Render("Space to resume • r to restart • Ctrl+C or q to quit")
		content.WriteString(help)

	case breakRunningState:
		minutes := int(m.remaining.Minutes())
		seconds := int(m.remaining.Seconds()) % 60
		timeStr := fmt.Sprintf("%02d:%02d", minutes, seconds)
		
		timer := timerStyle.Render(timeStr)
		content.WriteString(lipgloss.NewStyle().Align(lipgloss.Center).Render(timer))
		content.WriteString("\n")
		
		progressBar := renderProgressBar(m.remaining, m.totalDuration, 30, true, m.useRainbow)
		content.WriteString(progressBar)
		content.WriteString("\n")
		
		status := statusStyle.Render(fmt.Sprintf("☕ Break time! Relax and recharge (Cycle %d)", m.cycleCount+1))
		content.WriteString(status)
		content.WriteString("\n\n")
		
		help := helpStyle.Render("Space to pause • r to restart • Ctrl+C or q to quit")
		content.WriteString(help)

	case breakPausedState:
		minutes := int(m.remaining.Minutes())
		seconds := int(m.remaining.Seconds()) % 60
		timeStr := fmt.Sprintf("%02d:%02d", minutes, seconds)
		
		timer := timerStyle.Render(timeStr)
		content.WriteString(lipgloss.NewStyle().Align(lipgloss.Center).Render(timer))
		content.WriteString("\n")
		
		progressBar := renderProgressBar(m.remaining, m.totalDuration, 30, true, m.useRainbow)
		content.WriteString(progressBar)
		content.WriteString("\n")
		
		status := statusStyle.Render(fmt.Sprintf("⏸️  Break Paused (Cycle %d)", m.cycleCount+1))
		content.WriteString(status)
		content.WriteString("\n\n")
		
		help := helpStyle.Render("Space to resume • r to restart • Ctrl+C or q to quit")
		content.WriteString(help)

	case completedState:
		timer := timerStyle.Render("00:00")
		content.WriteString(lipgloss.NewStyle().Align(lipgloss.Center).Render(timer))
		content.WriteString("\n")
		
		status := statusStyle.Render("🎉 Pomodoro complete! Great work!")
		content.WriteString(status)
		content.WriteString("\n\n")
		
		help := helpStyle.Render("r or Enter to restart • Ctrl+C or q to quit")
		content.WriteString(help)
	}

	return lipgloss.Place(
		80, 24,
		lipgloss.Center, lipgloss.Center,
		containerStyle.Render(content.String()),
	)
}

func printHelp() {
	help := `🍅 Pomodoro Timer

A simple, interactive pomodoro timer built with Bubble Tea.

USAGE:
    pomodoro-timer [OPTIONS]

OPTIONS:
    --help, -h      Show this help message
    --rainbow, -r   Use rainbow-colored progress bars

CONTROLS:
    • Enter work duration and break duration when prompted
    • Space bar to pause/resume timer
    • 'r' to restart and set new durations
    • 'q' or Ctrl+C to quit

EXAMPLES:
    pomodoro-timer              # Start with normal progress bars
    pomodoro-timer --rainbow    # Start with rainbow progress bars
    pomodoro-timer --help       # Show this help

The Pomodoro Technique:
    1. Work for 25 minutes (or your chosen duration)
    2. Take a 5-minute break
    3. Repeat 3-4 times, then take a longer break

Happy focusing! 🎯`

	fmt.Println(help)
}

func main() {
	var showHelp bool
	var useRainbow bool
	flag.BoolVar(&showHelp, "help", false, "Show help message")
	flag.BoolVar(&showHelp, "h", false, "Show help message")
	flag.BoolVar(&useRainbow, "rainbow", false, "Use rainbow-colored progress bars")
	flag.BoolVar(&useRainbow, "r", false, "Use rainbow-colored progress bars")
	flag.Parse()

	if showHelp {
		printHelp()
		return
	}

	m := model{
		state:      workInputState,
		useRainbow: useRainbow,
	}

	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running program: %v", err)
		os.Exit(1)
	}
}
