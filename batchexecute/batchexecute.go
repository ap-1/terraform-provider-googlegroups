// Package batchexecute calls the RPCs behind Google's web apps.
package batchexecute

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

type Session struct {
	client *http.Client
	base   string
	app    string
	at     string
	sid    string
	build  string
	reqid  int
}

var tokenRe = regexp.MustCompile(`"(SNlM0e|FdrFJe|cfb2h)":"([^"]*)"`)

func Open(ctx context.Context, client *http.Client, base, app, page string) (*Session, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+page, nil)
	if err != nil {
		return nil, fmt.Errorf("build page request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", page, err)
	}

	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", page, err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("load %s: status %d", page, resp.StatusCode)
	}

	s := &Session{client: client, base: base, app: app, reqid: 100000}

	for _, m := range tokenRe.FindAllSubmatch(body, -1) {
		switch string(m[1]) {
		case "SNlM0e":
			s.at = string(m[2])
		case "FdrFJe":
			s.sid = string(m[2])
		case "cfb2h":
			s.build = string(m[2])
		}
	}

	if s.at == "" || s.sid == "" || s.build == "" {
		return nil, fmt.Errorf("%s has no RPC tokens; the session may not be signed in", page)
	}

	return s, nil
}

type Error struct {
	RPC    string
	Status json.RawMessage
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s failed with status %s", e.RPC, e.Status)
}

func (s *Session) Call(ctx context.Context, rpc, sourcePath string, req any) (json.RawMessage, error) {
	args, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("encode %s arguments: %w", rpc, err)
	}

	freq, err := json.Marshal([]any{[]any{[]any{rpc, string(args), nil, "generic"}}})
	if err != nil {
		return nil, fmt.Errorf("encode %s request: %w", rpc, err)
	}

	s.reqid += 100000
	query := url.Values{
		"rpcids":      {rpc},
		"source-path": {sourcePath},
		"f.sid":       {s.sid},
		"bl":          {s.build},
		"hl":          {"en"},
		"_reqid":      {strconv.Itoa(s.reqid)},
		"rt":          {"c"},
	}
	form := url.Values{"f.req": {string(freq)}, "at": {s.at}}
	endpoint := s.base + "/_/" + s.app + "/data/batchexecute?" + query.Encode()

	hreq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()+"&"))
	if err != nil {
		return nil, fmt.Errorf("build %s request: %w", rpc, err)
	}

	hreq.Header.Set("Content-Type", "application/x-www-form-urlencoded;charset=utf-8")
	hreq.Header.Set("X-Same-Domain", "1")
	hreq.Header.Set("Origin", s.base)
	hreq.Header.Set("Referer", s.base+sourcePath)

	resp, err := s.client.Do(hreq)
	if err != nil {
		return nil, fmt.Errorf("send %s: %w", rpc, err)
	}

	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read %s response: %w", rpc, err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: status %d", rpc, resp.StatusCode)
	}

	return Parse(body, rpc)
}

var errNoResult = errors.New("no result")

func Parse(body []byte, rpc string) (json.RawMessage, error) {
	for line := range bytes.SplitSeq(body, []byte("\n")) {
		if !bytes.HasPrefix(line, []byte("[")) {
			continue
		}

		var entries []json.RawMessage
		if json.Unmarshal(line, &entries) != nil {
			continue
		}

		for _, raw := range entries {
			var entry []json.RawMessage
			if json.Unmarshal(raw, &entry) != nil || len(entry) < 3 {
				continue
			}

			var kind, id string

			_ = json.Unmarshal(entry[0], &kind)
			_ = json.Unmarshal(entry[1], &id)

			if kind != "wrb.fr" || id != rpc {
				continue
			}

			var result string
			if string(entry[2]) == "null" || json.Unmarshal(entry[2], &result) != nil {
				status := json.RawMessage("null")
				if len(entry) > 5 {
					status = entry[5]
				}

				return nil, &Error{RPC: rpc, Status: status}
			}

			return json.RawMessage(result), nil
		}
	}

	return nil, fmt.Errorf("%s: %w in response", rpc, errNoResult)
}
