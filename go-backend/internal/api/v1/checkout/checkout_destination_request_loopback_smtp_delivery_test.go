package checkout

import (
	"net"
	"net/textproto"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type receivedCheckoutSupportEmail struct {
	recipient string
	message   string
}

// Accept one message over SMTP on loopback, without an external mailbox or relay.
func startCheckoutDestinationRequestTestMailbox(t *testing.T) (int, <-chan receivedCheckoutSupportEmail) {
	t.Helper()
	var listenConfig net.ListenConfig
	listener, err := listenConfig.Listen(t.Context(), "tcp4", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })
	delivered := make(chan receivedCheckoutSupportEmail, 1)
	go func() {
		defer close(delivered)
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
		smtp := textproto.NewConn(conn)
		if smtp.PrintfLine("220 localhost ready") != nil {
			return
		}
		var envelope receivedCheckoutSupportEmail
		for {
			line, err := smtp.ReadLine()
			if err != nil {
				return
			}
			command, _, _ := strings.Cut(line, " ")
			switch command {
			case "EHLO", "HELO", "MAIL":
				err = smtp.PrintfLine("250 OK")
			case "RCPT":
				envelope.recipient = strings.TrimPrefix(line, "RCPT TO:")
				err = smtp.PrintfLine("250 OK")
			case "DATA":
				if smtp.PrintfLine("354 send message") != nil {
					return
				}
				data, readErr := smtp.ReadDotBytes()
				if readErr != nil {
					return
				}
				envelope.message = string(data)
				delivered <- envelope
				err = smtp.PrintfLine("250 accepted")
			case "QUIT":
				_ = smtp.PrintfLine("221 closing")
				return
			default:
				err = smtp.PrintfLine("502 unsupported command")
			}
			if err != nil {
				return
			}
		}
	}()
	return listener.Addr().(*net.TCPAddr).Port, delivered
}
