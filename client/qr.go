package client

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const origin = "https://discord.com"

var ErrCaptcha = errors.New("Discord asked for a captcha")

type Solver func(sitekey, rqdata string) (string, error)

type remoteMessage struct {
	Op                string `json:"op"`
	HeartbeatInterval int    `json:"heartbeat_interval"`
	Nonce             string `json:"encrypted_nonce"`
	Fingerprint       string `json:"fingerprint"`
	User              string `json:"encrypted_user_payload"`
	Ticket            string `json:"ticket"`
}

func browserHeaders() http.Header {
	props, _ := json.Marshal(map[string]any{
		"os": "Windows", "browser": "Chrome", "device": "", "system_locale": "en-US", "browser_user_agent": userAgent, "browser_version": "140.0.0.0",
		"os_version": "10", "referrer": "", "referring_domain": "", "release_channel": "stable", "client_build_number": buildNumber,
	})
	return http.Header{"User-Agent": {userAgent}, "Origin": {origin}, "Accept-Language": {"en-US"}, "X-Discord-Locale": {"en-US"}, "X-Super-Properties": {base64.StdEncoding.EncodeToString(props)}}
}

func QRLogin(ctx context.Context, code func(string), scanned func(name, avatar string), solve Solver) (string, error) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return "", err
	}
	public, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		return "", err
	}
	decrypt := func(s string) ([]byte, error) {
		data, err := base64.StdEncoding.DecodeString(s)
		if err != nil {
			return nil, err
		}
		return rsa.DecryptOAEP(sha256.New(), nil, key, data, nil)
	}
	conn, _, err := websocket.DefaultDialer.DialContext(ctx, "wss://remote-auth-gateway.discord.gg/?v=2", http.Header{"User-Agent": {userAgent}, "Origin": {origin}})
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	context.AfterFunc(ctx, func() { conn.Close() })
	var mutex sync.Mutex
	send := func(v any) error {
		mutex.Lock()
		defer mutex.Unlock()
		return conn.WriteJSON(v)
	}
	var fingerprint string
	for {
		var m remoteMessage
		if err := conn.ReadJSON(&m); err != nil {
			return "", err
		}
		switch m.Op {
		case "hello":
			go func() {
				ticker := time.NewTicker(time.Duration(max(m.HeartbeatInterval, 1000)) * time.Millisecond)
				defer ticker.Stop()
				for {
					select {
					case <-ctx.Done():
						return
					case <-ticker.C:
						send(map[string]string{"op": "heartbeat"})
					}
				}
			}()
			err = send(map[string]string{"op": "init", "encoded_public_key": base64.StdEncoding.EncodeToString(public)})
		case "nonce_proof":
			var nonce []byte
			if nonce, err = decrypt(m.Nonce); err == nil {
				err = send(map[string]string{"op": "nonce_proof", "nonce": base64.RawURLEncoding.EncodeToString(nonce)})
			}
		case "pending_remote_init":
			fingerprint = m.Fingerprint
			code(origin + "/ra/" + fingerprint)
		case "pending_ticket":
			var user []byte
			if user, err = decrypt(m.User); err == nil {
				parts := strings.Split(string(user), ":")
				avatar := ""
				if len(parts) >= 4 && parts[2] != "" {
					avatar = "https://cdn.discordapp.com/avatars/" + parts[0] + "/" + parts[2] + ".png?size=160"
				}
				scanned(parts[len(parts)-1], avatar)
			}
		case "cancel":
			return "", errors.New("login cancelled on the phone")
		case "pending_login":
			encrypted, err := exchangeTicket(ctx, fingerprint, m.Ticket, solve)
			if err != nil {
				return "", err
			}
			token, err := decrypt(encrypted)
			return string(token), err
		}
		if err != nil {
			return "", err
		}
	}
}

func exchangeTicket(ctx context.Context, fingerprint, ticket string, solve Solver) (string, error) {
	body, _ := json.Marshal(map[string]string{"ticket": ticket})
	captcha := http.Header{}
	for range 3 {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, origin+"/api/v9/users/@me/remote-auth/login", bytes.NewReader(body))
		if err != nil {
			return "", err
		}
		req.Header = browserHeaders()
		maps.Copy(req.Header, captcha)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Referer", origin+"/login")
		req.Header.Set("X-Fingerprint", fingerprint)
		res, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
		if err != nil {
			return "", err
		}
		data, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
		res.Body.Close()
		var out struct {
			Token   string   `json:"encrypted_token"`
			Captcha []string `json:"captcha_key"`
			Service string   `json:"captcha_service"`
			Sitekey string   `json:"captcha_sitekey"`
			Data    string   `json:"captcha_rqdata"`
			Request string   `json:"captcha_rqtoken"`
			Session string   `json:"captcha_session_id"`
		}
		json.Unmarshal(data, &out)
		switch {
		case err != nil:
			return "", err
		case out.Token != "":
			return out.Token, nil
		case len(out.Captcha) == 0:
			return "", fmt.Errorf("login failed: %s", res.Status)
		case out.Service != "hcaptcha" || solve == nil:
			return "", ErrCaptcha
		}
		key, err := solve(out.Sitekey, out.Data)
		if err != nil {
			return "", err
		}
		captcha = http.Header{"X-Captcha-Key": {key}, "X-Captcha-Rqtoken": {out.Request}}
		if out.Session != "" {
			captcha.Set("X-Captcha-Session-Id", out.Session)
		}
	}
	return "", ErrCaptcha
}
