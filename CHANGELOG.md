# Changelog

## v1.1.1

- Keep the English word “Language” visible next to the local label for F2 in the operations list, footer, and language selector title. Users can find their way back even after choosing an unfamiliar language.
- Shorten non-English footer hints to keep the bilingual F2 label within 80 terminal columns.

## v1.1.0

- Embedded JSON translations for English, Spanish, Brazilian Portuguese, Simplified Chinese, and German.
- Initial locale detection on Windows, macOS, and Linux, with English fallback.
- F2 language selector with native names, shortcuts 1–5, live translation, and persistent per-user preference.
- `OLLAMA_MANAGER_LANG` override for a single process.
- F1 About dialog with version and author Jorge Rojas Mata's LinkedIn contact.
- Localized application errors while preserving raw server and operating-system details.
- Translation contract, preference persistence, and terminal rendering tests for all five languages.

## v1.0.0

First public release.

- Three-panel terminal interface with automatic model details.
- Model search and sorting by name or disk size.
- Loaded-model memory view, including GPU allocation when available.
- Arrow-key and Tab navigation with bounded operation and confirmation lists.
- Yes/No deletion confirmation, defaulting to No, with an opaque background and high-contrast focus border.
- Local-only Ollama HTTP client, with no model loading required for inspection.
- Standalone Windows x64, Linux x64, and macOS Apple Silicon builds.
- English and Spanish documentation; the application interface is in Spanish.
