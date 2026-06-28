# dumb

A simple tmux layout manager for terminal-based development.

`dumb` is a small Go CLI tool that configures a tmux window into a 4-pane workspace. It renames the current window to the current directory name, splits it, and launches your development tools.

## Layout

When run inside a tmux session, `dumb` sets up your window like this:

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
|              Left Shell               |              Right Shell              |
|                                       |                                       |
+---------------------------------------+---------------------------------------+
```

1. **AI Pane (Top-Left):** Runs your terminal-based AI assistant (defaults to `opencode`).
2. **Diff Pane (Top-Right):** Runs a diff or file-watching tool (defaults to `differ`).
3. **Left Shell (Bottom-Left, 20% height):** A shell for building, testing, or running commands.
4. **Right Shell (Bottom-Right, 20% height):** A shell for background processes or monitoring.

The top-left AI pane is automatically focused once the layout is set up.

---

## Installation

Make sure you have `tmux` installed.

### Homebrew

```shell
brew install dpuwork/tap/dumb
```

### mise

```shell
mise plugins install dumb https://github.com/dpuwork/dumb.git
mise use -g dumb@latest
```

### From Source

1. Clone the repository:
   ```shell
   git clone https://github.com/dpuwork/dumb.git
   cd dumb
   ```

2. Build and install:
   ```shell
   go build -o dumb main.go
   sudo cp dumb /usr/local/bin/dumb
   ```

---

## Usage

Start or attach to a tmux session:

```shell
tmux new -s dev
```

Inside the session, run:

```shell
dumb [ai-tool] [diff-tool]
```

Running `dumb` without arguments defaults to `dumb opencode differ`.

### Suggested Tools

Any interactive terminal command can be passed. Some suggestions:

#### AI Tools (Left Pane)
- [**opencode**](https://opencode.ai/) (Default)
- [**Claude Code**](https://github.com/anthropics/claude-code) (`claude`)
- [**Codex**](https://github.com/openai/codex) (`codex`)
- [**Pi**](https://github.com/earendil-works/pi) (`pi`)

#### Diff & Status Tools (Right Pane)
- [**differ**](https://github.com/dpuwork/differ) (Default)
- [**hunk**](https://github.com/modem-dev/hunk)
- [**lumen**](https://github.com/jnsahaj/lumen)
- [**monocle**](https://github.com/josephschmitt/monocle)
- [**tuicr**](https://github.com/agavra/tuicr)
- `git diff` / `git status`

### Examples

- **Default** (`opencode` and `differ`):
  ```shell
  dumb
  ```

- **Claude Code** and **Hunk**:
  ```shell
  dumb claude hunk
  ```

- **Codex** and standard **git diff**:
  ```shell
  dumb codex "git diff"
  ```

### Options

* `-v`, `--version`: Print the version.

---

## Preview

![Screenshot](./assets/screenshot.png)
