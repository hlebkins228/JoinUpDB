//go:build e2e

package e2e_test

import (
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
	conn    *client.Client
	lastUID uint32
}

func (m *mailbox) close() {
	if m.conn != nil {
		m.conn.Logout()
	}
}

func (m *mailbox) connect() error {
	addr := net.JoinHostPort(os.Getenv("IMAP_HOST"), os.Getenv("IMAP_PORT"))
	conn, err := client.DialWithDialerTLS(&net.Dialer{Timeout: 10 * time.Second}, addr, nil)
	if err != nil {
		return err
	}
	m.conn = conn
	conn.Timeout = 10 * time.Second
	if err := conn.Login(os.Getenv("IMAP_USERNAME"), os.Getenv("IMAP_PASSWORD")); err != nil {
		return err
	}
	_, err = conn.Select("INBOX", true)
	return err
}

var emailCode = regexp.MustCompile(`: ([0-9]{6})\r?\n`)

func (m *mailbox) readCode(recipient string) (string, error) {
	if m.conn == nil {
		if err := m.connect(); err != nil {
			return "", err
		}
	}
	filter := imap.NewSearchCriteria()
	filter.Header.Set("To", recipient)
	filter.Header.Set("Subject", "JoinUp verification code")
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		ids, err := m.conn.UidSearch(filter)
		if err != nil {
			return "", err
		}
		if len(ids) == 0 || ids[len(ids)-1] <= m.lastUID {
			time.Sleep(time.Second)
			continue
		}
		m.lastUID = ids[len(ids)-1]
		set := new(imap.SeqSet)
		set.AddNum(m.lastUID)
		section := &imap.BodySectionName{Peek: true}
		messages := make(chan *imap.Message, 1)
		if err := m.conn.UidFetch(set, []imap.FetchItem{section.FetchItem()}, messages); err != nil {
			return "", err
		}
		msg := <-messages
		if msg == nil || msg.GetBody(section) == nil {
			return "", fmt.Errorf("IMAP: missing message body")
		}
		body, err := io.ReadAll(msg.GetBody(section))
		if err != nil {
			return "", err
		}
		match := emailCode.FindSubmatch(body)
		if match == nil {
			return "", fmt.Errorf("IMAP: missing verification code")
		}
		return string(match[1]), nil
	}
	return "", fmt.Errorf("IMAP: timed out waiting for a new JoinUp message")
}
