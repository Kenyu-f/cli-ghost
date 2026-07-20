package main

import (
	"fmt"
	"math"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ============ 感情ステート ============

type emotion int

const (
	EmotionIdle emotion = iota
	EmotionTyping
	EmotionHappy
	EmotionSad
	EmotionSleepy
)

func (e emotion) String() string {
	switch e {
	case EmotionTyping:
		return "Typing"
	case EmotionHappy:
		return "Happy"
	case EmotionSad:
		return "Sad"
	case EmotionSleepy:
		return "Sleepy"
	default:
		return "Idle"
	}
}

// ============ アスキーアート ============

var artNormal = []string{
	"  ▄▄▄▄▄  ",
	" █ ◕ ◕ █ ",
	" █     █ ",
	" █▀▀▀▀▀█ ",
	" ▀ ▀ ▀ ▀ ",
}

var artHappy = []string{
	"  ▄▄▄▄▄  ",
	" █ ^ ^ █ ",
	" █  ‿  █ ",
	" █▀▀▀▀▀█ ",
	" ▀ ▀ ▀ ▀ ",
}

var artSad = []string{
	"  ▄▄▄▄▄  ",
	" █ × × █ ",
	" █  ︵  █ ",
	" █▄▄▄▄▄█ ",
	" ▀ ▀ ▀ ▀ ",
}

var artSleepy = []string{
	"  ▄▄▄▄▄       ",
	" █ - - █   z  ",
	" █     █  Z   ",
	" █▀▀▀▀▀█   z  ",
	" ▀ ▀ ▀ ▀      ",
}

// ============ Model ============

type frameMsg time.Time

type model struct {
	width, height int
	frame         int
	startTime     time.Time
	lastInput     time.Time
	keyTimes      []time.Time

	emotion       emotion
	reacting      bool
	reactionUntil time.Time
}

func initialModel() model {
	now := time.Now()
	return model{
		startTime: now,
		lastInput: now,
		emotion:   EmotionIdle,
	}
}

func (m model) Init() tea.Cmd {
	return tickCmd(90 * time.Millisecond)
}

func tickCmd(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(t time.Time) tea.Msg {
		return frameMsg(t)
	})
}

// ============ タイピング速度の算出 ============

// 直近3秒間のキー入力頻度から 0.0〜1.0 のレベルを算出
func (m model) speedLevel() float64 {
	now := time.Now()
	window := 3 * time.Second
	count := 0
	for _, kt := range m.keyTimes {
		if now.Sub(kt) <= window {
			count++
		}
	}
	rate := float64(count) / window.Seconds() // keys/sec
	level := rate / 8.0                       // 8 keys/sec で最大値とみなす
	if level > 1 {
		level = 1
	}
	return level
}

func (m model) nextInterval() time.Duration {
	if m.emotion == EmotionSleepy && !m.reacting {
		return 220 * time.Millisecond
	}
	level := m.speedLevel()
	minI := 16 * time.Millisecond
	maxI := 90 * time.Millisecond
	d := maxI - time.Duration(level*float64(maxI-minI))
	return d
}

// ============ Update ============

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "s": // 成功リアクション（本来は exit code 0 のフックに相当）
			now := time.Now()
			m.reacting = true
			m.emotion = EmotionHappy
			m.reactionUntil = now.Add(1200 * time.Millisecond)
			m.lastInput = now
			return m, nil

		case "f": // 失敗リアクション（本来は exit code >0 のフックに相当）
			now := time.Now()
			m.reacting = true
			m.emotion = EmotionSad
			m.reactionUntil = now.Add(1500 * time.Millisecond)
			m.lastInput = now
			return m, nil

		default: // 通常のタイピングとしてカウント
			now := time.Now()
			m.lastInput = now
			m.keyTimes = append(m.keyTimes, now)
			cutoff := now.Add(-5 * time.Second)
			filtered := m.keyTimes[:0]
			for _, kt := range m.keyTimes {
				if kt.After(cutoff) {
					filtered = append(filtered, kt)
				}
			}
			m.keyTimes = filtered
			if !m.reacting {
				m.emotion = EmotionTyping
			}
			return m, nil
		}

	case frameMsg:
		m.frame++
		now := time.Now()

		if m.reacting && now.After(m.reactionUntil) {
			m.reacting = false
		}

		if !m.reacting {
			idleFor := now.Sub(m.lastInput)
			switch {
			case idleFor > 3*time.Second:
				m.emotion = EmotionSleepy
			case m.speedLevel() > 0.05:
				m.emotion = EmotionTyping
			default:
				m.emotion = EmotionIdle
			}
		}

		return m, tickCmd(m.nextInterval())
	}

	return m, nil
}

// ============ View ============

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func (m model) currentArt() []string {
	switch m.emotion {
	case EmotionHappy:
		return artHappy
	case EmotionSad:
		return artSad
	case EmotionSleepy:
		return artSleepy
	default:
		return artNormal
	}
}

func (m model) style() lipgloss.Style {
	switch m.emotion {
	case EmotionHappy:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Bold(true)
	case EmotionSad:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	case EmotionSleepy:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("111"))
	default:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("255"))
	}
}

func (m model) View() string {
	if m.width == 0 || m.height == 0 {
		return "起動中..."
	}

	t := time.Since(m.startTime).Seconds()
	speed := m.speedLevel()

	amplitude := 1.5 + 4.0*speed
	freq := 0.6 + 1.4*speed
	if m.emotion == EmotionSleepy {
		amplitude = 0.6
		freq = 0.25
	}

	yOff := amplitude * math.Sin(2*math.Pi*freq*t)
	xOff := 1.2 * math.Cos(2*math.Pi*(freq*0.5)*t+0.5)

	// exit code リアクションの上乗せ演出
	if m.reacting {
		switch m.emotion {
		case EmotionHappy:
			yOff -= math.Abs(math.Sin(t*10)) * 5 // ぴょんぴょん跳ねる
		case EmotionSad:
			xOff += math.Sin(t*40) * 2.5 // ビクッと震える
			yOff += 2                    // 少し沈んで「いじける」
		}
	}

	art := m.currentArt()
	artH := len(art)
	artW := 0
	for _, l := range art {
		if w := utf8.RuneCountInString(l); w > artW {
			artW = w
		}
	}

	statusHeight := 1
	baseTop := (m.height - artH - statusHeight - 1) / 2
	baseLeft := (m.width - artW) / 2
	if baseTop < 0 {
		baseTop = 0
	}
	if baseLeft < 0 {
		baseLeft = 0
	}

	top := clamp(baseTop+int(math.Round(yOff)), 0, maxInt(m.height-artH-statusHeight-1, 0))
	left := clamp(baseLeft+int(math.Round(xOff)), 0, maxInt(m.width-artW, 0))

	var b strings.Builder
	b.WriteString(strings.Repeat("\n", top))

	st := m.style()
	for _, line := range art {
		b.WriteString(strings.Repeat(" ", left))
		b.WriteString(st.Render(line))
		b.WriteString("\n")
	}

	remaining := m.height - top - artH - statusHeight
	if remaining > 0 {
		b.WriteString(strings.Repeat("\n", remaining-1))
	}

	wpm := speed * 8 * 60 / 5
	status := fmt.Sprintf(
		" [%s] speed=%.0f%% wpm≈%.0f  (キーで入力速度UP / s:成功 f:失敗 q:終了)",
		m.emotion, speed*100, wpm,
	)
	b.WriteString(lipgloss.NewStyle().Faint(true).Render(status))

	return b.String()
}

// ============ main ============

func main() {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Println("Error running cli-ghost:", err)
		os.Exit(1)
	}
}
