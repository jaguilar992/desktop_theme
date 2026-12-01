//go:build !linux

package desktop_theme

import "os/exec"

func dieWithParent(*exec.Cmd) {}
