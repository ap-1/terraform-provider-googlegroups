package provider

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func loadCookiesTxt(jar http.CookieJar, data []byte) error {
	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSuffix(line, "\r")

		httpOnly := false
		if rest, ok := strings.CutPrefix(line, "#HttpOnly_"); ok {
			line, httpOnly = rest, true
		} else if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		f := strings.Split(line, "\t")
		if len(f) != 7 {
			return fmt.Errorf("line %d has %d tab-separated fields, not 7", i+1, len(f))
		}

		expires, err := strconv.ParseInt(f[4], 10, 64)
		if err != nil {
			return fmt.Errorf("line %d: expiry: %w", i+1, err)
		}

		host := strings.TrimPrefix(f[0], ".")
		c := &http.Cookie{Name: f[5], Value: f[6], Path: f[2], Secure: f[3] == "TRUE", HttpOnly: httpOnly}
		if f[1] == "TRUE" {
			c.Domain = host
		}
		if expires > 0 {
			c.Expires = time.Unix(expires, 0)
		}

		jar.SetCookies(&url.URL{Scheme: "https", Host: host, Path: f[2]}, []*http.Cookie{c})
	}

	return nil
}
