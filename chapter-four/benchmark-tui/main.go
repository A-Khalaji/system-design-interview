
package main

import (
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	targetURL = "http://localhost:8083/health"

	// Traefik rate limiter configuration
	limitAverage = 5
	limitPeriod  = "1s"
	limitBurst   = 500

	// Benchmark defaults
	defaultRequests    = 1000
	defaultConcurrency = 2

	minRequests = 100
	maxRequests = 10000
	requestStep = 100

	minConcurrency = 1
	maxConcurrency = 10
)

var (
	titleStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("205"))

	sectionStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("63"))

	boxStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("63")).
		Padding(1, 3).
		Width(65)

	greenStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("42"))

	redStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("196"))

	yellowStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("214"))

	mutedStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("241"))
)

type benchmarkResult struct {
	Accepted       int
	RateLimited    int
	OtherErrors    int
	AcceptanceRate float64
	RejectionRate  float64
	RequestsPerSec float64

	Average  string
	P50      string
	P95      string
	P99      string
	Duration string
}

type model struct {
	requests    int
	concurrency int
	focus       int

	running bool
	result  *benchmarkResult
	err     string
}

type benchmarkFinishedMsg struct {
	result benchmarkResult
	err    error
}

func initialModel() model {
	return model{
		requests:    defaultRequests,
		concurrency: defaultConcurrency,
		focus:       0,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.running {
			if msg.String() == "ctrl+c" {
				return m, tea.Quit
			}
			return m, nil
		}

		switch msg.String() {
		case "ctrl+c", "q", "esc":
			return m, tea.Quit

		case "tab":
			m.focus = (m.focus + 1) % 2

		case "shift+tab":
			m.focus = (m.focus - 1 + 2) % 2

		case "left", "-":
			m.changeValue(-1)

		case "right", "+":
			m.changeValue(1)

		case "enter":
			m.running = true
			m.result = nil
			m.err = ""

			return m, runBenchmark(m.requests, m.concurrency)

		case "r":
			m.requests = defaultRequests
			m.concurrency = defaultConcurrency
			m.focus = 0
			m.result = nil
			m.err = ""
		}

	case benchmarkFinishedMsg:
		m.running = false

		if msg.err != nil {
			m.err = msg.err.Error()
		} else {
			m.result = &msg.result
		}
	}

	return m, nil
}

func (m *model) changeValue(direction int) {
	if m.focus == 0 {
		m.requests += direction * requestStep

		if m.requests < minRequests {
			m.requests = minRequests
		}

		if m.requests > maxRequests {
			m.requests = maxRequests
		}

		return
	}

	m.concurrency += direction

	if m.concurrency < minConcurrency {
		m.concurrency = minConcurrency
	}

	if m.concurrency > maxConcurrency {
		m.concurrency = maxConcurrency
	}
}

func (m model) View() string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("SYSTEM DESIGN / RATE LIMITER BENCHMARK"))
	b.WriteString("\n")
	b.WriteString(mutedStyle.Render("Traefik Token Bucket | hey"))
	b.WriteString("\n\n")

	// Traefik configuration
	b.WriteString(sectionStyle.Render("TRAEFIK RATE LIMIT CONFIGURATION"))
	b.WriteString("\n")

	limitSettings := fmt.Sprintf(
		"Average:       %d requests\n"+
			"Period:        %s\n"+
			"Burst:         %d requests\n\n"+
			"Initial capacity: Up to %d requests\n"+
			"Refill rate:      %d tokens per second",
		limitAverage,
		limitPeriod,
		limitBurst,
		limitBurst,
		limitAverage,
	)

	b.WriteString(boxStyle.Render(limitSettings))
	b.WriteString("\n\n")

	// Benchmark settings
	b.WriteString(sectionStyle.Render("BENCHMARK SETTINGS"))
	b.WriteString("\n")
	
	requestLabel := "> Requests:     "
	
	settings := fmt.Sprintf(
    "%s%d",
    requestLabel,
    m.requests,
	)
	
	b.WriteString(boxStyle.Render(settings))
	b.WriteString("\n\n")

	// Benchmark status
	if m.running {
		b.WriteString(yellowStyle.Render("Benchmark running..."))
		b.WriteString("\n")
		b.WriteString(mutedStyle.Render("Waiting for hey to finish."))
		b.WriteString("\n")
	} else {
		b.WriteString(greenStyle.Render("Ready to benchmark"))
		b.WriteString("\n")
		b.WriteString("Press ENTER to start.\n")
	}

	// Errors
	if m.err != "" {
		b.WriteString("\n")
		b.WriteString(redStyle.Render("Error:"))
		b.WriteString("\n")
		b.WriteString(m.err)
		b.WriteString("\n")
	}

	// Results
	if m.result != nil {
		r := m.result

		b.WriteString("\n")
		b.WriteString(sectionStyle.Render("BENCHMARK RESULTS"))
		b.WriteString("\n")

		results := fmt.Sprintf(
			"Requests:             %d\n"+
				"%s\n"+
				"%s\n"+
				"%s\n\n"+
				"Acceptance rate:      %.2f%%\n"+
				"Rejection rate:       %.2f%%\n\n"+
				"Total requests/sec:   %.2f\n\n"+
				"Average latency:      %s\n"+
				"P50 latency:          %s\n"+
				"P95 latency:          %s\n"+
				"P99 latency:          %s\n"+
				"Duration:             %s",
			m.requests,
			greenStyle.Render(fmt.Sprintf("Accepted (2xx):       %d", r.Accepted)),
			redStyle.Render(fmt.Sprintf("Rate limited (429):   %d", r.RateLimited)),
			yellowStyle.Render(fmt.Sprintf("Other errors:         %d", r.OtherErrors)),
			r.AcceptanceRate,
			r.RejectionRate,
			r.RequestsPerSec,
			r.Average,
			r.P50,
			r.P95,
			r.P99,
			r.Duration,
		)

		b.WriteString(boxStyle.Render(results))
		b.WriteString("\n")
	}

	// Keyboard controls
	b.WriteString("\n")
	b.WriteString(mutedStyle.Render(
		"TAB: Select | LEFT/RIGHT: Change | ENTER: Run | R: Reset | Q: Quit",
	))

	return b.String()
}

func runBenchmark(requests, concurrency int) tea.Cmd {
	return func() tea.Msg {
		result, err := executeBenchmark(requests, concurrency)

		return benchmarkFinishedMsg{
			result: result,
			err:    err,
		}
	}
}

func executeBenchmark(requests, concurrency int) (benchmarkResult, error) {
	var result benchmarkResult

	if _, err := exec.LookPath("hey"); err != nil {
		return result, fmt.Errorf("'hey' is not installed or not in PATH")
	}

	cmd := exec.Command(
		"hey",
		"-n", strconv.Itoa(requests),
		"-c", strconv.Itoa(concurrency),
		targetURL,
	)

	output, err := cmd.CombinedOutput()

	if err != nil {
		return result, fmt.Errorf(
			"hey failed: %v\n%s",
			err,
			string(output),
		)
	}

	result = parseOutput(string(output), requests)

	total := result.Accepted + result.RateLimited + result.OtherErrors

	if total != requests {
		return result, fmt.Errorf(
			"could not correctly parse response counts: expected %d, got %d\n%s",
			requests,
			total,
			string(output),
		)
	}

	result.AcceptanceRate = float64(result.Accepted) / float64(requests) * 100
	result.RejectionRate = float64(result.RateLimited) / float64(requests) * 100

	return result, nil
}

func parseOutput(output string, requests int) benchmarkResult {
	var result benchmarkResult

	statusRegex := regexp.MustCompile(
		`(?m)^\s*\[(\d{3})\]\s+(\d+)\s+responses?`,
	)

	statusMatches := statusRegex.FindAllStringSubmatch(output, -1)

	totalResponses := 0

	for _, match := range statusMatches {
		status, _ := strconv.Atoi(match[1])
		count, _ := strconv.Atoi(match[2])

		totalResponses += count

		switch {
		case status >= 200 && status < 300:
			result.Accepted += count

		case status == 429:
			result.RateLimited += count

		default:
			result.OtherErrors += count
		}
	}

	// Requests without an HTTP response are errors.
	if totalResponses < requests {
		result.OtherErrors += requests - totalResponses
	}

	result.RequestsPerSec = parseMetric(
		output,
		`Requests/sec:\s+([0-9.]+)`,
	)

	result.Average = parseLatency(
		output,
		`Average:\s+([0-9.]+\s+secs?)`,
	)

	result.P50 = parseLatency(
		output,
		`50%\s+in\s+([0-9.]+\s+secs?)`,
	)

	result.P95 = parseLatency(
		output,
		`95%\s+in\s+([0-9.]+\s+secs?)`,
	)

	result.P99 = parseLatency(
		output,
		`99%\s+in\s+([0-9.]+\s+secs?)`,
	)

	result.Duration = parseLatency(
		output,
		`Total:\s+([0-9.]+\s+secs?)`,
	)

	return result
}

func parseMetric(output, pattern string) float64 {
	re := regexp.MustCompile(pattern)
	match := re.FindStringSubmatch(output)

	if len(match) < 2 {
		return 0
	}

	value, _ := strconv.ParseFloat(match[1], 64)

	return value
}

func parseLatency(output, pattern string) string {
	re := regexp.MustCompile(pattern)
	match := re.FindStringSubmatch(output)

	if len(match) < 2 {
		return "N/A"
	}

	return match[1]
}

func main() {
	p := tea.NewProgram(
		initialModel(),
		tea.WithAltScreen(),
	)

	if _, err := p.Run(); err != nil {
		fmt.Println("Error:", err)
	}
}
