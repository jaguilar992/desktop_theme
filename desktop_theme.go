// Package desktop_theme dice si el escritorio de Linux pide modo oscuro y avisa cuando cambia.
//
// Lee la preferencia de GNOME (gsettings: color-scheme y, si no dice nada, el nombre del tema GTK) y la de KDE
// (ColorScheme en kdeglobals). Sirve a las apps que dibujan su propia paleta (p. ej. Qt con el estilo Fusion),
// que en Linux no reciben ese cambio del sistema. En otros sistemas PrefersDark devuelve false y Watch no
// avisa nunca: macOS y Windows ya lo resuelven solos.
package desktop_theme

import (
	"bufio"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// PrefersDark dice si el escritorio pide modo oscuro: primero GNOME (gsettings), después KDE (kdeglobals).
func PrefersDark() bool { return prefersDark(gsettingsGet, kdeGlobals()) }

// gsettingsGet lee una clave de org.gnome.desktop.interface; ok = false si no hay gsettings o falla.
func gsettingsGet(key string) (string, bool) {
	gsettings, err := exec.LookPath("gsettings")
	if err != nil {
		return "", false
	}
	out, err := exec.Command(gsettings, "get", "org.gnome.desktop.interface", key).Output()
	return string(out), err == nil
}

// prefersDark decide con get (gsettings) y el archivo kdeglobals de KDE.
func prefersDark(get func(key string) (string, bool), kdeFile string) bool {
	if scheme, ok := get("color-scheme"); ok {
		switch {
		case strings.Contains(scheme, "prefer-dark"):
			return true
		case strings.Contains(scheme, "prefer-light"):
			return false
		}
	}
	if theme, ok := get("gtk-theme"); ok && strings.Contains(strings.ToLower(theme), "dark") {
		return true
	}
	if file, err := os.Open(kdeFile); err == nil {
		defer file.Close()
		return kdePrefersDark(file)
	}
	return false
}

// kdePrefersDark lee kdeglobals: ColorScheme=BreezeDark (o cualquier esquema con "dark" en el nombre).
func kdePrefersDark(kdeglobals io.Reader) bool {
	scanner := bufio.NewScanner(kdeglobals)
	for scanner.Scan() {
		line := strings.ToLower(strings.TrimSpace(scanner.Text()))
		if strings.HasPrefix(line, "colorscheme=") {
			return strings.Contains(line, "dark")
		}
	}
	return false
}

// kdeGlobals es la ruta de kdeglobals ($XDG_CONFIG_HOME o ~/.config).
func kdeGlobals() string {
	config := os.Getenv("XDG_CONFIG_HOME")
	if config == "" {
		config = filepath.Join(os.Getenv("HOME"), ".config")
	}
	return filepath.Join(config, "kdeglobals")
}
