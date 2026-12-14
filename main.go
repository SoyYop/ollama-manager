package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"unicode"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// ui agrupa los widgets y el estado de la aplicación. Sus campos se leen y
// modifican en el bucle de eventos de tview; las goroutines de red entregan
// sus resultados mediante QueueUpdateDraw, nunca escribiendo widgets directamente.
type ui struct {
	app                     *tview.Application
	client                  *Client
	pages                   *tview.Pages
	list, actions           *tview.List
	details, status, header *tview.TextView
	body, right             *tview.Flex
	models, shown           []Model // Inventario completo y vista filtrada/ordenada, respectivamente.
	filter                  string
	bySize, busy, modal     bool   // busy evita solicitudes operativas simultáneas; modal aísla el teclado.
	generation              uint64 // Invalida respuestas de detalles de una selección anterior.
	focus                   int    // 0: modelos, 1: detalles, 2: operaciones; se conserva al abrir diálogos.
}


// plain elimina caracteres de control externos conservando los saltos de línea.
// No escapa etiquetas de tview: se usa Escape adicionalmente donde están activas.
func plain(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' {
			return ' '
		}
		return r
	}, text)
}


func (u *ui) message(text string) { u.status.SetText(plain(text)) }


func (u *ui) selected() *Model {
	index := u.list.GetCurrentItem()
	if index < 0 || index >= len(u.shown) {
		return nil
	}
	return &u.shown[index]
}


// setFocus sincroniza el panel activo y su borde. La rotación modular se usa
// para Tab/Shift+Tab; las flechas aplican transiciones explícitas en newUI.
func (u *ui) setFocus(index int) {
	u.focus = (index + 3) % 3
	panels := []tview.Primitive{u.list, u.details, u.actions}
	for i, box := range []*tview.Box{u.list.Box, u.details.Box, u.actions.Box} {
		color := tcell.ColorGray
		if i == u.focus {
			color = tcell.ColorAqua
		}
		box.SetBorderColor(color)
	}
	u.app.SetFocus(panels[u.focus])
}


// populate reconstruye la vista local al filtrar, ordenar o renovar el inventario.
// Conserva la selección por nombre; si desapareció, elige una posición cercana.
// Debe ejecutarse en el bucle de eventos y no consulta el inventario por HTTP.
func (u *ui) populate() {
	name := ""
	old := u.list.GetCurrentItem()
	if m := u.selected(); m != nil {
		name = m.Name
	}
	u.generation++
	u.shown = nil
	for _, m := range u.models {
		if strings.Contains(strings.ToLower(m.Name), strings.ToLower(u.filter)) {
			u.shown = append(u.shown, m)
		}
	}
	sort.Slice(u.shown, func(i, j int) bool {
		if u.bySize && u.shown[i].Size != u.shown[j].Size {
			return u.shown[i].Size > u.shown[j].Size
		}
		return u.shown[i].Name < u.shown[j].Name
	})
	// Evita consultas de detalles por selecciones intermedias durante la reconstrucción.
	u.list.SetChangedFunc(nil).Clear()
	index := min(max(old, 0), max(len(u.shown)-1, 0))
	for i, m := range u.shown {
		u.list.AddItem(tview.Escape(plain(m.Name))+"  "+size(m.Size), "", 0, nil)
		if m.Name == name {
			index = i
		}
	}
	u.list.SetCurrentItem(index).SetChangedFunc(func(int, string, string, rune) { u.showSelected() })
	u.list.SetTitle(fmt.Sprintf(" Modelos %d/%d · %s ", len(u.shown), len(u.models), tview.Escape(plain(u.filter))))
	var total int64
	for _, m := range u.models {
		total += m.Size
	}
	u.header.SetText(fmt.Sprintf(" Ollama Manager · %d modelos · %s (suma lógica)", len(u.models), size(total)))
	u.showSelected()
}


// detailText prepara los detalles sin efectos secundarios. Con data nil muestra
// los metadatos del inventario mientras llega /show. Busca el contexto por sufijo
// porque cada arquitectura utiliza un prefijo diferente en model_info.
func detailText(m Model, data *ModelInfo) string {
	d := m.Details
	caps := m.Capabilities
	context := any(d.Context)
	params := ""
	if data != nil {
		d = data.Details
		caps = data.Capabilities
		params = data.Parameters
		context = d.Context
		for key, value := range data.Info {
			if strings.HasSuffix(key, ".context_length") {
				context = value
				break
			}
		}
	}
	ctx := fmt.Sprint(context)
	if ctx == "0" || ctx == "<nil>" {
		ctx = "No disponible"
	}
	names := map[string]string{"completion": "Texto", "embedding": "Embeddings", "tools": "Herramientas", "thinking": "Razonamiento", "vision": "Visión", "insert": "Completar código"}
	translated := []string{}
	for _, c := range caps {
		if v, ok := names[c]; ok {
			translated = append(translated, v)
		} else {
			translated = append(translated, c)
		}
	}
	value := func(s string) string {
		if s == "" {
			return "No disponible"
		}
		return s
	}
	text := fmt.Sprintf("%s\n\nTamaño: %s\nParámetros: %s\nCuantización: %s\nFamilia: %s\nFormato: %s\nContexto máximo (tokens): %s\nCapacidades: %s\n\nReferencia de pesos en memoria: %s.\nNo es un mínimo garantizado de RAM o VRAM. Contexto y buffers requieren memoria adicional.\nEl contexto activo puede ser menor que el máximo.", m.Name, size(m.Size), value(d.Parameters), value(d.Quantization), value(d.Family), value(d.Format), ctx, value(strings.Join(translated, ", ")), size(m.Size))
	if params != "" {
		text += "\n\nConfiguración:\n" + params
	}
	return plain(text)
}


// showSelected muestra los datos disponibles y amplía los detalles sin bloquear
// la navegación. Cada selección recibe una generación: una respuesta tardía
// solo puede actualizar el panel si sigue correspondiendo a la generación activa.
func (u *ui) showSelected() {
	u.generation++
	ticket := u.generation
	model := u.selected()
	if model == nil {
		u.details.SetText("No hay modelos para mostrar.")
		return
	}
	m := *model
	u.details.SetText(detailText(m, nil)).ScrollToBeginning()
	go func() {
		data, err := u.client.show(m.Name)
		u.app.QueueUpdateDraw(func() {
			if ticket != u.generation {
				return
			}
			if err != nil {
				u.message(err.Error())
				return
			}
			u.details.SetText(detailText(m, &data))
		})
	}()
}


// refresh obtiene el inventario en segundo plano. busy protege la operación
// hasta procesar su resultado; ante un error se conserva el inventario anterior.
func (u *ui) refresh() {
	if u.busy {
		return
	}
	u.busy = true
	u.message("Conectando con Ollama…")
	go func() {
		models, err := u.client.models("tags")
		u.app.QueueUpdateDraw(func() {
			u.busy = false
			if err != nil {
				u.message(err.Error())
				return
			}
			u.models = models
			u.populate()
			u.message("Conectado: " + u.client.base)
		})
	}()
}


// centered coloca un diálogo entre espacios flexibles. Esos espacios dejan ver
// la pantalla principal; el propio diálogo debe dibujar un fondo opaco.
func centered(p tview.Primitive, width, height int) tview.Primitive {
	return tview.NewFlex().AddItem(nil, 0, 1, false).AddItem(tview.NewFlex().SetDirection(tview.FlexRow).AddItem(nil, 0, 1, false).AddItem(p, height, 1, true).AddItem(nil, 0, 1, false), width, 1, true).AddItem(nil, 0, 1, false)
}


func (u *ui) closeModal() { u.pages.RemovePage("dialog"); u.modal = false; u.setFocus(u.focus) }


// prompt solicita texto (actualmente, el filtro de búsqueda). Cierra el diálogo
// y restaura el foco antes de invocar done; al cancelar no invoca el callback.
func (u *ui) prompt(title, description string, done func(string)) {
	if u.modal || u.busy {
		return
	}
	u.modal = true
	input := tview.NewInputField().SetLabel("Nombre: ")
	form := tview.NewForm().AddFormItem(input)
	form.AddButton("Confirmar", func() { value := input.GetText(); u.closeModal(); done(value) }).AddButton("Cancelar", u.closeModal)
	form.SetBorder(true).SetTitle(title)
	text := tview.NewTextView().SetText(plain(description)).SetWrap(true)
	layout := tview.NewFlex().SetDirection(tview.FlexRow).AddItem(text, 6, 0, false).AddItem(form, 7, 0, true)
	layout.SetBorder(true)
	layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			u.closeModal()
			return nil
		}
		if event.Key() == tcell.KeyEnter && input.HasFocus() {
			value := input.GetText()
			u.closeModal()
			done(value)
			return nil
		}
		return event
	})
	u.pages.AddPage("dialog", centered(layout, 72, 15), true, true)
	u.app.SetFocus(form)
}


// remove captura el modelo seleccionado y abre su confirmación, con No activo
// por defecto. Solo Sí inicia el borrado asíncrono y la renovación del inventario.
// El objetivo capturado se mantiene aunque cambie posteriormente la selección.
func (u *ui) remove() {
	if u.modal || u.busy {
		return
	}
	m := u.selected()
	if m == nil {
		u.message("Selecciona un modelo.")
		return
	}
	model := *m
	done := func(index int) {
		u.closeModal()
		if index != 1 {
			u.message("Eliminación cancelada.")
			return
		}
		u.busy = true
		u.message("Eliminando " + model.Name + "…")
		go func() {
			err := u.client.remove(model.Name, model.Name)
			u.app.QueueUpdateDraw(func() {
				u.busy = false
				if err != nil {
					u.message(err.Error())
					return
				}
				u.refresh()
			})
		}()
	}
	buttons := []*tview.Button{tview.NewButton("No"), tview.NewButton("Sí")}
	labels := []string{"No", "Sí"}
	for i, button := range buttons {
		button.SetStyle(tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorNavy))
		button.SetActivatedStyle(tcell.StyleDefault.Foreground(tcell.ColorYellow).Background(tcell.ColorBlack).Bold(true))
		button.SetSelectedFunc(func() { done(i) })
		button.SetFocusFunc(func() {
			for j, other := range buttons {
				other.SetBorder(j == i)
				label := labels[j]
				if j == i {
					label = "> " + label + " <"
				}
				other.SetLabel(label)
			}
		})
		button.SetBorderColor(tcell.ColorYellow).SetBorderAttributes(tcell.AttrBold)
		button.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
			switch event.Key() {
			case tcell.KeyEscape:
				done(0)
				return nil
			case tcell.KeyRight, tcell.KeyTab:
				u.app.SetFocus(buttons[min(i+1, 1)])
				return nil
			case tcell.KeyLeft, tcell.KeyBacktab:
				u.app.SetFocus(buttons[max(i-1, 0)])
				return nil
			case tcell.KeyUp, tcell.KeyDown:
				return nil
			}
			return event
		})
	}
	text := tview.NewTextView().SetText(plain(fmt.Sprintf("¿Eliminar %s (%s)?\n\nPuedes volver a descargarlo o recrearlo.\nEl espacio liberado varía si comparte archivos.\n\n←/→ o Tab: elegir · Enter: confirmar · Esc: cancelar", model.Name, size(model.Size))))
	text.SetBackgroundColor(tcell.ColorNavy)
	row := tview.NewFlex().AddItem(nil, 0, 1, false).AddItem(buttons[0], 10, 0, true).AddItem(nil, 2, 0, false).AddItem(buttons[1], 10, 0, false).AddItem(nil, 0, 1, false)
	// Flex deja transparentes sus huecos por defecto. Sustituir Box hace opacos
	// los separadores y márgenes, cubriendo también los bordes de paneles inferiores.
	row.Box = tview.NewBox().SetBackgroundColor(tcell.ColorNavy)
	dialog := tview.NewFlex().SetDirection(tview.FlexRow).AddItem(text, 0, 1, false).AddItem(row, 3, 0, true)
	dialog.Box = tview.NewBox().SetBackgroundColor(tcell.ColorNavy)
	dialog.SetBorder(true).SetTitle(" Eliminar modelo ").SetBorderPadding(1, 1, 1, 1)
	u.modal = true
	u.pages.AddPage("dialog", centered(dialog, 72, 16), true, true)
	u.app.SetFocus(buttons[0])
}


// memory consulta /ps sin cargar modelos y presenta una instantánea desplazable.
// El consumo es el informado por Ollama, no el total de memoria del sistema.
func (u *ui) memory() {
	if u.busy || u.modal {
		return
	}
	u.busy = true
	u.message("Consultando memoria…")
	go func() {
		models, err := u.client.models("ps")
		u.app.QueueUpdateDraw(func() {
			u.busy = false
			if err != nil {
				u.message(err.Error())
				return
			}
			text := "No hay modelos cargados."
			if len(models) > 0 {
				text = ""
				for _, m := range models {
					vram := "No disponible"
					if m.VRAM != nil {
						vram = size(*m.VRAM)
					}
					text += fmt.Sprintf("%s\nMemoria del modelo: %s · GPU: %s\nContexto activo: %d\n\n", m.Name, size(m.Size), vram, m.Context)
				}
			}
			text += "\nValores de Ollama; no representan el consumo total del sistema.\n\nEsc o Enter para cerrar."
			view := tview.NewTextView().SetText(plain(text))
			view.SetBorder(true).SetTitle(" Memoria · ↑↓ desplazar ")
			view.SetInputCapture(func(e *tcell.EventKey) *tcell.EventKey {
				if e.Key() == tcell.KeyEscape || e.Key() == tcell.KeyEnter {
					u.closeModal()
					return nil
				}
				return e
			})
			u.modal = true
			u.pages.AddPage("dialog", centered(view, 76, 20), true, true)
			u.app.SetFocus(view)
			u.message("Consulta completada.")
		})
	}()
}


// newUI compone los paneles, conecta sus operaciones y define la navegación.
// No inicia el bucle de eventos ni realiza solicitudes, lo que permite probar
// los widgets con una terminal simulada y un cliente HTTP de prueba.
func newUI(client *Client) *ui {
	u := &ui{client: client, app: tview.NewApplication(), bySize: true}
	u.list = tview.NewList().ShowSecondaryText(false)
	u.list.SetBorder(true).SetTitle(" Modelos ")
	u.details = tview.NewTextView().SetWrap(true)
	u.details.SetBorder(true).SetTitle(" Detalles · PgUp/PgDn desplazar ")
	u.actions = tview.NewList().ShowSecondaryText(false).SetWrapAround(false)
	u.actions.SetBorder(true).SetTitle(" Operaciones · Enter ")
	u.header = tview.NewTextView()
	u.status = tview.NewTextView().SetTextColor(tcell.ColorYellow)
	u.actions.AddItem("Ver memoria cargada", "", 0, u.memory).AddItem("Eliminar modelo", "", 0, u.remove).AddItem("Actualizar listado", "", 0, u.refresh).AddItem("Cambiar orden: tamaño / nombre", "", 0, func() { u.bySize = !u.bySize; u.populate() })
	u.list.SetSelectedFunc(func(int, string, string, rune) { u.setFocus(1) })
	u.right = tview.NewFlex().SetDirection(tview.FlexRow).AddItem(u.details, 0, 1, false).AddItem(u.actions, 6, 0, false)
	u.body = tview.NewFlex().AddItem(u.list, 0, 2, true).AddItem(u.right, 0, 3, false)
	help := tview.NewTextView().SetText(" Flechas/Tab: navegar · PgUp/PgDn: detalles · / Buscar · Supr Borrar · Q Salir").SetBackgroundColor(tcell.ColorBlue)
	root := tview.NewFlex().SetDirection(tview.FlexRow).AddItem(u.header, 1, 0, false).AddItem(u.body, 0, 1, true).AddItem(u.status, 1, 0, false).AddItem(help, 1, 0, false)
	u.pages = tview.NewPages().AddPage("main", root, true, true)
	u.app.SetRoot(u.pages, true).EnableMouse(true).SetInputCapture(func(e *tcell.EventKey) *tcell.EventKey {
		if e.Key() == tcell.KeyCtrlC {
			u.app.Stop()
			return nil
		}
		// Un diálogo recibe sus propias teclas: los atajos globales no deben
		// cambiar el modelo ni ejecutar acciones detrás de la confirmación.
		if u.modal {
			return e
		}
		switch e.Key() {
		case tcell.KeyRight:
			if u.list.HasFocus() {
				u.setFocus(1)
			}
			return nil
		case tcell.KeyLeft:
			if u.details.HasFocus() || u.actions.HasFocus() {
				u.setFocus(0)
			}
			return nil
		case tcell.KeyDown:
			if u.details.HasFocus() {
				u.setFocus(2)
				return nil
			}
		case tcell.KeyUp:
			if u.actions.HasFocus() && u.actions.GetCurrentItem() == 0 {
				u.setFocus(1)
				return nil
			}
			if u.details.HasFocus() {
				return nil
			}
		case tcell.KeyTab:
			u.setFocus(u.focus + 1)
			return nil
		case tcell.KeyBacktab:
			u.setFocus(u.focus - 1)
			return nil
		case tcell.KeyDelete:
			if !u.busy {
				u.remove()
			}
			return nil
		case tcell.KeyEscape:
			u.filter = ""
			u.populate()
			return nil
		}
		switch e.Rune() {
		case 'q', 'Q':
			if !u.busy {
				u.app.Stop()
			}
			return nil
		case 'r', 'R':
			u.refresh()
			return nil
		case '/':
			u.prompt(" Buscar ", "Escribe parte del nombre. Vacío muestra todos los modelos.", func(v string) { u.filter = strings.TrimSpace(v); u.populate() })
			return nil
		}
		return e
	})
	// Antes de dibujar, refleja también el foco cambiado con ratón y adapta
	// la distribución al ancho actual, sin modificar el recorrido de teclado.
	u.app.SetBeforeDrawFunc(func(screen tcell.Screen) bool {
		if !u.modal {
			for i, box := range []*tview.Box{u.list.Box, u.details.Box, u.actions.Box} {
				color := tcell.ColorGray
				if box.HasFocus() {
					u.focus = i
					color = tcell.ColorAqua
				}
				box.SetBorderColor(color)
			}
		}
		w, _ := screen.Size()
		if w < 85 {
			u.body.SetDirection(tview.FlexRow)
		} else {
			u.body.SetDirection(tview.FlexColumn)
		}
		return false
	})
	u.setFocus(0)
	return u
}


// main valida la conexión configurada y entrega el control del terminal a tview.
// La primera consulta se programa después del primer dibujo, con el bucle activo.
func main() {
	client, err := newClient(os.Getenv("OLLAMA_HOST"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	u := newUI(client)
	// QueueUpdateDraw necesita que el bucle esté activo para recibir resultados.
	started := false
	u.app.SetAfterDrawFunc(func(tcell.Screen) {
		if !started {
			started = true
			u.refresh()
		}
	})
	if err := u.app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "No se pudo abrir la terminal:", err)
		os.Exit(1)
	}
}
