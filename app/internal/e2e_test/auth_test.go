//go:build e2e

package e2e_test

import (
	"bytes"
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/cucumber/godog"
)

//go:embed auth.feature
var authFeature []byte

type authScenario struct {
	client                       *http.Client
	login, password, next, email string
	token, challenge, code       string
	id                           int
	mailbox                      *mailbox
}

type authReply struct {
	ID        int    `json:"id"`
	Token     string `json:"token"`
	Challenge string `json:"challenge"`
	Login     string `json:"login"`
}

func (s *authScenario) request(method, path string, body map[string]any, status int) (authReply, error) {
	var result authReply
	data, err := json.Marshal(body)
	if err != nil {
		return result, err
	}
	url := strings.TrimRight(os.Getenv("BACKEND_URL"), "/") + "/api/v2" + path
	req, err := http.NewRequest(method, url, bytes.NewReader(data))
	if err != nil {
		return result, err
	}
	req.Header.Set("Content-Type", "application/json")
	if s.token != "" {
		req.Header.Set("Authorization", "Bearer "+s.token)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return result, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != status {
		return result, fmt.Errorf("%s %s: expected %d, got %d", method, path, status, resp.StatusCode)
	}
	if status != 204 {
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			return result, err
		}
	}
	if (status == 202 || status >= 400) && (result.Token != "" || resp.Header.Get("Authorization") != "") {
		return result, fmt.Errorf("%s: unexpected token", path)
	}
	if status == 202 && result.Challenge == "" {
		return result, fmt.Errorf("%s: missing challenge", path)
	}
	return result, nil
}

func (s *authScenario) signIn(password string, status int) error {
	s.token = ""
	res, err := s.request("POST", "/token", map[string]any{"login": s.login, "password": password}, status)
	if err != nil {
		return err
	}
	s.token = res.Token
	if status == 202 {
		s.challenge = res.Challenge
	}
	return nil
}

func (s *authScenario) register() error {
	s.login = "e2e" + strings.ToLower(rand.Text())
	s.password, s.next = rand.Text(), rand.Text()
	s.email = s.login + "@example.com"
	res, err := s.request("POST", "/user", map[string]any{"login": s.login, "password": s.password, "name": "Auth User", "age": 25, "city": "Moscow"}, 201)
	if err != nil {
		return err
	}
	s.id = res.ID
	return s.signIn(s.password, 200)
}

func (s *authScenario) change(current string, status int) error {
	_, err := s.request("PUT", "/user/me/password", map[string]any{"current_password": current, "new_password": s.next}, status)
	return err
}

func (s *authScenario) profile() error {
	if s.token == "" {
		return fmt.Errorf("missing token")
	}
	res, err := s.request("GET", fmt.Sprintf("/user/%d", s.id), nil, 200)
	if err != nil {
		return err
	}
	if res.Login != s.login {
		return fmt.Errorf("unexpected profile")
	}
	return nil
}

func (s *authScenario) enable() error {
	const path = "/user/me/two-factor"
	res, err := s.request("POST", path, map[string]any{"email": s.email}, 202)
	if err != nil {
		return err
	}
	code, err := s.mailbox.readCode(s.email)
	if err != nil {
		return err
	}
	_, err = s.request("POST", path, map[string]any{"challenge": res.Challenge, "code": code}, 204)
	return err
}

func (s *authScenario) verify(code string, status int) error {
	res, err := s.request("POST", "/token/verify", map[string]any{"challenge": s.challenge, "code": code}, status)
	if err == nil && status == 200 {
		s.token = res.Token
	}
	return err
}

func (s *authScenario) wrongCodes() error {
	wrong := "000000"
	if s.code == wrong {
		wrong = "000001"
	}
	for i := 0; i < 4; i++ {
		if err := s.verify(wrong, 422); err != nil {
			return err
		}
	}
	return s.verify(wrong, 429)
}

func TestAuthentication(t *testing.T) {
	client := &http.Client{Timeout: 20 * time.Second}
	defer client.CloseIdleConnections()
	opts := &godog.Options{Format: "pretty", Strict: true, TestingT: t, FeatureContents: []godog.Feature{{Name: "auth.feature", Contents: authFeature}}}
	var box *mailbox
	if os.Getenv("IMAP_USERNAME") == "" && os.Getenv("IMAP_PASSWORD") == "" {
		t.Log("IMAP credentials missing: excluding @email scenario")
		opts.Tags = "~@email"
	} else {
		box = &mailbox{}
		defer box.close()
	}
	suite := godog.TestSuite{Name: "authentication", Options: opts, ScenarioInitializer: func(ctx *godog.ScenarioContext) {
		s := &authScenario{client: client, mailbox: box}
		ctx.Step("^пользователь зарегистрирован и вошёл$", s.register)
		ctx.Step("^смена с неверным текущим паролем отклонена$", func() error { return s.change(rand.Text(), 422) })
		ctx.Step("^пользователь меняет пароль$", func() error { return s.change(s.password, 204) })
		ctx.Step("^старый пароль больше не подходит$", func() error { return s.signIn(s.password, 401) })
		ctx.Step("^новый пароль открывает доступ к профилю$", func() error {
			if err := s.signIn(s.next, 200); err != nil {
				return err
			}
			return s.profile()
		})
		ctx.Step("^пользователь подключил второй фактор кодом из письма$", s.enable)
		ctx.Step("^новый пароль требует код из письма$", func() error {
			if err := s.signIn(s.next, 202); err != nil {
				return err
			}
			var err error
			s.code, err = s.mailbox.readCode(s.email)
			return err
		})
		ctx.Step("^пользователь пять раз вводит неверный код$", s.wrongCodes)
		ctx.Step("^верный код и запрос нового кода заблокированы$", func() error {
			if err := s.verify(s.code, 429); err != nil {
				return err
			}
			return s.signIn(s.next, 429)
		})
		ctx.Step("^блокировка истекает$", func() error { time.Sleep(6 * time.Second); return nil })
		ctx.Step("^код из нового письма открывает доступ к профилю только один раз$", func() error {
			if err := s.verify(s.code, 200); err != nil {
				return err
			}
			if err := s.profile(); err != nil {
				return err
			}
			s.token = ""
			return s.verify(s.code, 422)
		})
	}}
	if suite.Run() != 0 {
		t.Fatal("authentication scenarios failed")
	}
}
