package desktop_theme

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// gsettings falso: lo que respondería cada clave (sin la clave = gsettings no la tiene).
func gsettings(values map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		value, ok := values[key]
		return value, ok
	}
}

func kdeFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "kdeglobals")
	os.WriteFile(path, []byte(content), 0o644)
	return path
}

func TestPrefersDark(t *testing.T) {
	noKDE := filepath.Join(t.TempDir(), "no-existe")
	for _, c := range []struct {
		name string
		get  map[string]string
		kde  string // contenido de kdeglobals; "" = no existe
		want bool
	}{
		{"GNOME oscuro", map[string]string{"color-scheme": "'prefer-dark'\n"}, "", true},
		{"GNOME claro manda aunque el tema GTK diga dark", map[string]string{"color-scheme": "'prefer-light'\n", "gtk-theme": "'Adwaita-dark'\n"}, "", false},
		{"GNOME sin preferencia: el tema GTK", map[string]string{"color-scheme": "'default'\n", "gtk-theme": "'Yaru-dark'\n"}, "", true},
		{"GNOME sin preferencia y tema claro", map[string]string{"color-scheme": "'default'\n", "gtk-theme": "'Adwaita'\n"}, "", false},
		{"KDE oscuro", nil, "[General]\nColorScheme=BreezeDark\n", true},
		{"KDE claro", nil, "[General]\nColorScheme=BreezeLight\n", false},
		{"KDE con espacios y mayúsculas", nil, "[General]\n  colorscheme=MiEsquemaDARK  \n", true},
		{"nada", nil, "", false},
	} {
		path := noKDE
		if c.kde != "" {
			path = kdeFile(t, c.kde)
		}
		if got := prefersDark(gsettings(c.get), path); got != c.want {
			t.Errorf("%s: %v, quería %v", c.name, got, c.want)
		}
	}
}

func TestKDEGlobalsFollowsXDGConfigHome(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/tmp/config")
	if got := kdeGlobals(); got != "/tmp/config/kdeglobals" {
		t.Errorf("con XDG_CONFIG_HOME: %s", got)
	}
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "/home/ana")
	if got := kdeGlobals(); got != "/home/ana/.config/kdeglobals" {
		t.Errorf("sin XDG_CONFIG_HOME: %s", got)
	}
}

// Watch avisa una vez por cambio real, no por cada aviso de las fuentes, y deja de avisar con ctx cancelado.
func TestWatchReportsOnlyRealChanges(t *testing.T) {
	var mu sync.Mutex
	dark := false
	prefers := func() bool { mu.Lock(); defer mu.Unlock(); return dark }
	set := func(v bool) { mu.Lock(); dark = v; mu.Unlock() }

	trigger := make(chan struct{})
	fake := func(ctx context.Context, notify func()) {
		for {
			select {
			case <-ctx.Done():
				return
			case <-trigger:
				notify()
			}
		}
	}
	got := make(chan bool, 10)
	ctx, cancel := context.WithCancel(context.Background())
	watch(ctx, prefers, []source{fake}, func(d bool) { got <- d })

	expect := func(want bool) {
		t.Helper()
		select {
		case d := <-got:
			if d != want {
				t.Fatalf("aviso %v, quería %v", d, want)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("no avisó %v", want)
		}
	}
	none := func(what string) {
		t.Helper()
		select {
		case d := <-got:
			t.Fatalf("%s: avisó %v", what, d)
		case <-time.After(100 * time.Millisecond):
		}
	}
	trigger <- struct{}{} // aviso sin cambio
	none("sin cambio")
	set(true)
	trigger <- struct{}{}
	expect(true)
	set(false)
	trigger <- struct{}{}
	expect(false)
	cancel()
	set(true)
	select {
	case trigger <- struct{}{}:
		t.Error("la fuente siguió escuchando después de cancelar")
	case <-time.After(100 * time.Millisecond):
	}
	none("después de cancelar")
}

// watchFile avisa cuando cambia la fecha de modificación (así se vigila kdeglobals).
func TestWatchFileNotifiesOnModification(t *testing.T) {
	path := kdeFile(t, "ColorScheme=BreezeLight\n")
	notified := make(chan struct{}, 10)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go watchFile(ctx, path, 20*time.Millisecond, func() { notified <- struct{}{} })
	time.Sleep(60 * time.Millisecond) // primera lectura: solo anota la fecha
	select {
	case <-notified:
		t.Fatal("avisó sin cambios")
	default:
	}
	later := time.Now().Add(time.Minute)
	os.WriteFile(path, []byte("ColorScheme=BreezeDark\n"), 0o644)
	os.Chtimes(path, later, later)
	select {
	case <-notified:
	case <-time.After(2 * time.Second):
		t.Fatal("no avisó el cambio")
	}
	if !kdePrefersDark(strings.NewReader("ColorScheme=BreezeDark")) {
		t.Error("kdePrefersDark")
	}
}
