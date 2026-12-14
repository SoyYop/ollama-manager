# Contributing

Keep changes focused on local model maintenance and easy terminal navigation. Bug reports and small, focused pull requests are welcome.

## Development

Use Go 1.23 or newer. Run `go test ./...`, `go vet ./...`, and `go build .` before submitting a pull request. Tests must use simulated servers and terminals; never require deleting a real model.

The UI supports English, Spanish, Brazilian Portuguese, Simplified Chinese, and German; source comments are in Spanish. Document the intent and concurrency constraints of nontrivial functions rather than describing each statement. Keep two blank lines before top-level functions and their documentation comments. `gofmt` collapses those separators to one blank line; restore the extra blank line after formatting.

## Translations

Edit JSON files in `locales/`, preserving the keys and formatting verbs from `en.json`. Catalogs are embedded with `go:embed`. Translate UI text, not model identifiers or raw server messages. Keep labels concise; account for terminal column width rather than byte or rune counts. Run `go test ./...` to check catalog parity, placeholders, language switching, configuration persistence, and dialog rendering in all languages at narrow and wide widths. Native-speaker review of terminology is welcome.

## Architecture

Read `doc.go` first. Keep HTTP transport in `client.go`, independent of widgets. UI state belongs to tview's event loop. Perform network work in goroutines and apply results with `QueueUpdateDraw`. Preserve generation checks that discard details from previous selections.

Dialogs isolate shortcuts, preserve the selected target, and restore focus when closed. Destructive actions require explicit confirmation defaulting to No. Test cancellation and acceptance against a fake server. Rendering tests cover opacity and visible focus, not just widget state.

## Reporting problems

Include the app version, OS/architecture, terminal, Ollama version, reproduction steps, and expected/actual behavior. Remove private information from logs or metadata before posting.
