package main

import (
	_ "embed"
	"fmt"
	"math"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

//go:embed ghost.txt
var ghostArtRaw string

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

var (
	colorNormal = lipgloss.Color("255")
	colorHappy  = lipgloss.Color("212")
	colorSad    = lipgloss.Color("240")
	colorSleepy = lipgloss.Color("111")
)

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

// ============ ghost.txt のパース ============

var (
	ghostLines []string // 右側を最大幅までスペースでパディング済み
	ghostW     int
	ghostH     int
)

func init() {
	raw := strings.ReplaceAll(ghostArtRaw, "\t", "    ")
	rows := strings.Split(raw, "\n")

	// 末尾の空行を除去しつつ、右トリムのみ行う（左側の余白は形状情報なので残す）
	trimmed := make([]string, 0, len(rows))
	for _, r := range rows {
		trimmed = append(trimmed, strings.TrimRight(r, " \r"))
	}
	for len(trimmed) > 0 && trimmed[len(trimmed)-1] == "" {
		trimmed = trimmed[:len(trimmed)-1]
	}

	maxW := 0
	for _, r := range trimmed {
		if w := len([]rune(r)); w > maxW {
			maxW = w
		}
	}
	ghostLines = make([]string, len(trimmed))
	for i, r := range trimmed {
		rr := []rune(r)
		if len(rr) < maxW {
			rr = append(rr, []rune(strings.Repeat(" ", maxW-len(rr)))...)
		}
		ghostLines[i] = string(rr)
	}
	ghostW = maxW
	ghostH = len(ghostLines)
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
	return tickCmd(40 * time.Millisecond)
}

func tickCmd(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(t time.Time) tea.Msg {
		return frameMsg(t)
	})
}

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
		return 110 * time.Millisecond
	}
	level := m.speedLevel()
	minI := 20 * time.Millisecond
	maxI := 55 * time.Millisecond
	return maxI - time.Duration(level*float64(maxI-minI))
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
			m.reactionUntil = now.Add(1300 * time.Millisecond)
			m.lastInput = now
			return m, nil
		case "f": // 失敗リアクション（本来は exit code >0 のフック）
			now := time.Now()
			m.reacting = true
			m.emotion = EmotionSad
			m.reactionUntil = now.Add(1600 * time.Millisecond)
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

// ============ ゼリー(波打ち)ディストーション ============

type jellyParams struct {
	amp      float64 // 横シフトの最大量（文字数）
	rowFreq  float64 // 行方向の位相のずらし具合（波の細かさ）
	timeFreq float64 // 時間に対する流れる速さ
}

func jellyFor(e emotion, speed float64, reacting bool) jellyParams {
	switch e {
	case EmotionHappy:
		return jellyParams{amp: 1.6, rowFreq: 0.45, timeFreq: 5.0}
	case EmotionSad:
		if reacting {
			return jellyParams{amp: 1.0, rowFreq: 0.9, timeFreq: 9.0} // 小刻みに震える
		}
		return jellyParams{amp: 0.4, rowFreq: 0.3, timeFreq: 0.8}
	case EmotionSleepy:
		return jellyParams{amp: 0.25, rowFreq: 0.2, timeFreq: 0.3}
	case EmotionTyping:
		return jellyParams{amp: 0.8 + 1.0*speed, rowFreq: 0.4, timeFreq: 1.5 + 4.0*speed}
	default:
		return jellyParams{amp: 0.7, rowFreq: 0.35, timeFreq: 1.2}
	}
}

const maxJellyAmp = 3 // キャンバスの左右に確保する余白（最大シフト量以上にする）

// renderGhostFrame は、行ごとに時間差サイン波で横シフトさせた1フレーム分の行を返す
func renderGhostFrame(m model, t, speed float64) []string {
	j := jellyFor(m.emotion, speed, m.reacting)
	canvasW := ghostW + maxJellyAmp*2

	out := make([]string, ghostH)
	for row := 0; row < ghostH; row++ {
		shiftF := j.amp * math.Sin(float64(row)*j.rowFreq+t*j.timeFreq)
		shift := int(math.Round(shiftF))
		if shift > maxJellyAmp {
			shift = maxJellyAmp
		}
		if shift < -maxJellyAmp {
			shift = -maxJellyAmp
		}

		canvas := []rune(strings.Repeat(" ", canvasW))
		start := maxJellyAmp + shift
		src := []rune(ghostLines[row])
		for i, ch := range src {
			pos := start + i
			if pos >= 0 && pos < canvasW {
				canvas[pos] = ch
			}
		}
		out[row] = string(canvas)
	}
	return out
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

func overlayFor(e emotion, reacting bool) string {
	if reacting {
		switch e {
		case EmotionHappy:
			return "  ✦ わーい！ ✦"
		case EmotionSad:
			return "  ...しょんぼり"
		}
	}
	if e == EmotionSleepy {
		return "  z Z z..."
	}
	return ""
}

func (m model) View() string {
	if m.width == 0 || m.height == 0 {
		return "起動中..."
	}
	if ghostH == 0 {
		return "ghost.txt を読み込めませんでした（main.go と同じディレクトリに配置してください）"
	}

	t := time.Since(m.startTime).Seconds()
	speed := m.speedLevel()

	// 全体の浮遊（従来通りのサイン波による上下左右移動）
	amplitude := 0.8 + 2.2*speed
	freq := 0.4 + 1.0*speed
	if m.emotion == EmotionSleepy {
		amplitude, freq = 0.35, 0.18
	}
	yOff := amplitude * math.Sin(2*math.Pi*freq*t)
	xOff := 0.6 * math.Cos(2*math.Pi*(freq*0.5)*t+0.5)

	if m.reacting {
		switch m.emotion {
		case EmotionHappy:
			yOff -= math.Abs(math.Sin(t*10)) * 3.5 // ぴょんぴょん跳ねる
		case EmotionSad:
			xOff += math.Sin(t*45) * 1.5 // ビクッと震える
			yOff += 1.2                  // 少し沈んでいじける
		}
	}

	lines := renderGhostFrame(m, t, speed)
	artH := len(lines)
	artW := ghostW + maxJellyAmp*2

	statusHeight := 1
	baseTop := (m.height - artH - statusHeight - 1) / 2
	baseLeft := (m.width - artW) / 2
	baseTop = maxInt(baseTop, 0)
	baseLeft = maxInt(baseLeft, 0)

	top := clamp(baseTop+int(math.Round(yOff)), 0, maxInt(m.height-artH-statusHeight-1, 0))
	left := clamp(baseLeft+int(math.Round(xOff)), 0, maxInt(m.width-artW, 0))

	style := lipgloss.NewStyle().Foreground(bodyColor(m.emotion))
	if m.reacting && m.emotion == EmotionHappy {
		style = style.Bold(true)
	}

	var b strings.Builder
	b.WriteString(strings.Repeat("\n", top))
	for i, line := range lines {
		b.WriteString(strings.Repeat(" ", left))
		b.WriteString(style.Render(line))
		if i == 2 { // 頭のあたりに演出テキストを添える
			overlay := overlayFor(m.emotion, m.reacting)
			if overlay != "" {
				b.WriteString(lipgloss.NewStyle().Faint(true).Render(overlay))
			}
		}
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
