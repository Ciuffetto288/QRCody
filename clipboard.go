package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// setClipboardPNG copia un'immagine PNG negli appunti di sistema.
// Usa solo strumenti già presenti nel sistema operativo, senza dipendenze
// native e senza rete.
func setClipboardPNG(data []byte) error {
	dir, err := os.MkdirTemp("", "qrcody-clip")
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "qrcode.png")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		os.RemoveAll(dir)
		return err
	}
	cleanup := func() {
		go func() {
			time.Sleep(5 * time.Second)
			os.RemoveAll(dir)
		}()
	}

	switch runtime.GOOS {
	case "darwin":
		script := fmt.Sprintf(`set the clipboard to (read (POSIX file %q) as «class PNGf»)`, path)
		if err := exec.Command("osascript", "-e", script).Run(); err != nil {
			cleanup()
			return fmt.Errorf("copia negli appunti non riuscita: %w", err)
		}
		cleanup()
		return nil
	case "windows":
		winPath := strings.ReplaceAll(path, "'", "''")
		script := `Add-Type -AssemblyName System.Windows.Forms; ` +
			`Add-Type -AssemblyName System.Drawing; ` +
			`$img = [System.Drawing.Image]::FromFile('` + winPath + `'); ` +
			`[System.Windows.Forms.Clipboard]::SetImage($img); $img.Dispose()`
		if err := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script).Run(); err != nil {
			cleanup()
			return fmt.Errorf("copia negli appunti non riuscita: %w", err)
		}
		cleanup()
		return nil
	case "linux":
		if os.Getenv("WAYLAND_DISPLAY") != "" {
			if _, err := exec.LookPath("wl-copy"); err == nil {
				data, _ := os.ReadFile(path)
				cmd := exec.Command("wl-copy", "--type", "image/png")
				stdin, err := cmd.StdinPipe()
				if err == nil {
					go func() {
						_, _ = stdin.Write(data)
						_ = stdin.Close()
					}()
					if err := cmd.Run(); err == nil {
						cleanup()
						return nil
					}
				}
			}
		}
		if _, err := exec.LookPath("xclip"); err == nil {
			cmd := exec.Command("xclip", "-selection", "clipboard", "-t", "image/png", "-i", path)
			if err := cmd.Run(); err == nil {
				cleanup()
				return nil
			}
		}
		cleanup()
		return fmt.Errorf("serve wl-copy o xclip per copiare immagini negli appunti")
	default:
		cleanup()
		return fmt.Errorf("copia immagini non supportata su %s", runtime.GOOS)
	}
}
