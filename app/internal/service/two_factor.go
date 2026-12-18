package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"net/mail"
	"net/smtp"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	ErrCode     = errors.New("неверный или просроченный код")
	ErrLimit    = errors.New("попытки исчерпаны, запросите новый код после временной блокировки")
	ErrCooldown = errors.New("повторите запрос через минуту")
	ErrEmail    = errors.New("проверьте адрес почты и настройки двухфакторной авторизации")
	ErrDelivery = errors.New("не удалось отправить письмо")
)

type AuthResult struct {
	Token     string `json:"token,omitempty"`
	Challenge string `json:"challenge,omitempty"`
}

type codeKey struct {
	userID   int
	settings bool
}

type emailCode struct {
	challenge, email, code string
	sent                   time.Time
	expires                time.Time
	attempts               int
}

type emailCodes struct {
	lockDuration time.Duration
	mu           sync.Mutex
	pending      map[codeKey]*emailCode
}

const codeLifetime = 5 * time.Minute

func (s *UserService) RequestTwoFactor(ctx context.Context, id int, email string) (AuthResult, error) {
	user, err := s.userRepo.GetUser(ctx, id)
	if err != nil {
		return AuthResult{}, err
	}
	if user.TwoFactorEmail != "" {
		if email != "" {
			return AuthResult{}, ErrEmail
		}
		email = user.TwoFactorEmail
	} else if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email {
		return AuthResult{}, ErrEmail
	}
	return s.codes.send(codeKey{id, true}, email)
}

func (c *emailCodes) send(key codeKey, email string) (AuthResult, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return AuthResult{}, err
	}
	entry := &emailCode{challenge: strconv.Itoa(key.userID) + "." + rand.Text(), email: email, code: fmt.Sprintf("%06d", n), sent: time.Now(), expires: time.Now().Add(codeLifetime), attempts: 5}
	c.mu.Lock()
	for k, v := range c.pending {
		if time.Now().After(v.expires) {
			delete(c.pending, k)
		}
	}
	if prev := c.pending[key]; prev != nil {
		if prev.attempts == 0 {
			c.mu.Unlock()
			return AuthResult{}, ErrLimit
		}
		if time.Since(prev.sent) < time.Minute {
			c.mu.Unlock()
			return AuthResult{}, ErrCooldown
		}
		entry.attempts = prev.attempts
	}
	c.pending[key] = entry
	c.mu.Unlock()

	if err := sendEmail(email, entry.code, key.settings); err != nil {
		c.mu.Lock()
		if c.pending[key] == entry {
			delete(c.pending, key)
		}
		c.mu.Unlock()
		return AuthResult{}, fmt.Errorf("%w: %v", ErrDelivery, err)
	}
	return AuthResult{Challenge: entry.challenge}, nil
}

func sendEmail(email, code string, settings bool) error {
	host, port, from := os.Getenv("SMTP_HOST"), os.Getenv("SMTP_PORT"), os.Getenv("SMTP_FROM")
	if host == "" || port == "" || from == "" {
		return errors.New("SMTP is not configured")
	}
	var auth smtp.Auth
	if username := os.Getenv("SMTP_USERNAME"); username != "" {
		auth = smtp.PlainAuth("", username, os.Getenv("SMTP_PASSWORD"), host)
	}
	purpose := "входа в JoinUp"
	if settings {
		purpose = "изменения настроек двухфакторной авторизации JoinUp"
	}
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: JoinUp verification code\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\nКод для %s: %s\r\nКод действует 5 минут.\r\n", from, email, purpose, code)
	return smtp.SendMail(host+":"+port, auth, from, []string{email}, []byte(msg))
}

func (c *emailCodes) consume(key codeKey, challenge, code string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry := c.pending[key]
	if entry == nil || entry.challenge != challenge || time.Now().After(entry.expires) {
		return "", ErrCode
	}
	if entry.attempts == 0 {
		return "", ErrLimit
	}
	if entry.code != code {
		entry.attempts--
		if entry.attempts == 0 {
			entry.expires = time.Now().Add(c.lockDuration)
			return "", ErrLimit
		}
		return "", ErrCode
	}
	delete(c.pending, key)
	return entry.email, nil
}

func (s *UserService) VerifyCode(ctx context.Context, id int, challenge, code string) (AuthResult, error) {
	prefix, _, _ := strings.Cut(challenge, ".")
	userID, err := strconv.Atoi(prefix)
	if err != nil || (id != 0 && id != userID) {
		return AuthResult{}, ErrCode
	}
	email, err := s.codes.consume(codeKey{userID, id != 0}, challenge, code)
	if err != nil {
		return AuthResult{}, err
	}
	user, err := s.userRepo.GetUser(ctx, userID)
	if err != nil {
		return AuthResult{}, err
	}
	if id != 0 {
		if user.TwoFactorEmail == email {
			email = ""
		}
		return AuthResult{}, s.userRepo.SetTwoFactorEmail(ctx, id, email)
	}
	if user.TwoFactorEmail != email {
		return AuthResult{}, ErrCode
	}
	token, err := s.jwtMgr.NewToken(user.ID, user.Role)
	return AuthResult{Token: token}, err
}
