package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/mattn/go-runewidth"
	"github.com/rivo/tview"
)


// Las traducciones deben mantener el contrato de claves y argumentos del inglés.
func TestCatalogContracts(t *testing.T) {
	formats := regexp.MustCompile(`%[sd]`)
	for _, id := range languageOrder {
		t.Run(id, func(t *testing.T) {
			c := catalogs[id]
			if len(c.Text) != len(catalogs["en"].Text) {
				t.Fatal("different key count")
			}
			for key, english := range catalogs["en"].Text {
				text := c.Text[key]
				if text == "" {
					t.Errorf("missing %s", key)
					continue
				}
				verbs := formats.FindAllString(english, -1)
				if !reflect.DeepEqual(verbs, formats.FindAllString(text, -1)) {
					t.Errorf("format mismatch: %s", key)
				}
				args := []any{}
				for _, verb := range verbs {
					if verb == "%d" {
						args = append(args, 3)
					} else {
						args = append(args, "model:1b")
					}
				}
				if rendered := translate(id, key, args...); strings.Contains(rendered, "%!") {
					t.Errorf("invalid format: %s", key)
				}
			}
			if runewidth.StringWidth(c.Text["help"])+1 > 80 {
				t.Error("help exceeds 80 terminal columns")
			}
			for _, key := range []string{"button.no", "button.yes"} {
				if runewidth.StringWidth(c.Text[key])+6 > 10 {
					t.Errorf("button too wide: %s", key)
				}
			}
		})
	}
	catalogs["test"] = catalog{Text: map[string]string{}}
	defer delete(catalogs, "test")
	if got := translate("test", "button.yes"); got != "Yes" {
		t.Fatalf("missing English fallback: %s", got)
	}
}


func TestLocaleAndPreferenceResolution(t *testing.T) {
	cases := map[string]string{"es_CL.UTF-8": "es", "de-DE": "de", "pt_PT": "pt-BR", "zh_CN.UTF-8": "zh-Hans", "zh-Hans-SG": "zh-Hans", "zh-TW": "", "zh-Hant": "", "en_GB": "en", "C.UTF-8": "en", "fr_FR": ""}
	for input, want := range cases {
		if got := normalizeLanguage(input); got != want {
			t.Errorf("%s: %s, want %s", input, got, want)
		}
	}
	env := map[string]string{"LC_ALL": "C.UTF-8", "LANGUAGE": "es:de", "LANG": "de_DE"}
	get := func(k string) string { return env[k] }
	if got := environmentLanguages(get); !reflect.DeepEqual(got, []string{"en"}) {
		t.Fatal("C must override LANGUAGE")
	}
	delete(env, "LC_ALL")
	if got := environmentLanguages(get); got[0] != "es" {
		t.Fatal("LANGUAGE preference lost")
	}
	path := filepath.Join(t.TempDir(), "config", "settings.json")
	native := func() []string { return []string{"de-DE"} }
	if got := resolveLanguage("", path, nil, native); got != "de" {
		t.Fatal("native fallback failed")
	}
	if got := resolveLanguage("", path, []string{"fr", "pt_BR"}, native); got != "pt-BR" {
		t.Fatal("environment fallback failed")
	}
	if err := saveLanguage(path, "zh-Hans"); err != nil {
		t.Fatal(err)
	}
	if got := resolveLanguage("", path, []string{"es"}, native); got != "zh-Hans" {
		t.Fatal("saved preference ignored")
	}
	if got := resolveLanguage("en", path, nil, native); got != "en" {
		t.Fatal("explicit override ignored")
	}
	if err := saveLanguage(path, "de"); err != nil {
		t.Fatal("cannot replace saved preference:", err)
	}
	if got := resolveLanguage("", path, nil, native); got != "de" {
		t.Fatal("replacement not saved")
	}
	if err := os.WriteFile(path, []byte("broken JSON"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := resolveLanguage("", path, []string{"es"}, native); got != "es" {
		t.Fatal("corrupt configuration blocked detection")
	}
	if got := resolveLanguage("", path, nil, func() []string { return nil }); got != "en" {
		t.Fatal("English fallback missing")
	}
	if err := saveLanguage(filepath.Dir(path), "es"); err == nil {
		t.Fatal("saving over directory should fail")
	}
}


func TestLanguageSwitchPreservesStateAndAbout(t *testing.T) {
	u := newUI(nil)
	u.configPath = filepath.Join(t.TempDir(), "settings.json")
	u.models = []Model{{Name: "keep:1b", Size: 1024}}
	u.shown = append([]Model(nil), u.models...)
	u.list.AddItem("keep:1b", "", 0, nil)
	u.filter = "keep"
	u.actions.SetCurrentItem(2)
	u.setFocus(2)
	u.detailModel = "keep:1b"
	u.detailData = &ModelInfo{Details: Details{Family: "original-family"}}
	press := func(key tcell.Key) {
		e := u.app.GetInputCapture()(tcell.NewEventKey(key, 0, tcell.ModNone))
		if e != nil {
			u.app.GetFocus().InputHandler()(e, func(p tview.Primitive) { u.app.SetFocus(p) })
		}
	}
	press(tcell.KeyF2)
	if !u.modal {
		t.Fatal("F2 did not open language selector")
	}
	chooser := u.app.GetFocus().(*tview.List)
	if chooser.GetItemCount() != 5 {
		t.Fatal("missing language")
	}
	chooser.SetCurrentItem(4)
	press(tcell.KeyEnter)
	if u.language != "de" || u.modal || !u.actions.HasFocus() {
		t.Fatal("language or focus not updated")
	}
	for _, id := range languageOrder {
		u.applyLanguage(id)
		if u.selected().Name != "keep:1b" || u.filter != "keep" || u.actions.GetCurrentItem() != 2 || !u.actions.HasFocus() {
			t.Fatal("state changed during translation")
		}
		if !strings.Contains(u.details.GetText(false), "original-family") {
			t.Fatal("metadata changed")
		}
		if !strings.Contains(u.details.GetTitle(), catalogs[id].Text["details.title"]) {
			t.Fatal("title not translated")
		}
		press(tcell.KeyF1)
		text := u.app.GetFocus().(*tview.TextView).GetText(false)
		if !strings.Contains(text, "Jorge Rojas Mata") || !strings.Contains(text, authorLinkedIn) {
			t.Fatal("author contact missing")
		}
		press(tcell.KeyEscape)
	}
	press(tcell.KeyF2)
	press(tcell.KeyEscape)
	if got := resolveLanguage("", u.configPath, nil, func() []string { return nil }); got != "de" {
		t.Fatal("cancel changed saved preference")
	}
	u.configPath = t.TempDir()
	press(tcell.KeyF2)
	u.app.GetFocus().(*tview.List).SetCurrentItem(1)
	press(tcell.KeyEnter)
	if u.language != "es" || !strings.Contains(u.status.GetText(false), "No se pudo guardar") {
		t.Fatal("save error prevented session language")
	}
}


// Dibuja cada idioma sobre líneas preexistentes y verifica el foco de botones
// por celdas, incluyendo los caracteres chinos de dos columnas.
func TestLocalizedConfirmationRendering(t *testing.T) {
	for _, id := range languageOrder {
		for _, width := range []int{80, 110} {
			t.Run(fmt.Sprintf("%s/%d", id, width), func(t *testing.T) {
				u := newUI(nil)
				u.applyLanguage(id)
				u.shown = []Model{{Name: "model:1b", Size: 1024}}
				u.list.AddItem("model:1b", "", 0, nil)
				u.remove()
				screen := tcell.NewSimulationScreen("UTF-8")
				if err := screen.Init(); err != nil {
					t.Fatal(err)
				}
				defer screen.Fini()
				screen.SetSize(width, 35)
				for y := 0; y < 35; y++ {
					for x := 0; x < width; x++ {
						screen.SetContent(x, y, '─', nil, tcell.StyleDefault)
					}
				}
				_, overlay := u.pages.GetFrontPage()
				overlay.SetRect(0, 0, width, 35)
				overlay.Draw(screen)
				button := u.app.GetFocus().(*tview.Button)
				x, y, w, h := button.GetRect()
				if w != 10 || h != 3 {
					t.Fatal("button clipped")
				}
				r, _, style, _ := screen.GetContent(x, y)
				fg, bg, _ := style.Decompose()
				if r == ' ' || fg == bg {
					t.Fatal("invisible border")
				}
				if button.GetLabel() != "> "+u.t("button.no")+" <" {
					t.Fatal("wrong selected label")
				}
				for row := 10; row < 24; row++ {
					r, _, _, _ := screen.GetContent((width-72)/2+1, row)
					if r != ' ' {
						t.Fatal("transparent dialog padding")
					}
				}
			})
		}
	}
}
