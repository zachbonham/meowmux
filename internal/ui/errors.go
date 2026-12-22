package ui

import (
	"context"
	"errors"
	"io"
	"net"
	"syscall"

	"github.com/zachbonham/meowmux/internal/player"
	"github.com/zachbonham/meowmux/internal/source"
)

// describe explains an error in terms of what the user can do about it.
func describe(err error) string {
	var netErr net.Error
	var opErr *net.OpError
	var dnsErr *net.DNSError
	switch {
	case errors.Is(err, source.ErrRateLimited):
		return "The music service's request limit has been reached. Wait a while before trying again."
	case errors.Is(err, source.ErrUnauthorized):
		return "The music service did not accept meowmux's credentials. Check the Jamendo client ID or Audius API key in the environment or config file, then start meowmux again."
	case errors.Is(err, player.ErrStalled), errors.Is(err, context.DeadlineExceeded),
		errors.As(err, &netErr) && netErr.Timeout():
		return "The server took too long to respond."
	case errors.Is(err, io.ErrUnexpectedEOF), errors.Is(err, syscall.ECONNRESET):
		return "The connection was lost."
	case errors.As(err, &dnsErr), errors.As(err, &opErr):
		return "Can't reach the music service. Check your internet connection."
	}
	return "Error: " + err.Error()
}
