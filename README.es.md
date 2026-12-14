# Ollama Manager

**Tus modelos locales, ordenados desde la terminal.**

Consulta lo que tienes instalado, identifica qué ocupa más espacio y elimina lo que ya no necesitas. Una aplicación en Go con paneles de texto, navegación por teclado y confirmación visual de borrado.

[**Descargar la última versión**](https://github.com/SoyYop/ollama-manager/releases/latest) · [English](README.md) · [Guía completa de teclas](README.md#keyboard-guide)

## Para empezar

Solo necesitas **Ollama instalado e iniciado** y el ejecutable para tu plataforma. No necesitas instalar Go, Node.js, Python ni paquetes adicionales.

| Plataforma | Archivo de descarga |
| --- | --- |
| Windows x64 | `ollama-manager_v1.0.0_windows_amd64.zip` |
| Linux x64 | `ollama-manager_v1.0.0_linux_amd64.tar.gz` |
| macOS Apple Silicon | `ollama-manager_v1.0.0_macos_arm64.tar.gz` |

En Windows, extrae el ZIP y abre `OllamaManager.exe`. En Linux o macOS, extrae el archivo y ejecuta `chmod +x ollama-manager` seguido de `./ollama-manager` desde esa carpeta.

Se recomienda una terminal de **80 columnas y 30 filas**. Los paneles se apilan al reducir el ancho. Windows se ha probado de forma interactiva; los ejecutables Linux/macOS se generan por compilación cruzada y todavía no se han probado de forma interactiva en sus plataformas de destino. La interfaz y los comentarios del código están en español. Se incluye una plantilla opcional de CI en `docs/ci.example.yml`; no está activada.

## Qué puedes hacer

- Listar y buscar modelos; ordenarlos por nombre o tamaño.
- Consultar automáticamente parámetros, cuantización, contexto máximo, familia y capacidades mientras te desplazas.
- Ver memoria de modelos cargados, incluida la VRAM cuando Ollama la informa.
- Eliminar con un diálogo **No / Sí** que muestra el modelo exacto. «No» es la opción inicial; el botón seleccionado tiene borde amarillo e indicador textual y la selección se detiene en los extremos.
- Trabajar con el servidor local: la aplicación no incorpora analítica ni carga modelos para consultar sus características.

## Teclado

**↑↓** seleccionan modelos. **→** lleva al detalle; desde allí **↓** lleva a operaciones y **←** vuelve al listado. En operaciones, **↑** desde el primer elemento vuelve al detalle, **↓** se detiene en el último y **←** vuelve a modelos.

**Tab / Shift+Tab** cambian de panel; **Enter** ejecuta una operación. **PageUp / PageDown** desplazan los detalles. **/** abre la búsqueda; **Esc** cancela un diálogo o limpia el filtro. **R** actualiza y **Q** sale cuando no hay una operación en curso.

**Supr** abre la confirmación. Flechas o Tab eligen No/Sí; **Enter** confirma y **Esc** cancela. **Ctrl+C** cierra la aplicación.

## Conexión y tamaños

Conecta a `http://127.0.0.1:11434`. Puedes cambiar el puerto con `OLLAMA_HOST`; solo se aceptan `localhost`, `127.0.0.1` y `::1`.

```powershell
$env:OLLAMA_HOST = 'http://127.0.0.1:11435'
.\OllamaManager.exe
```

Los tamaños usan GiB. La suma puede contar archivos compartidos y no equivale al espacio que recuperarás. La referencia de memoria de los pesos no es un requisito garantizado: contexto y buffers requieren memoria adicional. La vista de memoria informa lo que comunica Ollama, no el consumo total del sistema.

Los modelos descargados pueden volver a descargarse; los personalizados pueden necesitar su Modelfile o archivos originales para recrearse. La aplicación no los respalda.

## Código y contribuciones

Con Go 1.23 o superior:

```sh
git clone https://github.com/SoyYop/ollama-manager.git
cd ollama-manager
go test ./...
go vet ./...
go run .
```

`./build.ps1` genera los tres ejecutables. Consulta [doc.go](doc.go) para la arquitectura, [CONTRIBUTING.md](CONTRIBUTING.md) para contribuir y el [README en inglés](README.md) para compilar y comprobar descargas con SHA-256.

Licencia [MIT](LICENSE). Proyecto de la comunidad, sin afiliación oficial con Ollama.
