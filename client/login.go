package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"time"
)

type Ticket struct {
	Ticket   string `json:"ticket"`
	Instance string `json:"login_instance_id"`
}

type signedIn struct {
	Ticket
	Token   string   `json:"token"`
	MFA     bool     `json:"mfa"`
	Message string   `json:"message"`
	Captcha []string `json:"captcha_key"`
	challenge
}

var (
	authJar, _ = cookiejar.New(nil)
	remembered string
)

func authenticate(ctx context.Context, path string, body any, solve Solver) (out signedIn, err error) {
	headers := http.Header{}
	var experiments struct {
		Fingerprint string `json:"fingerprint"`
	}
	call := func(method, path string, body []byte, into any) (string, error) {
		req, err := http.NewRequestWithContext(ctx, method, origin+"/api/v9/"+path, bytes.NewReader(body))
		if err != nil {
			return "", err
		}
		req.Header = browserHeaders()
		maps.Copy(req.Header, headers)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Referer", origin+"/login")
		if experiments.Fingerprint != "" {
			req.Header.Set("X-Fingerprint", experiments.Fingerprint)
		}
		res, err := (&http.Client{Timeout: 30 * time.Second, Jar: authJar}).Do(req)
		if err != nil {
			return "", err
		}
		defer res.Body.Close()
		data, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
		if err == nil {
			json.Unmarshal(data, into)
		}
		return res.Status, err
	}
	if remembered != "" && strings.Contains(path, "mfa") {
		experiments.Fingerprint = remembered
	} else if _, err = call(http.MethodGet, "experiments", nil, &experiments); err != nil {
		return out, err
	}
	if strings.Contains(path, "login") {
		remembered = experiments.Fingerprint
	}
	data, _ := json.Marshal(body)
	for tries := 0; ; tries++ {
		out = signedIn{}
		status, err := call(http.MethodPost, path, data, &out)
		switch {
		case err != nil || out.Token != "" || out.MFA:
			return out, err
		case len(out.Captcha) > 0 && out.Sitekey != "" && tries < 3:
			if err := out.answer(headers, solve); err != nil {
				return out, err
			}
		case len(out.Captcha) > 0:
			return out, ErrCaptcha
		case out.Message != "":
			return out, errors.New(out.Message)
		default:
			return out, errors.New(status)
		}
	}
}

func Login(ctx context.Context, login, password string, solve Solver) (token string, mfa Ticket, err error) {
	out, err := authenticate(ctx, "auth/login", map[string]any{"login": login, "password": password, "undelete": false}, solve)
	return out.Token, out.Ticket, err
}

func LoginCode(ctx context.Context, mfa Ticket, code string, solve Solver) (string, error) {
	out, err := authenticate(ctx, "auth/mfa/totp", map[string]any{"code": code, "ticket": mfa.Ticket, "login_instance_id": mfa.Instance}, solve)
	return out.Token, err
}
