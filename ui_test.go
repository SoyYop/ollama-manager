package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)


func TestPanelsAndDeleteCancellation(t *testing.T) {
	var deletes atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/show":
			w.Write([]byte(`{"details":{"family":"familia-prueba"}}`))
		case "/api/delete":
			deletes.Add(1)
			w.Write([]byte(`{}`))
		case "/api/tags":
			w.Write([]byte(`{"models":[{"name":"prueba:1b","size":1024}]}`))
		default:
			w.Write([]byte(`{"models":[]}`))
		}
	}))
	defer server.Close()
	c, _ := newClient(server.URL)
	u := newUI(c)
	screen := tcell.NewSimulationScreen("UTF-8")
	screen.SetSize(110, 35)
	u.app.SetScreen(screen)
	finished := make(chan error, 1)
	go func() { finished <- u.app.Run() }()
	defer func() {
		u.app.Stop()
		select {
		case err := <-finished:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(3 * time.Second):
			t.Error("no cerró")
		}
	}()
	u.app.QueueUpdateDraw(func() { u.models = []Model{{Name: "prueba:1b", Size: 1024}}; u.populate() })
	deadline := time.Now().Add(3 * time.Second)
	for {
		ready := false
		u.app.QueueUpdateDraw(func() { ready = strings.Contains(u.details.GetText(false), "familia-prueba") })
		if ready {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("no cargó detalles")
		}
		time.Sleep(10 * time.Millisecond)
	}
	u.app.QueueUpdateDraw(func() {
		handler := u.app.GetInputCapture()
		handler(tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone))
		if !u.details.HasFocus() {
			t.Error("Tab no cambió a detalles")
		}
		handler(tcell.NewEventKey(tcell.KeyBacktab, 0, tcell.ModNone))
		if !u.list.HasFocus() {
			t.Error("Shift+Tab no volvió a modelos")
		}
		press := func(key tcell.Key) {
			e := handler(tcell.NewEventKey(key, 0, tcell.ModNone))
			if e != nil {
				u.app.GetFocus().InputHandler()(e, func(p tview.Primitive) { u.app.SetFocus(p) })
			}
		}
		press(tcell.KeyRight)
		if !u.details.HasFocus() {
			t.Error("derecha no abrió detalles")
		}
		press(tcell.KeyLeft)
		if !u.list.HasFocus() {
			t.Error("izquierda desde detalles no volvió a modelos")
		}
		press(tcell.KeyRight)
		press(tcell.KeyDown)
		if !u.actions.HasFocus() {
			t.Error("abajo desde detalles no abrió operaciones")
		}
		press(tcell.KeyUp)
		if !u.details.HasFocus() {
			t.Error("arriba desde primera operación no volvió a detalles")
		}
		press(tcell.KeyDown)
		for i := 0; i < 8; i++ {
			press(tcell.KeyDown)
		}
		if u.actions.GetCurrentItem() != u.actions.GetItemCount()-1 {
			t.Error("operaciones no se detuvo al final")
		}
		press(tcell.KeyUp)
		if !u.actions.HasFocus() || u.actions.GetCurrentItem() != u.actions.GetItemCount()-2 {
			t.Error("arriba no recorrió operaciones")
		}
		press(tcell.KeyLeft)
		if !u.list.HasFocus() {
			t.Error("izquierda desde operaciones no volvió a modelos")
		}
		u.remove()
		if !u.modal {
			t.Error("no abrió confirmación")
		}
		no := u.app.GetFocus().(*tview.Button)
		hasBorder := func(button *tview.Button) bool {
			button.SetRect(0, 0, 10, 3)
			_, _, width, _ := button.GetInnerRect()
			return width == 8
		}
		if !hasBorder(no) {
			t.Error("No seleccionado no tiene borde")
		}
		press(tcell.KeyLeft)
		if u.app.GetFocus() != no {
			t.Error("izquierda desde No rotó")
		}
		press(tcell.KeyRight)
		yes := u.app.GetFocus().(*tview.Button)
		if yes == no || !hasBorder(yes) || hasBorder(no) {
			t.Error("el borde no sigue la selección")
		}
		press(tcell.KeyRight)
		press(tcell.KeyTab)
		if u.app.GetFocus() != yes {
			t.Error("derecha o Tab desde Sí rotó")
		}
		press(tcell.KeyLeft)
		if u.app.GetFocus() != no || !hasBorder(no) || hasBorder(yes) {
			t.Error("no volvió a No con su borde")
		}
		press(tcell.KeyEnter)
		if u.modal {
			t.Error("Enter sobre No no cerró confirmación")
		}
		u.remove()
		press(tcell.KeyEscape)
		if u.modal {
			t.Error("Esc no canceló confirmación")
		}
		u.filter = "ausente"
		u.populate()
		if u.list.GetItemCount() != 0 {
			t.Error("no filtró")
		}
	})
	if deletes.Load() != 0 {
		t.Fatal("cancelar eliminó un modelo")
	}
	u.app.QueueUpdateDraw(func() {
		u.filter = ""
		u.populate()
		u.remove()
		for _, key := range []tcell.Key{tcell.KeyRight, tcell.KeyEnter} {
			e := u.app.GetInputCapture()(tcell.NewEventKey(key, 0, tcell.ModNone))
			if e != nil {
				u.app.GetFocus().InputHandler()(e, func(p tview.Primitive) { u.app.SetFocus(p) })
			}
		}
	})
	deadline = time.Now().Add(3 * time.Second)
	for {
		done := false
		u.app.QueueUpdateDraw(func() { done = !u.busy && !u.modal })
		if done {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("no terminó la confirmación Sí")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if deletes.Load() != 1 {
		t.Fatal("Sí no eliminó exactamente una vez")
	}
}


func TestConfirmationDrawsOpaqueBackgroundAndContrastingBorder(t *testing.T) {
	u := newUI(nil)
	u.shown = []Model{{Name: "prueba:1b", Size: 1024}}
	u.list.AddItem("prueba:1b", "", 0, nil)
	u.remove()
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(110, 35)
	for y := 0; y < 35; y++ {
		for x := 0; x < 110; x++ {
			screen.SetContent(x, y, '─', nil, tcell.StyleDefault)
		}
	}
	_, overlay := u.pages.GetFrontPage()
	overlay.SetRect(0, 0, 110, 35)
	overlay.Draw(screen)
	// The padding must erase every underlying horizontal line, too.
	for y := 10; y < 24; y++ {
		r, _, style, _ := screen.GetContent(20, y)
		_, bg, _ := style.Decompose()
		if r != ' ' || bg != tcell.ColorNavy {
			t.Errorf("fondo transparente en fila %d: %q", y, r)
		}
	}
	button := u.app.GetFocus().(*tview.Button)
	x, y, _, _ := button.GetRect()
	r, _, style, _ := screen.GetContent(x, y)
	fg, bg, attrs := style.Decompose()
	if r == ' ' || fg == bg || fg != tcell.ColorYellow || attrs&tcell.AttrBold == 0 {
		t.Error("borde seleccionado sin contraste")
	}
	if button.GetLabel() != "> No <" {
		t.Error("falta indicador textual de selección")
	}
}
