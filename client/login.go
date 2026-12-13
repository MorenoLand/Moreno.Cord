package client

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"time"
)

type Ticket struct {
	Ticket   string  `json:"ticket"`
	Instance string  `json:"login_instance_id"`
	TOTP     bool    `json:"totp"`
	SMS      bool    `json:"sms"`
	Backup   bool    `json:"backup"`
	WebAuthn *string `json:"webauthn"`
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

const chromeAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/" + chromeVersion + ".0.0.0 Safari/537.36"

var launchID, heartbeatID, launchSignature = uuid(), uuid(), uuid()

func uuid() string {
	b := make([]byte, 16)
	rand.Read(b)
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func superProps() map[string]any {
	return map[string]any{
		"os": "Windows", "browser": "Chrome", "device": "", "system_locale": "en-US", "has_client_mods": false, "browser_user_agent": chromeAgent, "browser_version": chromeVersion + ".0.0.0",
		"os_version": "10", "referrer": "", "referring_domain": "", "referrer_current": "", "referring_domain_current": "", "release_channel": "stable", "client_build_number": buildNumber,
		"client_launch_id": launchID, "client_app_state": "focused", "client_heartbeat_session_id": heartbeatID, "launch_signature": launchSignature,
	}
}

func plainProperties() string {
	props, _ := json.Marshal(superProps())
	return base64.StdEncoding.EncodeToString(props)
}

func authenticate(ctx context.Context, path string, body any, solve Solver) (out signedIn, err error) {
	plain := strings.Contains(path, "auth/login") || strings.Contains(path, "auth/mfa") || strings.Contains(path, "auth/forgot")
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
		if plain {
			req.Header.Set("Referer", origin+"/channels/@me")
			req.Header.Set("Accept", "*/*")
			req.Header.Set("Accept-Language", "en-US,en;q=0.9")
			req.Header.Set("Sec-Fetch-Dest", "empty")
			req.Header.Set("Sec-Fetch-Mode", "cors")
			req.Header.Set("Sec-Fetch-Site", "same-origin")
			req.Header.Set("Sec-Ch-Ua", `"Not_A Brand";v="8", "Chromium";v="`+chromeVersion+`", "Google Chrome";v="`+chromeVersion+`"`)
			req.Header.Set("Sec-Ch-Ua-Mobile", "?0")
			req.Header.Set("Sec-Ch-Ua-Platform", `"Windows"`)
			req.Header.Set("X-Debug-Options", "bugReporterEnabled")
			req.Header.Set("X-Super-Properties", plainProperties())
		}
		if experiments.Fingerprint != "" {
			req.Header.Set("X-Fingerprint", experiments.Fingerprint)
		}
		client := &http.Client{Timeout: 30 * time.Second, Jar: authJar}
		if plain {
			client.Jar, client.Transport = nil, chromeTransport()
			req.Header.Set("User-Agent", chromeAgent)
		}
		res, err := client.Do(req)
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
	if plain {
	} else if remembered != "" && strings.Contains(path, "mfa") {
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

func ForgotPassword(ctx context.Context, login string, solve Solver) error {
	_, err := authenticate(ctx, "auth/forgot", map[string]any{"login": login}, solve)
	if err != nil && strings.HasPrefix(err.Error(), "204") {
		return nil
	}
	return err
}

func Login(ctx context.Context, login, password string, solve Solver) (token string, mfa Ticket, err error) {
	out, err := authenticate(ctx, "auth/login", map[string]any{"login": login, "password": password, "undelete": false}, solve)
	return out.Token, out.Ticket, err
}

func Methods(t Ticket) string {
	var list []string
	for _, m := range []struct {
		on   bool
		name string
	}{{t.TOTP, "authenticator app"}, {t.SMS, "text message"}, {t.Backup, "backup code"}, {t.WebAuthn != nil, "security key"}} {
		if m.on {
			list = append(list, m.name)
		}
	}
	return strings.Join(list, ", ")
}

func SendSMS(ctx context.Context, mfa Ticket, solve Solver) error {
	_, err := authenticate(ctx, "auth/mfa/sms/send", map[string]any{"ticket": mfa.Ticket}, solve)
	return err
}

func LoginCode(ctx context.Context, mfa Ticket, code string, solve Solver) (string, error) {
	method := "totp"
	if !mfa.TOTP && mfa.SMS {
		method = "sms"
	}
	out, err := authenticate(ctx, "auth/mfa/"+method, map[string]any{"code": code, "ticket": mfa.Ticket}, solve)
	return out.Token, err
}
