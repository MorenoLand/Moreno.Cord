package client

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/diamondburned/arikawa/v3/utils/httputil"
)

type challenge struct {
	Sitekey string `json:"captcha_sitekey"`
	Rqdata  string `json:"captcha_rqdata"`
	Rqtoken string `json:"captcha_rqtoken"`
	Session string `json:"captcha_session_id"`
}

func (ch challenge) answer(headers http.Header, solve Solver) error {
	token, err := solve(ch.Sitekey, ch.Rqdata)
	if err != nil {
		return err
	}
	headers.Set("X-Captcha-Key", token)
	if ch.Rqtoken != "" {
		headers.Set("X-Captcha-Rqtoken", ch.Rqtoken)
	}
	if ch.Session != "" {
		headers.Set("X-Captcha-Session-Id", ch.Session)
	}
	return nil
}

func (c *Client) solving(method, url string, solve Solver) error {
	headers := http.Header{}
	for tries := 0; ; tries++ {
		err := c.FastRequest(method, url, httputil.WithJSONBody(map[string]any{}), httputil.WithHeaders(headers))
		var failed *httputil.HTTPError
		var ch challenge
		if tries == 3 || !errors.As(err, &failed) || json.Unmarshal(failed.Body, &ch) != nil || ch.Sitekey == "" {
			return err
		}
		if err := ch.answer(headers, solve); err != nil {
			return err
		}
	}
}
