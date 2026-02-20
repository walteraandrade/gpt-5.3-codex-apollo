package notifier

import (
	"fmt"
	"io"
	"os/exec"
	"runtime"

	"github.com/walter/apollo/internal/models"
)

type Notifier struct {
	UseDesktop     bool
	UseTerminal    bool
	FallbackWriter io.Writer
}

func New(useDesktop, fallbackTerminal bool) *Notifier {
	return &Notifier{UseDesktop: useDesktop, UseTerminal: fallbackTerminal}
}

func (n *Notifier) Notify(c models.Commit) error {
	if n.UseDesktop {
		if err := n.desktopNotify(c); err == nil {
			return nil
		}
	}
	if n.UseTerminal && n.FallbackWriter != nil {
		return n.terminalNotify(c)
	}
	return nil
}

func (n *Notifier) desktopNotify(c models.Commit) error {
	title := "Apollo"
	body := fmt.Sprintf("A commit might need a review.\n%s - %s", c.Subject, c.Author)
	switch runtime.GOOS {
	case "linux":
		return exec.Command("notify-send", title, body).Run()
	case "darwin":
		return exec.Command("osascript", "-e", fmt.Sprintf("display notification %q with title %q", body, title)).Run()
	default:
		return fmt.Errorf("desktop notify not supported on %s", runtime.GOOS)
	}
}

func (n *Notifier) terminalNotify(c models.Commit) error {
	msg := fmt.Sprintf("[apollo] A commit might need a review: %s — %s\n", c.Subject, c.Author)
	_, err := n.FallbackWriter.Write([]byte(msg))
	return err
}
