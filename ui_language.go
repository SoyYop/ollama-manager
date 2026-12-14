package main

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const appVersion = "v1.1.1"
const authorLinkedIn = "https://www.linkedin.com/in/jorgerojasmata/"


func (u *ui) t(key string, args ...any) string {
	if text := u.current.Text[key]; text != "" {
		if len(args) == 0 {
			return text
		}
	}
	return translate(u.language, key, args...)
}


// applyLanguage cambia la referencia al catálogo activo y refresca únicamente
// textos. No reconstruye la lista de modelos ni consulta HTTP: preserva el filtro,
// la selección, la posición de lectura y el panel enfocado.
func (u *ui) applyLanguage(id string) {
	c, ok := catalogs[id]
	if !ok {
		id = "en"
		c = catalogs[id]
	}
	u.language = id
	u.current = c
	u.inventoryLabels()
	u.details.SetTitle(" " + u.t("details.title") + " ")
	u.actions.SetTitle(" " + u.t("operations.title") + " ")
	index := u.actions.GetCurrentItem()
	u.actions.Clear()
	u.actions.AddItem(u.t("action.memory"), "", 0, u.memory).
		AddItem(u.t("action.delete"), "", 0, u.remove).
		AddItem(u.t("action.refresh"), "", 0, u.refresh).
		AddItem(u.t("action.sort"), "", 0, func() { u.bySize = !u.bySize; u.populate() }).
		AddItem(u.t("action.language"), "", 0, u.chooseLanguage).
		AddItem(u.t("action.about"), "", 0, u.about)
	u.actions.SetCurrentItem(max(0, index))
	u.helps.SetText(" " + u.t("help"))
	row, col := u.details.GetScrollOffset()
	if m := u.selected(); m != nil {
		data := u.detailData
		if u.detailModel != m.Name {
			data = nil
		}
		u.details.SetText(detailText(id, *m, data))
	} else {
		u.details.SetText(u.t("models.empty"))
	}
	u.details.ScrollTo(row, col)
}


// chooseLanguage ofrece nombres nativos y atajos numéricos independientes del
// idioma actual. La preferencia se guarda solo al confirmar, nunca al cancelar.
func (u *ui) chooseLanguage() {
	if u.modal || u.busy {
		return
	}
	choices := tview.NewList().ShowSecondaryText(false).SetWrapAround(false)
	choices.SetBorder(true).SetTitle(" " + u.t("language.title") + " ")
	for index, id := range languageOrder {
		choices.AddItem(catalogs[id].Name, "", rune('1'+index), nil)
		if id == u.language {
			choices.SetCurrentItem(index)
		}
	}
	choices.SetSelectedFunc(func(index int, _ string, _ string, _ rune) {
		id := languageOrder[index]
		u.closeModal()
		u.applyLanguage(id)
		if err := saveLanguage(u.configPath, id); err != nil {
			u.message(u.t("language.unsaved", u.current.Name, err.Error()))
		} else {
			u.message(u.t("language.saved", u.current.Name))
		}
	})
	choices.SetInputCapture(func(e *tcell.EventKey) *tcell.EventKey {
		if e.Key() == tcell.KeyEscape {
			u.closeModal()
			return nil
		}
		return e
	})
	u.modal = true
	u.pages.AddPage("dialog", centered(choices, 64, 9), true, true)
	u.app.SetFocus(choices)
}


// about muestra contacto confirmado por el autor. Solo presenta el enlace;
// no abre el navegador ni transmite información desde la aplicación.
func (u *ui) about() {
	if u.modal || u.busy {
		return
	}
	view := tview.NewTextView().SetText(u.t("about.body", appVersion, authorLinkedIn))
	view.SetBorder(true).SetTitle(" "+u.t("about.title")+" ").SetBorderPadding(1, 1, 1, 1)
	view.SetInputCapture(func(e *tcell.EventKey) *tcell.EventKey {
		if e.Key() == tcell.KeyEscape || e.Key() == tcell.KeyEnter {
			u.closeModal()
			return nil
		}
		return e
	})
	u.modal = true
	u.pages.AddPage("dialog", centered(view, 76, 18), true, true)
	u.app.SetFocus(view)
}


func (u *ui) showError(err error) { u.message(localizedError(u.language, err)) }
