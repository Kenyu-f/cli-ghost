package main

import (
	"fmt"
	"math"
	"os"
	"strings"
	"time"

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

// ============ 幽霊の形状定義 ============

const ghostWidth = 13

// 頭部〜胴体は固定シルエット（丸みのある形）
var bodyLines = []string{
	"   ▄▄▄▄▄▄▄   ",
	" ▄▄▄▄▄▄▄▄▄▄▄ ",
	"█████████████",
	"EYES",
	"█████████████",
	"█████████████",
}

var (
	colorNormal  = lipgloss.Color("255")
	colorHappy   = lipgloss.Color("212")
	colorSad     = lipgloss.Color("240")
	colorSleepy  = lipgloss.Color("111")
	colorEye     = lipgloss.Color("235")
	colorEyeSad  = lipgloss.Color("238")
	colorEyeGlad = lipgloss.Color("57")
)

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
	return tickCmd(60 * time.Millisecond)
}

func tickCmd(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(t time.Time) tea.Msg {
		return frameMsg(t)
	})
}

// ============ タイピング速度の算出 ============

func (m model) speedLevel() float64 {
	now := time.Now()
	window := 3 * time.Second
	count := 0
	for _, kt := range m.keyTimes {
		if now.Sub(kt) <= window {
			count++
		}
	}
	rate := float64(count) / window.Seconds()
	level := rate / 8.0
	if level > 1 {
		level = 1
	}
	return level
}

func (m model) nextInterval() time.Duration {
	if m.emotion == EmotionSleepy && !m.reacting {
		return 140 * time.Millisecond
	}
	level := m.speedLevel()
	minI := 16 * time.Millisecond // ≈60fps
	maxI := 60 * time.Millisecond // ≈16fps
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

		case "s": // 成功リアクション（本来は exit code 0 のフック）
			now := time.Now()
			m.reacting = true
			m.emotion = EmotionHappy
			m.reactionUntil = now.Add(1200 * time.Millisecond)
			m.lastInput = now
			return m, nil

		case "f": // 失敗リアクション（本来は exit code >0 のフック）
			now := time.Now()
			m.reacting = true
			m.emotion = EmotionSad
			m.reactionUntil = now.Add(1500 * time.Millisecond)
			m.lastInput = now
			return m, nil

		default:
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

// ============ 幽霊の裾（スカート）を連続関数で生成 ============
// 固定パターンを切り替えるのではなく、列ごとの位相を時間で連続的にずらすことで
// 「波が横に流れていく」ような、なめらかな揺らぎを実現する。
func skirtLine(width int, t, freq, amp float64) string {
	var sb strings.Builder
	for x := 0; x < width; x++ {
		phase := float64(x)*0.85 - t*freq*2*math.Pi
		v := math.Sin(phase) * amp
		switch {
		case v > 0.45:
			sb.WriteRune('█')
		case v > -0.15:
			sb.WriteRune('▄')
		default:
			sb.WriteRune(' ')
		}
	}
	return sb.String()
}

func eyesRow(e emotion) string {
	var lc, rc string
	var col lipgloss.Color
	switch e {
	case EmotionHappy:
		lc, rc, col = "^", "^", colorEyeGlad
	case EmotionSad:
		lc, rc, col = "×", "×", colorEyeSad
	case EmotionSleepy:
		lc, rc, col = "-", "-", colorEye
	default:
		lc, rc, col = "●", "●", colorEye
	}
	eyeStyle := lipgloss.NewStyle().Foreground(col).Bold(true)
	left := "██  "
	mid := "   "
	right := "  ██"
	return left + eyeStyle.Render(lc) + mid + eyeStyle.Render(rc) + right
}

func bodyColor(e emotion) lipgloss.Color {
	switch e {
	case EmotionHappy:
		return colorHappy
	case EmotionSad:
		return colorSad
	case EmotionSleepy:
		return colorSleepy
	default:
		return colorNormal
	}
}

// renderGhost は現在の感情・時間を元に、色付き済みの行スライスを返す
func renderGhost(m model, t, speed float64) []string {
	col := bodyColor(m.emotion)
	style := lipgloss.NewStyle().Foreground(col)

	lines := make([]string, 0, len(bodyLines)+1)
	for _, l := range bodyLines {
		if l == "EYES" {
			lines = append(lines, eyesRow(m.emotion))
			continue
		}
		lines = append(lines, style.Render(l))
	}

	// 裾のアニメーションパラメータ（感情ごとに変化させる）
	freq := 0.5 + 1.5*speed
	amp := 0.6 + 0.5*speed

	switch m.emotion {
	case EmotionSleepy:
		freq, amp = 0.15, 0.3
	case EmotionHappy:
		freq, amp = freq*1.8, 1.0
	case EmotionSad:
		freq, amp = 0.3, 0.35
	}

	if m.reacting && m.emotion == EmotionSad {
		freq = 2.5 // ビクビク震える
		amp = 0.5
	}

	skirt := skirtLine(ghostWidth, t, freq, amp)
	lines = append(lines, style.Render(skirt))

	return lines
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

func (m model) View() string {
	if m.width == 0 || m.height == 0 {
		return "起動中..."
	}

	t := time.Since(m.startTime).Seconds()
	speed := m.speedLevel()

	amplitude := 1.2 + 3.5*speed
	freq := 0.5 + 1.2*speed
	if m.emotion == EmotionSleepy {
		amplitude = 0.5
		freq = 0.2
	}

	yOff := amplitude * math.Sin(2*math.Pi*freq*t)
	xOff := 1.0 * math.Cos(2*math.Pi*(freq*0.5)*t+0.5)

	if m.reacting {
		switch m.emotion {
		case EmotionHappy:
			yOff -= math.Abs(math.Sin(t*10)) * 5
		case EmotionSad:
			xOff += math.Sin(t*40) * 2.2
			yOff += 2
		}
	}

	lines := renderGhost(m, t, speed)
	artH := len(lines)
	artW := ghostWidth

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

	for _, line := range lines {
		b.WriteString(strings.Repeat(" ", left))
		b.WriteString(line)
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
