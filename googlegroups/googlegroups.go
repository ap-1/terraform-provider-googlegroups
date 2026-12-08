// Package googlegroups reads and changes Google Groups settings through the web app's API, as a group manager.
package googlegroups

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"sync"

	"github.com/ap-1/terraform-provider-googlegroups/googlegroups/batchexecute"
)

const (
	base = "https://groups.google.com"
	app  = "GroupsFrontendUi"

	readRPC = "Ryxkbe"
	saveRPC = "JmKwXc"
)

var ErrUnexpectedResponse = errors.New("unexpected response from Google Groups")

type Client struct {
	http *http.Client
	base string

	mu      sync.Mutex
	session *batchexecute.Session
}

// New takes an http.Client already signed in to Google.
func New(client *http.Client) *Client {
	return &Client{http: client, base: base}
}

func (c *Client) Settings(ctx context.Context, address string) (*Settings, error) {
	raw, err := c.call(ctx, address, readRPC, []any{address})
	if err != nil {
		return nil, err
	}

	return parse(address, raw)
}

// Update saves the fields changed since s was read, then rereads s.
func (c *Client) Update(ctx context.Context, s *Settings) error {
	changed := s.changed()
	if len(changed) == 0 {
		return nil
	}

	if _, err := c.call(ctx, s.Address, saveRPC, s.request()); err != nil {
		return err
	}

	after, err := c.Settings(ctx, s.Address)
	if err != nil {
		return err
	}

	var ignored []string

	for _, f := range changed {
		want := reflect.ValueOf(f.ptr(s)).Elem().Interface()
		got := reflect.ValueOf(f.ptr(after)).Elem().Interface()

		if !reflect.DeepEqual(want, got) {
			ignored = append(ignored, fmt.Sprintf("%s (wanted %v, got %v)", f.name, want, got))
		}
	}

	*s = *after

	if len(ignored) > 0 {
		return fmt.Errorf("google groups did not apply %s", strings.Join(ignored, ", "))
	}

	return nil
}

func (c *Client) call(ctx context.Context, address, rpc string, req any) (any, error) {
	page, err := settingsPage(address)
	if err != nil {
		return nil, err
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.session == nil {
		c.session, err = batchexecute.Open(ctx, c.http, c.base, app, page)
		if err != nil {
			return nil, fmt.Errorf("open groups session: %w", err)
		}
	}

	raw, err := c.session.Call(ctx, rpc, page, req)
	if err != nil {
		return nil, fmt.Errorf("call groups: %w", err)
	}

	v, err := decode(raw)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnexpectedResponse, err)
	}

	return v, nil
}

func settingsPage(address string) (string, error) {
	name, domain, ok := strings.Cut(address, "@")
	if !ok || name == "" || domain == "" {
		return "", fmt.Errorf("%q is not a group address", address)
	}

	return "/a/" + domain + "/g/" + name + "/settings", nil
}

func parse(address string, raw any) (*Settings, error) {
	_, permsOK := path(raw, perm()...).([]any)
	_, generalOK := path(raw, gen()...).([]any)
	id, _ := path(raw, info(8)...).(string)

	if field(raw, 1) != address || !permsOK || !generalOK || id == "" {
		return nil, fmt.Errorf("%w: settings of %s", ErrUnexpectedResponse, address)
	}

	s := &Settings{Address: address, raw: raw}

	for _, f := range layout() {
		v := path(raw, f.path...)
		if f.kind == permission {
			v = field(v, 1)
		}

		load(f.ptr(s), v, f.kind)
	}

	read := *s
	s.read = &read

	return s, nil
}

func load(dst, v any, k kind) {
	switch dst := dst.(type) {
	case *string:
		*dst, _ = v.(string)
	case *bool:
		if k == oneOrTwo {
			*dst = toInt(v) == 1
		} else {
			*dst = toBool(v)
		}
	default:
		reflect.ValueOf(dst).Elem().SetInt(int64(toInt(v)))
	}
}

func store(src any, k kind) any {
	switch src := src.(type) {
	case *string:
		return *src
	case *bool:
		if k != oneOrTwo {
			return *src
		}

		if *src {
			return number(1)
		}

		return number(2)
	default:
		return number(int(reflect.ValueOf(src).Elem().Int()))
	}
}

func (s *Settings) changed() []setting {
	var out []setting

	for _, f := range layout() {
		now := reflect.ValueOf(f.ptr(s)).Elem().Interface()
		then := reflect.ValueOf(f.ptr(s.read)).Elem().Interface()

		if !reflect.DeepEqual(now, then) {
			out = append(out, f)
		}
	}

	return out
}

func (s *Settings) request() []any {
	edited, _ := clone(s.raw).([]any)

	for _, f := range s.changed() {
		v := store(f.ptr(s), f.kind)

		if f.kind == permission {
			// Google recomputes the checked roles from the new level
			entry, _ := clone(path(s.raw, f.path...)).([]any)

			entry = setField(entry, 1, v)
			if len(entry) > 2 {
				entry = entry[:2]
			}

			v = entry
		}

		edited = setPath(edited, v, f.path...)
	}

	groupChanges := []any{}

	for _, n := range []int{1, 2, 4, 9} {
		before, after := path(s.raw, info(n)...), path(edited, info(n)...)
		if !reflect.DeepEqual(before, after) {
			groupChanges = setField(groupChanges, n, after)
		}
	}

	var general []any

	for _, n := range []int{1, 2, 3, 5} {
		general = setField(general, n, diff(path(s.raw, gen(n)...), path(edited, gen(n)...)))
	}

	msg := make([]any, 33)
	msg[31] = diff(path(s.raw, perm()...), path(edited, perm()...))
	msg[32] = general

	return []any{s.Address, groupChanges, msg, path(s.raw, info(8)...)}
}
