# dumb

A lightweight, no-nonsense tmux layout manager for terminal-based development.

Instead of building yet another bloated Electron-based coding interface, `dumb` is a simple Go CLI tool that configures your `tmux` session into an efficient, multi-pane development cockpit. It renames your tmux window to the current directory name and splits the window into a highly practical four-pane layout.

## How It Works

When run inside a `tmux` session, `dumb` structures your window like this:

```
+---------------------------------------+---------------------------------------+
|                                       |                                       |
|                                       |                                       |
|             AI Tool Pane              |            Diff Tool Pane             |
|              (AI_TOOL)                |             (DIFF_TOOL)               |
|                                       |                                       |
|                                       |                                       |
+---------------------------------------+---------------------------------------+
|                                       |                                       |
|         Shell Pane (Bottom Left)      |        Shell Pane (Bottom Right)      |
|                                       |                                       |
+---------------------------------------+---------------------------------------+
```

1. **AI Pane (Top-Left):** Runs your terminal-based AI assistant (defaults to `opencode`).
2. **Diff Pane (Top-Right, 50% width):** Runs your diffing or file-watching tool (defaults to `differ`).
3. **Bottom-Left Pane (20% height):** A standard shell prompt for building, testing, and executing commands.
4. **Bottom-Right Pane (20% height, 50% width):** Another active shell prompt for running background jobs, monitoring, etc.

Focus is automatically placed in the AI Pane so you can start working right away.

---

## Installation

Ensure you have `tmux` installed on your system before installing `dumb`.

### Homebrew (macOS / Linux)

You can install `dumb` from the official tap:

```shell
brew install dpuwork/tap/dumb
```

### mise

If you use [mise](https://mise.jdx.dev/), install the plugin and use it:

```shell
mise plugins install dumb https://github.com/dpuwork/dumb.git
mise use -g dumb@latest
```

### Manual Installation

1. **Clone the repository:**
   ```shell
   git clone https://github.com/dpuwork/dumb.git
   cd dumb
   ```

2. **Build and install the binary:**
   ```shell
   go build -o dumb main.go
   sudo cp dumb /usr/local/bin/dumb
   ```

---

## Usage

Start or attach to a `tmux` session:

```shell
tmux new -s dev
```

Inside your tmux session, navigate to your project directory and run:

```shell
dumb [ai-tool] [diff-tool]
```

By default, running `dumb` without arguments is equivalent to running `dumb opencode differ`.

### Suggested Tools

You can pass any interactive command or terminal tool you like. Here are some popular suggestions:

#### AI Tools (Left Pane)
- [**opencode**](https://opencode.ai/) (Default)
- [**Claude Code**](https://github.com/anthropics/claude-code) (`claude`): Anthropic's interactive CLI agent.
- [**Codex**](https://github.com/openai/codex) (`codex`): Fast and lightweight terminal AI assistant.
- [**Pi**](https://github.com/earendil-works/pi) (`pi`): A minimal terminal coding harness.

#### Diff & Status Tools (Right Pane)
- [**differ**](https://github.com/dpuwork/differ) (Default): A lightweight terminal side-by-side diff tool.
- [**hunk**](https://github.com/modem-dev/hunk): An interactive terminal diff viewer.
- [**lumen**](https://github.com/jnsahaj/lumen): A minimal terminal UI for git.
- [**monocle**](https://github.com/josephschmitt/monocle): A file-monitoring and task-running dashboard.
- [**tuicr**](https://github.com/agavra/tuicr): A sleek terminal-based code review interface.
- **git diff / git status**: Standard git utilities.

### Examples:

- **Default configuration** (`opencode` and `differ`):
  ```shell
  dumb
  ```

- **Claude Code** with **Hunk**:
  ```shell
  dumb claude hunk
  ```

- **Codex** with standard **git diff**:
  ```shell
  dumb codex "git diff"
  ```

### Command Options

* `--version` / `-v`: Show the current version of `dumb`.

---

## Visuals

![Screenshot](./assets/screenshot.png)
