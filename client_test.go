package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)


func TestRemoveConfirmationAndExistence(t *testing.T) {
	deletes := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/tags":
			w.Write([]byte(`{"models":[{"name":"prueba:1b"}]}`))
		case "/api/delete":
			if r.Method != "DELETE" {
				t.Error("método incorrecto")
			}
			var body map[string]string
			json.NewDecoder(r.Body).Decode(&body)
			if body["model"] != "prueba:1b" {
				t.Error("nombre incorrecto")
			}
			deletes++
			w.Write([]byte(`{}`))
		}
	}))
	defer server.Close()
	client, _ := newClient(server.URL)
	if client.remove("prueba:1b", "otro") == nil {
		t.Fatal("aceptó confirmación incorrecta")
	}
	if client.remove("ausente", "ausente") == nil {
		t.Fatal("aceptó modelo ausente")
	}
	if deletes != 0 {
		t.Fatal("eliminó antes de validar")
	}
	if err := client.remove("prueba:1b", "prueba:1b"); err != nil {
		t.Fatal(err)
	}
	if deletes != 1 {
		t.Fatal("no eliminó exactamente una vez")
	}
}


func TestClientErrors(t *testing.T) {
	if _, err := newClient("https://example.com"); err == nil {
		t.Fatal("aceptó servidor remoto")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
		w.Write([]byte(`{"error":"modelo ausente"}`))
	}))
	defer server.Close()
	c, _ := newClient(server.URL)
	if _, err := c.show("ausente"); err == nil {
		t.Fatal("no informó error")
	}
}
