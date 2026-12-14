//go:build !windows && !darwin

package main


// En Linux el idioma de una terminal se obtiene del entorno, ya procesado por
// environmentLanguages; si no hay uno compatible el respaldo es inglés.
func systemLanguages() []string { return nil }
