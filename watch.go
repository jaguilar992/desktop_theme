package desktop_theme

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"strings"
	"time"
)

// kdePollInterval es cada cuánto se revisa kdeglobals (KDE no tiene un aviso como gsettings monitor).
const kdePollInterval = 3 * time.Second

// Watch avisa con changed(dark) cada vez que el escritorio cambia entre claro y oscuro, hasta que ctx termine.
// No espera: vigila en segundo plano. changed se llama desde otra goroutine, una vez por cambio real (no si
// el escritorio vuelve a decir lo mismo); si la app dibuja con una biblioteca de interfaz, que lo pase a su
// hilo (p. ej. mainthread.Start en miqt).
//
// GNOME avisa al instante (gsettings monitor; el proceso termina con ctx y, en Linux, también si la app
// muere); kdeglobals se revisa cada 3 segundos.
func Watch(ctx context.Context, changed func(dark bool)) {
	sources := []source{func(ctx context.Context, notify func()) { watchFile(ctx, kdeGlobals(), kdePollInterval, notify) }}
	if gsettings, err := exec.LookPath("gsettings"); err == nil {
		sources = append(sources, func(ctx context.Context, notify func()) { watchGSettings(ctx, gsettings, notify) })
	}
	watch(ctx, PrefersDark, sources, changed)
}

// source avisa con notify cuando la preferencia pudo haber cambiado, hasta que ctx termine.
type source func(ctx context.Context, notify func())

// watch junta los avisos de las fuentes y compara la preferencia en una sola goroutine.
func watch(ctx context.Context, prefers func() bool, sources []source, changed func(dark bool)) {
	events := make(chan struct{}, 1)
	notify := func() {
		select {
		case events <- struct{}{}:
		default: // ya hay un aviso pendiente
		}
	}
	dark := prefers()
	for _, s := range sources {
		go s(ctx, notify)
	}
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-events:
				if now := prefers(); now != dark {
					dark = now
					changed(now)
				}
			}
		}
	}()
}

// watchGSettings escucha org.gnome.desktop.interface y avisa cuando cambian color-scheme o gtk-theme.
func watchGSettings(ctx context.Context, gsettings string, notify func()) {
	cmd := exec.CommandContext(ctx, gsettings, "monitor", "org.gnome.desktop.interface")
	dieWithParent(cmd)
	out, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return
	}
	scanner := bufio.NewScanner(out)
	for scanner.Scan() {
		if line := scanner.Text(); strings.HasPrefix(line, "color-scheme:") || strings.HasPrefix(line, "gtk-theme:") {
			notify()
		}
	}
	_ = cmd.Wait()
}

// watchFile avisa cuando cambia la fecha de modificación de path (revisa cada interval).
func watchFile(ctx context.Context, path string, interval time.Duration, notify func()) {
	var last time.Time
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if info, err := os.Stat(path); err == nil {
			if !last.IsZero() && !info.ModTime().Equal(last) {
				notify()
			}
			last = info.ModTime()
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
