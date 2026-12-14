package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Details reúne los metadatos comunes de un modelo, sin cargarlo para inferencia.
type Details struct {
	Family       string `json:"family"`
	Format       string `json:"format"`
	Parameters   string `json:"parameter_size"`
	Quantization string `json:"quantization_level"`
	Context      int64  `json:"context_length"`
}

// Model representa tanto un modelo instalado (/tags) como uno cargado (/ps).
// En /tags, Size corresponde al tamaño en disco; en /ps, a la memoria del modelo.
type Model struct {
	Name         string   `json:"name"`
	Size         int64    `json:"size"`
	VRAM         *int64   `json:"size_vram"` // nil distingue un dato ausente de cero bytes en GPU.
	Context      int64    `json:"context_length"`
	Details      Details  `json:"details"`
	Capabilities []string `json:"capabilities"`
}

// ModelInfo contiene la respuesta ampliada de /show. Las claves de Info varían
// según la arquitectura del modelo, por eso no se representan con campos fijos.
type ModelInfo struct {
	Details      Details        `json:"details"`
	Info         map[string]any `json:"model_info"`
	Capabilities []string       `json:"capabilities"`
	Parameters   string         `json:"parameters"`
}

// Client encapsula el acceso HTTP a Ollama y se comparte entre las consultas
// en segundo plano. No conoce widgets ni modifica el estado de la interfaz.
type Client struct {
	base string
	http *http.Client
}

// localError conserva la clave y los argumentos, sin fijar el idioma en una
// goroutine de red. La UI lo traduce al recibirlo; los errores del servidor y
// los detalles del sistema se mantienen en su idioma original.
type localError struct {
	key  string
	args []any
}


func (e localError) Error() string { return translate("en", e.key, e.args...) }


func localizedError(language string, err error) string {
	var local localError
	if errors.As(err, &local) {
		return translate(language, local.key, local.args...)
	}
	return err.Error()
}


// newClient normaliza OLLAMA_HOST y restringe la conexión a direcciones locales.
// El plazo de espera evita solicitudes indefinidas; no se siguen redirecciones
// para impedir que un servidor local derive una operación a otro destino.
func newClient(address string) (*Client, error) {
	if address == "" {
		address = "http://127.0.0.1:11434"
	}
	if !strings.Contains(address, "://") {
		address = "http://" + address
	}
	u, err := url.Parse(address)
	if err != nil {
		return nil, localError{key: "error.address"}
	}
	host := u.Hostname()
	if (u.Scheme != "http" && u.Scheme != "https") || (host != "localhost" && host != "127.0.0.1" && host != "::1") || u.User != nil {
		return nil, localError{key: "error.local"}
	}
	return &Client{base: u.Scheme + "://" + u.Host, http: &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}


// request centraliza la serialización JSON, los errores HTTP y los de Ollama.
// path es relativo a /api/. Si output es nil, no se decodifica una respuesta
// de éxito; esto admite eliminaciones que devuelven un cuerpo vacío.
// La lectura se limita a 8 MiB para acotar la memoria usada por una respuesta.
func (c *Client) request(method, path string, body any, output any) error {
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, c.base+"/api/"+path, reader)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := c.http.Do(req)
	if err != nil {
		return localError{key: "error.connect", args: []any{c.base, err.Error()}}
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return err
	}
	var failure struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal(data, &failure)
	if failure.Error != "" {
		return fmt.Errorf("Ollama: %s", failure.Error)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("Ollama: HTTP %d", res.StatusCode)
	}
	if output != nil {
		if err := json.Unmarshal(data, output); err != nil {
			return localError{key: "error.response", args: []any{err.Error()}}
		}
	}
	return nil
}


// models consulta "tags" para el inventario o "ps" para los modelos en memoria.
func (c *Client) models(path string) ([]Model, error) {
	var data struct {
		Models []Model `json:"models"`
	}
	err := c.request("GET", path, nil, &data)
	return data.Models, err
}


func (c *Client) show(name string) (ModelInfo, error) {
	var data ModelInfo
	err := c.request("POST", "show", map[string]string{"model": name}, &data)
	return data, err
}


// remove comprueba que el nombre autorizado coincida con el objetivo y vuelve
// a consultar el inventario antes de borrar. La confirmación Sí/No pertenece
// a la interfaz: confirmation se suministra internamente tras aceptar el diálogo.
// Ollama administra los archivos compartidos; aquí no se borran archivos a mano.
func (c *Client) remove(name, confirmation string) error {
	if name == "" || confirmation != name {
		return localError{key: "error.confirmation"}
	}
	models, err := c.models("tags")
	if err != nil {
		return err
	}
	for _, model := range models {
		if model.Name == name {
			return c.request("DELETE", "delete", map[string]string{"model": name}, nil)
		}
	}
	return localError{key: "error.missing"}
}


func size(bytes int64) string { return fmt.Sprintf("%.2f GiB", float64(bytes)/(1<<30)) }
