package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Los catálogos viajan dentro del binario; el usuario no necesita archivos JSON externos.
//
//go:embed locales/*.json
var localeFiles embed.FS

type catalog struct {
	ID   string            `json:"id"`
	Name string            `json:"name"`
	Text map[string]string `json:"text"`
}

var languageOrder = []string{"en", "es", "pt-BR", "zh-Hans", "de"}
var catalogs = loadCatalogs()


// loadCatalogs carga una única vez los recursos de compilación. Un JSON inválido
// es un defecto de distribución, no una preferencia recuperable del usuario.
func loadCatalogs() map[string]catalog {
	result := make(map[string]catalog)
	for _, id := range languageOrder {
		data, err := localeFiles.ReadFile("locales/" + id + ".json")
		if err != nil {
			panic(err)
		}
		var c catalog
		if err := json.Unmarshal(data, &c); err != nil {
			panic(err)
		}
		if c.ID != id || c.Name == "" || c.Text == nil {
			panic("invalid language catalog: " + id)
		}
		result[id] = c
	}
	return result
}


// translate usa inglés como respaldo por clave. Los parámetros se formatean
// después de elegir el texto, conservando nombres y metadatos originales.
func translate(language, key string, args ...any) string {
	text := catalogs[language].Text[key]
	if text == "" {
		text = catalogs["en"].Text[key]
	}
	if text == "" {
		return key
	}
	if len(args) > 0 {
		return fmt.Sprintf(text, args...)
	}
	return text
}


// normalizeLanguage acepta nombres POSIX y etiquetas BCP-47. No convierte chino
// tradicional en simplificado: si no hay una traducción compatible usa el respaldo.
func normalizeLanguage(value string) string {
	value = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(value), "_", "-"))
	value = strings.Split(strings.Split(value, ".")[0], "@")[0]
	switch {
	case value == "c" || value == "posix":
		return "en"
	case value == "en" || strings.HasPrefix(value, "en-"):
		return "en"
	case value == "es" || strings.HasPrefix(value, "es-"):
		return "es"
	case value == "pt" || strings.HasPrefix(value, "pt-"):
		return "pt-BR"
	case value == "de" || strings.HasPrefix(value, "de-"):
		return "de"
	case value == "zh" || value == "zh-cn" || value == "zh-sg" || strings.HasPrefix(value, "zh-hans"):
		return "zh-Hans"
	}
	return ""
}


// environmentLanguages respeta las variables del entorno de terminal. C/POSIX
// fuerza inglés; LANGUAGE admite una lista ordenada separada por dos puntos.
func environmentLanguages(getenv func(string) string) []string {
	base := ""
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if base = getenv(key); base != "" {
			break
		}
	}
	if strings.EqualFold(strings.Split(base, ".")[0], "C") || strings.EqualFold(base, "POSIX") {
		return []string{"en"}
	}
	result := strings.Split(getenv("LANGUAGE"), ":")
	return append(result, base)
}


func settingsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "ollama-manager", "settings.json"), nil
}


// initialLanguage prioriza una selección explícita del proceso, después la
// preferencia guardada, el entorno y el idioma del sistema. Configuración
// ausente o dañada no impide iniciar la aplicación.
func initialLanguage() string {
	path, _ := settingsPath()
	return resolveLanguage(os.Getenv("OLLAMA_MANAGER_LANG"), path, environmentLanguages(os.Getenv), systemLanguages)
}


func resolveLanguage(override, path string, environment []string, system func() []string) string {
	if id := normalizeLanguage(override); id != "" {
		return id
	}
	var preference struct {
		Language string `json:"language"`
	}
	if data, err := os.ReadFile(path); err == nil && json.Unmarshal(data, &preference) == nil {
		if _, ok := catalogs[preference.Language]; ok {
			return preference.Language
		}
	}
	for _, value := range environment {
		if id := normalizeLanguage(value); id != "" {
			return id
		}
	}
	for _, value := range system() {
		if id := normalizeLanguage(value); id != "" {
			return id
		}
	}
	return "en"
}


// saveLanguage escribe mediante un temporal en el mismo directorio para evitar
// configuraciones parciales. Un fallo solo impide recordar el idioma: la UI ya
// puede utilizar la elección durante la sesión actual.
func saveLanguage(path, id string) error {
	if _, ok := catalogs[id]; !ok {
		return fmt.Errorf("unsupported language: %s", id)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, _ := json.MarshalIndent(struct {
		Language string `json:"language"`
	}{id}, "", "  ")
	file, err := os.CreateTemp(filepath.Dir(path), "settings-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if _, err = file.Write(append(data, '\n')); err != nil {
		file.Close()
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
