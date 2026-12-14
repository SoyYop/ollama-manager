<div align="center">

# Ollama Manager

**A small terminal workspace for your local models.**

Inspect what you have. Find what takes up space. Remove what you no longer need.

[![Release](https://img.shields.io/github/v/release/SoyYop/ollama-manager)](https://github.com/SoyYop/ollama-manager/releases/latest)
[![Go](https://img.shields.io/badge/Go-1.23%2B-00ADD8?logo=go&logoColor=white)](go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

[**Download**](https://github.com/SoyYop/ollama-manager/releases/latest) · [Español](README.es.md) · [Keyboard guide](#keyboard-guide) · [Contributing](CONTRIBUTING.md)

</div>

Manage local [Ollama](https://ollama.com) models from a keyboard-friendly interface written in Go. Download a single executable: **no Node.js, Python, Go installation, or package manager required to run it.** The UI is available in **English, Español, Português (Brasil), 简体中文, and Deutsch**. Source comments are in Spanish.

## Your models, at a glance

```text
 Ollama Manager · 3 models · 6.54 GiB (logical total)
┌─ Models ─────────────────┬─ Details ───────────────────────────┐
│ > qwen3:4b      2.33 GiB │ qwen3:4b                            │
│   phi4-mini     2.32 GiB │ Parameters:   4.0B                  │
│   llama3.2:3b   1.88 GiB │ Quantization: Q4_K_M                │
│                         │ Family:       qwen3                 │
│                         ├─ Operations ────────────────────────┤
│                         │ View loaded memory                  │
│                         │ Delete model                        │
│                         │ Refresh models                      │
│                         │ Sort by size / name                 │
│                         │ Language · F2                       │
│                         │ About · F1                          │
└─────────────────────────┴─────────────────────────────────────┘
```

*Layout illustration; the app displays Spanish labels and adapts to terminal width.*

- **Browse and search** installed models; sort by name or largest size first.
- **Inspect automatically** as you move: parameters, quantization, family, format, maximum context, and capabilities reported by Ollama.
- **Check loaded memory**, including GPU memory when reported.
- **Delete with a clear confirmation.** The Yes/No dialog shows the exact target, defaults to No, highlights the selected button with a visible border, and stops at either end instead of wrapping.
- **Stay on the keyboard.** Move from models to details to operations with arrows or Tab. Mouse support is available too.
- **Choose your language.** Automatic first-run detection, a visible F2 language selector, and a saved preference. Translation JSON files are embedded in the executable.
- **Keep it local.** The app calls your local Ollama server; it does not load models just to inspect them or add analytics.

## Download and run

Install and start [Ollama](https://ollama.com), then download your archive from the [latest release](https://github.com/SoyYop/ollama-manager/releases/latest).

| Platform | Release archive | Executable |
| --- | --- | --- |
| Windows x64 | `ollama-manager_v1.1.1_windows_amd64.zip` | `OllamaManager.exe` |
| Linux x64 | `ollama-manager_v1.1.1_linux_amd64.tar.gz` | `ollama-manager` |
| macOS Apple Silicon | `ollama-manager_v1.1.1_macos_arm64.tar.gz` | `ollama-manager` |

**Windows:** extract the ZIP and open `OllamaManager.exe` in Windows Terminal or by double-clicking it.

**Linux / macOS:** extract the archive and run these commands from the extracted folder:

```sh
chmod +x ollama-manager
./ollama-manager
```

Use a terminal of at least **80 columns × 30 rows**. Below 85 columns, panels stack vertically. Windows has been checked interactively; Linux/macOS binaries are cross-compiled and have not been interactively tested on their target systems.

Each release includes `SHA256SUMS.txt`. To verify an archive, compare the command output with its checksum entry:

```powershell
Get-FileHash .\ollama-manager_v1.1.1_windows_amd64.zip -Algorithm SHA256
```

```sh
# Linux
sha256sum ollama-manager_v1.1.1_linux_amd64.tar.gz
# macOS
shasum -a 256 ollama-manager_v1.1.1_macos_arm64.tar.gz
```

## Keyboard guide

| Where | Key | Action |
| --- | --- | --- |
| Models | ↑ / ↓ | Select a model and show its details |
| Models | → or Enter | Focus details |
| Details | ↓ | Focus operations |
| Details | PageUp / PageDown | Scroll details |
| Details or operations | ← | Return to models |
| Operations | ↑ / ↓ | Select an operation; ↓ stops at the last item |
| First operation | ↑ | Return to details |
| Operations | Enter | Run the selected operation |
| Main screen | Tab / Shift+Tab | Cycle panels |
| Main screen | `/` | Search by model name |
| Main screen | Esc | Clear the search |
| Main screen | R | Refresh the inventory |
| Main screen | F2 | Choose a language with arrows/Enter or keys 1–5 |
| Main screen | F1 | About, version, and author contact |
| Main screen | Delete | Open deletion confirmation for the selected model |
| Confirmation | ← / → or Tab / Shift+Tab | Choose No or Yes without wrapping |
| Confirmation | Enter / Esc | Accept the selected answer / cancel |
| Main screen | Q | Quit when no operation is in progress |
| Anywhere | Ctrl+C | Close the application |

## Configuration

The default server is `http://127.0.0.1:11434`. Set `OLLAMA_HOST` to use another **local** port. Accepted hostnames are `localhost`, `127.0.0.1`, and `::1`; remote servers and HTTP redirects are not supported.

```powershell
$env:OLLAMA_HOST = 'http://127.0.0.1:11435'
.\OllamaManager.exe
```

```sh
OLLAMA_HOST=http://127.0.0.1:11435 ./ollama-manager
```

If the server is unavailable, start Ollama and press **R** to reconnect.

### Language preference

The first launch checks terminal locale variables (`LANGUAGE`, `LC_ALL`, `LC_MESSAGES`, `LANG`), then the native UI language on Windows or preferred languages on macOS. Linux uses the terminal environment. English is the fallback; `C`/`POSIX` select English. Chinese Traditional is not silently treated as Simplified Chinese. Portuguese locales use the Brazilian translation.

**F2** opens the language selector; choose with arrows and Enter, or press **1–5**. Its label always includes the English word **Language** alongside the local label (for example, **语言 / Language**), so you can find it even in an unfamiliar language. The change is immediate and preserves the model, filter, panel, and detail scroll position. The preference is stored in `ollama-manager/settings.json` under the OS user configuration directory (`%AppData%` on Windows, `~/Library/Application Support` on macOS, `$XDG_CONFIG_HOME` or `~/.config` on Linux). If saving fails, the language still changes for the current session.

Set `OLLAMA_MANAGER_LANG` to `en`, `es`, `pt-BR`, `zh-Hans`, or `de` to override the saved preference for a process. Otherwise the saved choice takes precedence over automatic detection. Remove the settings file to return to detection. Metadata, model names, and raw server/OS error details are not translated.

## Understanding size and memory

Sizes use **GiB (1024³ bytes)**. Totals may count shared model files more than once and do not promise how much disk space deletion will recover. Ollama handles file cleanup.

The weight-size reference is **not a guaranteed RAM/VRAM requirement**: context and buffers need additional memory. Loaded-memory values come from Ollama, not total process or system consumption. Missing metadata is shown as unavailable rather than inferred.

Downloaded models can be downloaded again; custom models may need their original Modelfile or source files to be recreated. Ollama Manager does not back those up.

## Build from source

Requires Go **1.23 or newer**. Go downloads dependencies during the first build.

```sh
git clone https://github.com/SoyYop/ollama-manager.git
cd ollama-manager
go test ./...
go vet ./...
go build -trimpath -o ollama-manager .
```

On Windows, use `-o OllamaManager.exe`. `go run .` starts the app during development. The PowerShell script `./build.ps1` builds the three distribution binaries in `dist/` with CGO disabled.

| Source | Responsibility |
| --- | --- |
| [doc.go](doc.go) | Architecture overview and concurrency contract |
| [client.go](client.go) | Ollama JSON types, local HTTP transport, errors, deletion checks |
| [main.go](main.go) | Panels, navigation, async operations, confirmation dialogs |
| [i18n.go](i18n.go), [locales/](locales/) | Embedded JSON catalogs, English fallback, locale selection, preference storage |
| [ui_language.go](ui_language.go) | Live UI translation, F2 selector, F1 About |
| `locale_*.go` | Native language detection without CGO |
| [client_test.go](client_test.go) | HTTP contract and deletion validation |
| [ui_test.go](ui_test.go) | Simulated terminal navigation, confirmation, and rendering |

Widget state belongs to tview's event loop. HTTP runs in goroutines and returns through `QueueUpdateDraw`; selection generations discard stale detail responses. Tests simulate HTTP and terminals and do not delete real models.

[docs/ci.example.yml](docs/ci.example.yml) contains an optional GitHub Actions workflow for tests on Windows, Linux, and macOS. It is a template, not an enabled workflow; copy it to `.github/workflows/ci.yml` to enable it using credentials with workflow permissions.

## Contribute

Bug reports and focused pull requests are welcome. Include OS, terminal, Ollama version, and reproduction steps when [opening an issue](https://github.com/SoyYop/ollama-manager/issues). See [CONTRIBUTING.md](CONTRIBUTING.md) for development conventions.

## License and credits

[MIT](LICENSE) © 2026 Jorge Rojas Mata. Built with [tview](https://github.com/rivo/tview) and [tcell](https://github.com/gdamore/tcell). Dependency licenses are included in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) and release archives.

Independent community project; not affiliated with or endorsed by Ollama.

## Author and contact

Created by **Jorge Rojas Mata**. [Contact Jorge on LinkedIn](https://www.linkedin.com/in/jorgerojasmata/). The same contact is available inside the app with **F1 · About**. For bugs and feature requests, please use [GitHub Issues](https://github.com/SoyYop/ollama-manager/issues).
