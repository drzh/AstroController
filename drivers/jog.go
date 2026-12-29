package drivers

import (
	"astrocontroller/core/mount"
	"astrocontroller/drivers/celestron"
)

// The two version and zero checks reuse the exact Zero Check parser.
type JogLink struct{ ZeroProbe }

func (link JogLink) Jog(axis mount.Axis, positive bool, release <-chan struct{}, started func()) mount.JogResult {
	return celestron.JogOnce(link.Conn, axis, positive, release, started)
}
func (link JogLink) Close() { link.Conn.Close() }
