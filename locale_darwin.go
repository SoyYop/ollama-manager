package main

import (
	"context"
	"os/exec"
	"strings"
	"time"
)


// systemLanguages consulta las preferencias de macOS usando su herramienta nativa.
// El límite de tiempo evita demorar el inicio y permite seguir compilando sin CGO.
func systemLanguages() []string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, "/usr/bin/defaults", "read", "-g", "AppleLanguages").Output()
	if err != nil {
		return nil
	}
	fields := strings.FieldsFunc(string(output), func(r rune) bool {
		return r == '(' || r == ')' || r == ',' || r == '"' || r == '\n' || r == ' ' || r == '\t'
	})
	return fields
}
