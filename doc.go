// Ollama Manager es una aplicación de terminal para administrar modelos locales.
//
// client.go contiene el contrato JSON y el acceso HTTP a Ollama; main.go contiene
// la composición de paneles, la navegación y el estado de la interfaz. El cliente
// no depende de tview y no carga modelos para consultar sus características.
//
// La interfaz sigue un único bucle de eventos. Las consultas HTTP se ejecutan en
// goroutines y publican sus resultados mediante QueueUpdateDraw. El inventario
// completo y la vista filtrada se mantienen separados. Una generación de selección
// descarta respuestas de detalles que ya no corresponden al modelo activo.
//
// Los diálogos aíslan las teclas de la pantalla principal. El borrado captura el
// modelo objetivo, solicita Sí/No y vuelve a comprobar su existencia en Ollama.
// Las pruebas usan httptest y una pantalla tcell simulada para verificar llamadas,
// navegación, confirmación y renderizado sin modificar modelos reales.
//
// i18n.go carga los JSON de locales/ integrados con go:embed y resuelve la
// preferencia del usuario. ui_language.go actualiza los widgets conservando su
// estado. Los archivos locale_*.go aíslan la detección nativa por plataforma,
// sin CGO. Los errores propios conservan claves de traducción hasta llegar al
// bucle de eventos; los mensajes originales del servidor no se traducen.
package main
