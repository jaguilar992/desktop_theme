package desktop_theme

import (
	"os/exec"
	"syscall"
)

// dieWithParent hace que el proceso termine si la app muere sin cancelar el contexto.
func dieWithParent(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}
}
