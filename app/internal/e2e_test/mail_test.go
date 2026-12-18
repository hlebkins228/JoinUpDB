//go:build e2e

package e2e_test

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"regexp"
	"time"

	"github.com/emersion/go-imap"
	"github.com/emersion/go-imap/client"
)

type mailbox struct {
	lastUID uint32
}

var emailCode = regexp.MustCompile(`: ([0-9]{6})\r?\n`)

func (m *mailbox) readCode(recipient string) (string, error) {
	addr := net.JoinHostPort(os.Getenv("IMAP_HOST"), os.Getenv("IMAP_PORT"))
	dialer := &net.Dialer{Timeout: 15 * time.Second}
	for attempt := 1; ; attempt++ {
		conn, err := client.DialWithDialerTLS(dialer, addr, nil)
		var code string
		if err == nil {
			conn.Timeout = 20 * time.Second
			code, err = m.fetchCode(conn, recipient)
			select {
			case <-conn.LoggedOut():
				conn.Terminate()
			default:
				conn.Timeout = 2 * time.Second
				conn.Logout()
				return code, err
			}
		} else {
			var networkErr net.Error
			if !errors.As(err, &networkErr) {
				return "", fmt.Errorf("IMAP connect: %w", err)
			}
			err = fmt.Errorf("IMAP connect: %w", err)
		}
		if err == nil || attempt == 3 {
			return code, err
		}
		fmt.Fprintf(os.Stderr, "%v; reconnecting to IMAP (attempt %d/3)\n", err, attempt+1)
		time.Sleep(time.Second)
	}
}

func (m *mailbox) fetchCode(conn *client.Client, recipient string) (string, error) {
	if err := conn.Login(os.Getenv("IMAP_USERNAME"), os.Getenv("IMAP_PASSWORD")); err != nil {
		return "", fmt.Errorf("IMAP LOGIN: %w", err)
	}
	if _, err := conn.Select("INBOX", true); err != nil {
		return "", fmt.Errorf("IMAP EXAMINE INBOX: %w", err)
	}

	filter := imap.NewSearchCriteria()
	filter.Header.Set("To", recipient)
	filter.Header.Set("Subject", "JoinUp verification code")
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		ids, err := conn.UidSearch(filter)
		if err != nil {
			return "", fmt.Errorf("IMAP UID SEARCH: %w", err)
		}
		if len(ids) == 0 || ids[len(ids)-1] <= m.lastUID {
			time.Sleep(time.Second)
			continue
		}
		uid := ids[len(ids)-1]
		set := new(imap.SeqSet)
		set.AddNum(uid)
		section := &imap.BodySectionName{Peek: true}
		messages := make(chan *imap.Message, 1)
		if err := conn.UidFetch(set, []imap.FetchItem{section.FetchItem()}, messages); err != nil {
			return "", fmt.Errorf("IMAP UID FETCH: %w", err)
		}
		msg := <-messages
		if msg == nil || msg.GetBody(section) == nil {
			return "", fmt.Errorf("IMAP: missing message body")
		}
		body, err := io.ReadAll(msg.GetBody(section))
		if err != nil {
			return "", fmt.Errorf("IMAP read body: %w", err)
		}
		match := emailCode.FindSubmatch(body)
		if match == nil {
			return "", fmt.Errorf("IMAP: missing verification code")
		}
		m.lastUID = uid
		return string(match[1]), nil
	}
	return "", fmt.Errorf("IMAP: timed out waiting for a new JoinUp message")
}
