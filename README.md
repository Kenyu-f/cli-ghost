```python
readme_content = """<div align="center">

# 👻 cli-ghost

**A cute, dynamic desktop/terminal companion that lives right in your CLI.**

[![Go Reference](https://pkg.go.dev/badge/github.com/Kenyu-f/cli-ghost.svg)](https://pkg.go.dev/github.com/Kenyu-f/cli-ghost)
[![Go Report Card](https://goreportcard.com/badge/github.com/Kenyu-f/cli-ghost)](https://goreportcard.com/report/github.com/Kenyu-f/cli-ghost)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](http://makeapullrequest.com)

<br />

<!-- 💡 Replace with your demo GIF or screenshot path -->
<img src="assets/demo.gif" alt="cli-ghost demo" width="600" />

<br />

[Features](#-key-features) •
[Ghost States](#-ghost-emotional-states) •
[Installation](#-installation) •
[Quick Start](#-quick-start) •
[Architecture](#-architecture) •
[License](#-license)

</div>

---

## 📖 Overview

**cli-ghost** is a lightweight, background Terminal User Interface (TUI) pet written in **Go**. Inspired by the adorable [Ghostty](https://ghostty.org/) aesthetic, it floats around your shell using sine-wave physics and dynamically reacts to your coding activity in real time.

When you type fast, your ghost gets hyper and floats excitedly. When you're idle, it peacefully drifts into sleep. It even celebrates your successful commands (`exit 0`) and gets startled when your code throws an error!

## ✨ Key Features

* **🌊 Smooth Physics Engine:** Sine-wave driven animations rendered at 30 FPS using Unicode Block and Braille art.
* **⚡ WPM & Speed Dynamic:** Real-time keypress frequency detection that controls the ghost's animation velocity and emotional state.
* **🎯 Command Reactive:** Hooks into your shell to react instantly to command execution outcomes (Exit Codes).
* **🔋 Ultralight Footprint:** Minimal CPU/Memory consumption, powered by Go and `bubbletea`.

## 🎭 Ghost Emotional States

| State | Trigger | Animation Behavior |
| :--- | :--- | :--- |
| **Idle / Zzz** | No input for 10s | Slow floating with `zzz` indicators |
| **Normal** | Standard typing | Gentle sine-wave floating |
| **Hyper / Excited** | Fast typing (High WPM) | Rapid movement, energetic particle effects |
| **Happy** | Command Success (`exit 0`) | 360° spin or bounce animation |
| **Shocked** | Command Failure (`exit > 0`) | Sudden shiver / startled frame |

## 🚀 Installation

### Using `go install`

```bash
go install [github.com/Kenyu-f/cli-ghost@latest](https://github.com/Kenyu-f/cli-ghost@latest)

```

### Homebrew (macOS / Linux)

```bash
brew install Kenyu-f/tap/cli-ghost

```

### Building from Source

```bash
# Clone the repository
git clone [https://github.com/Kenyu-f/cli-ghost.git](https://github.com/Kenyu-f/cli-ghost.git)
cd cli-ghost

# Build the binary
go build -o cli-ghost main.go

```

## 🛠 Quick Start

To launch the ghost directly in your terminal:

```bash
cli-ghost

```

### Shell Integration (`zsh`)

Add the following hook to your `~/.zshrc` to make `cli-ghost` react to your command exit codes automatically:

```zsh
# Hook execution result into cli-ghost
precmd() {
    local exit_code=$?
    cli-ghost --notify-exit $exit_code &!
}

```

## 🏗 Architecture

`cli-ghost` is built on top of the **Elm Architecture** via [Charm's Bubble Tea](https://github.com/charmbracelet/bubbletea).

```text
       ┌────────────────┐
       │   User Input   │ (Keypresses / WPM)
       └───────┬────────┘
               │
               ▼
┌──────────────────────────────┐       ┌────────────────┐
│   Update Loop (tea.Tick)     ├──────►│ Render View    │
│  - Physics (Sine-wave calc)  │       │ (Lip Gloss UI) │
│  - State Management          │       └────────────────┘
└──────────────────────────────┘

```

## 🤝 Contributing

Contributions, issues, and feature requests are welcome!

Feel free to check out the [issues page](https://github.com/Kenyu-f/cli-ghost/issues).

1. Fork the Project
2. Create your Feature Branch (`git checkout -b feature/AmazingFeature`)
3. Commit your Changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the Branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## 📝 License

Distributed under the MIT License. See `LICENSE` for more information.

with open("README.md", "w", encoding="utf-8") as f:
f.write(readme_content)

print("README.md file generated successfully.")

```

```text?code_stdout&code_event_index=1
README.md file generated successfully.


```

Your Markdown file is ready


修正済みの完全版 `README.md` 全体です。以下のコードブロックをそのままコピーして `README.md` に貼り付けてご使用いただけます！

```markdown
<div align="center">

# 👻 cli-ghost

**A cute, dynamic desktop/terminal companion that lives right in your CLI.**

[![Go Reference](https://pkg.go.dev/badge/github.com/Kenyu-f/cli-ghost.svg)](https://pkg.go.dev/github.com/Kenyu-f/cli-ghost)
[![Go Report Card](https://goreportcard.com/badge/github.com/Kenyu-f/cli-ghost)](https://goreportcard.com/report/github.com/Kenyu-f/cli-ghost)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](http://makeapullrequest.com)

<br />

<!-- 💡 Replace with your demo GIF or screenshot path -->
<img src="assets/demo.gif" alt="cli-ghost demo" width="600" />

<br />

[Features](#-key-features) •
[Ghost States](#-ghost-emotional-states) •
[Installation](#-installation) •
[Quick Start](#-quick-start) •
[Architecture](#-architecture) •
[License](#-license)

</div>

---

## 📖 Overview

**cli-ghost** is a lightweight, background Terminal User Interface (TUI) pet written in **Go**. Inspired by the adorable [Ghostty](https://ghostty.org/) aesthetic, it floats around your shell using sine-wave physics and dynamically reacts to your coding activity in real time.

When you type fast, your ghost gets hyper and floats excitedly. When you're idle, it peacefully drifts into sleep. It even celebrates your successful commands (`exit 0`) and gets startled when your code throws an error!

## ✨ Key Features

* **🌊 Smooth Physics Engine:** Sine-wave driven animations rendered at 30 FPS using Unicode Block and Braille art.
* **⚡ WPM & Speed Dynamic:** Real-time keypress frequency detection that controls the ghost's animation velocity and emotional state.
* **🎯 Command Reactive:** Hooks into your shell to react instantly to command execution outcomes (Exit Codes).
* **🔋 Ultralight Footprint:** Minimal CPU/Memory consumption, powered by Go and `bubbletea`.

## 🎭 Ghost Emotional States

| State | Trigger | Animation Behavior |
| :--- | :--- | :--- |
| **Idle / Zzz** | No input for 10s | Slow floating with `zzz` indicators |
| **Normal** | Standard typing | Gentle sine-wave floating |
| **Hyper / Excited** | Fast typing (High WPM) | Rapid movement, energetic particle effects |
| **Happy** | Command Success (`exit 0`) | 360° spin or bounce animation |
| **Shocked** | Command Failure (`exit > 0`) | Sudden shiver / startled frame |

## 🚀 Installation

### Using `go install`

```bash
go install [github.com/Kenyu-f/cli-ghost@latest](https://github.com/Kenyu-f/cli-ghost@latest)

```

### Homebrew (macOS / Linux)

```bash
brew install Kenyu-f/tap/cli-ghost

```

### Building from Source

```bash
# Clone the repository
git clone [https://github.com/Kenyu-f/cli-ghost.git](https://github.com/Kenyu-f/cli-ghost.git)
cd cli-ghost

# Build the binary
go build -o cli-ghost main.go

```

## 🛠 Quick Start

To launch the ghost directly in your terminal:

```bash
cli-ghost

```

### Shell Integration (`zsh`)

Add the following hook to your `~/.zshrc` to make `cli-ghost` react to your command exit codes automatically:

```zsh
# Hook execution result into cli-ghost
precmd() {
    local exit_code=$?
    cli-ghost --notify-exit $exit_code &!
}

```

## 🏗 Architecture

`cli-ghost` is built on top of the **Elm Architecture** via [Charm's Bubble Tea](https://github.com/charmbracelet/bubbletea).

```text
       ┌────────────────┐
       │   User Input   │ (Keypresses / WPM)
       └───────┬────────┘
               │
               ▼
┌──────────────────────────────┐       ┌────────────────┐
│   Update Loop (tea.Tick)     ├──────►│ Render View    │
│  - Physics (Sine-wave calc)  │       │ (Lip Gloss UI) │
│  - State Management          │       └────────────────┘
└──────────────────────────────┘

```

## 🤝 Contributing

Contributions, issues, and feature requests are welcome!

Feel free to check out the [issues page](https://github.com/Kenyu-f/cli-ghost/issues).

1. Fork the Project
2. Create your Feature Branch (`git checkout -b feature/AmazingFeature`)
3. Commit your Changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the Branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## 📝 License

Distributed under the MIT License. See `LICENSE` for more information.

---
