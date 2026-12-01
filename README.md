# desktop_theme

Dice si el escritorio de Linux pide **modo oscuro** y avisa cuando cambia. Sin dependencias.

- **GNOME**: `gsettings` (`color-scheme`; si no dice nada, el nombre del tema GTK). Los cambios llegan al
  instante con `gsettings monitor`.
- **KDE**: `ColorScheme` en `kdeglobals`, que se revisa cada 3 segundos.
- **Otros sistemas**: `PrefersDark` devuelve `false` y `Watch` nunca avisa (macOS y Windows lo resuelven solos).

Sirve a las apps que pintan su propia paleta (p. ej. Qt con el estilo Fusion), que en Linux no reciben ese
cambio del sistema.

```go
import "github.com/jaguilar992/desktop_theme"

aplicar(desktop_theme.PrefersDark())
desktop_theme.Watch(ctx, func(dark bool) {
	// Llega desde otra goroutine: pásalo al hilo de la interfaz (en miqt, mainthread.Start).
	mainthread.Start(func() { aplicar(dark) })
})
```

`Watch` avisa una vez por cambio real y se detiene cuando `ctx` termina (también el `gsettings monitor`; en
Linux, además, el proceso muere con la app).

## Pruebas

```sh
go test ./...
```

Licencia MIT.
