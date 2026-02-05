package httpx

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/bspippi1337/stressless/internal/app/auth"
	"github.com/bspippi1337/stressless/internal/app/config"
	"github.com/bspippi1337/stressless/internal/app/explain"
	"github.com/bspippi1337/stressless/internal/app/parse"
	"github.com/bspippi1337/stressless/internal/ui"
)

type Mode int

const (
	ModeCall Mode = iota
	ModeFetch
)

func RunCall(argv []string, mode Mode, style ui.Style) int {
	intent, err := parse.Explicit(argv, parse.Mode(mode))
	if err != nil {
		style.Eprintln(style.Tag("fail"), err.Error())
		return 2
	}
	rc := RunIntent(intent, style)
	_ = explain.WriteLast(intent.Explain)
	return rc
}

func RunIntent(i *parse.Intent, style ui.Style) int {
	// resolve profile
	if i.Profile != "" {
		p, err := config.LoadProfile(i.Profile)
		if err != nil {
			style.Eprintln(style.Tag("fail"), "Error loading profile:", err.Error())
			return 1
		}
		if i.BaseURL == "" {
			i.BaseURL = p.BaseURL
		}
		if i.Timeout == 0 {
			i.Timeout = p.TimeoutDuration()
		}
		if i.Headers == nil {
			i.Headers = map[string]string{}
		}
		for k, v := range p.Headers {
			if _, exists := i.Headers[k]; !exists {
				i.Headers[k] = v
			}
		}
	}

	if i.BaseURL == "" {
		style.Eprintln(style.Tag("fail"), "Missing baseURL. Use -p <profile> or --base <url>.")
		return 2
	}

	fullURL, err := joinURL(i.BaseURL, i.Path, i.Query)
	if err != nil {
		style.Eprintln(style.Tag("fail"), "Bad URL:", err.Error())
		return 2
	}

	client := &http.Client{Timeout: i.Timeout}
	req, err := http.NewRequest(i.Method, fullURL, bodyReader(i))
	if err != nil {
		style.Eprintln(style.Tag("fail"), "Request error:", err.Error())
		return 1
	}

	for k, v := range i.Headers {
		req.Header.Set(k, v)
	}

	if i.Profile != "" {
		if tok, ok := auth.GetBearer(i.Profile); ok {
			req.Header.Set("Authorization", "Bearer "+tok)
		}
	}

	if i.JSONBody != "" && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}

	if i.Explain != nil {
		i.Explain.URL = fullURL
		i.Explain.Method = i.Method
		i.Explain.Profile = i.Profile
		i.Explain.Target = i.BaseURL
		i.Explain.Headers = safeHeaders(i.Headers)
		i.Explain.Timeout = i.Timeout.String()
	}

	sp := ui.NewSpinner(style, "calling "+i.Method+" "+i.Path)
	sp.Start()

	resp, err := client.Do(req)
	if err != nil {
		sp.StopFail("request failed")
		style.Eprintln(style.Tag("fail"), "HTTP error:", err.Error())
		if strings.Contains(strings.ToLower(err.Error()), "tls") {
			style.Eprintln(style.Tag("info"), "Hint: check system time + TLS.")
		}
		return 1
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	sp.StopOK(fmt.Sprintf("%d %s", resp.StatusCode, http.StatusText(resp.StatusCode)))

	if i.Explain != nil {
		i.Explain.Status = resp.StatusCode
		i.Explain.RespBytes = len(raw)
	}

	// output
	if i.OutPath != "" {
		if err := os.WriteFile(i.OutPath, raw, 0o644); err != nil {
			style.Eprintln(style.Tag("fail"), "Write error:", err.Error())
			return 1
		}
		fmt.Println(i.OutPath)
	} else if i.JSONOut {
		var anyv any
		if json.Unmarshal(raw, &anyv) == nil {
			b, _ := json.MarshalIndent(anyv, "", "  ")
			fmt.Println(string(b))
		} else {
			fmt.Println(string(raw))
		}
	} else {
		fmt.Println(string(raw))
	}

	if i.ExplainOn && i.Explain != nil {
		b, _ := json.MarshalIndent(i.Explain, "", "  ")
		style.Eprintln(string(b))
	}

	if resp.StatusCode == 401 && i.Profile != "" {
		style.Eprintln(style.Tag("warn"), "Auth missing/invalid. Try: stressless auth set", i.Profile, "bearer")
	}
	if resp.StatusCode == 429 {
		style.Eprintln(style.Tag("warn"), "Rate limited (429). Back off or use watch with longer interval.")
	}

	return 0
}

func bodyReader(i *parse.Intent) io.Reader {
	if i.JSONBody != "" {
		return bytes.NewBufferString(i.JSONBody)
	}
	if i.DataBody != "" {
		return bytes.NewBufferString(i.DataBody)
	}
	return nil
}

func joinURL(base, path string, query map[string]string) (string, error) {
	b, err := url.Parse(strings.TrimRight(base, "/"))
	if err != nil {
		return "", err
	}
	p := strings.TrimSpace(path)
	if p == "" {
		p = "/"
	}
	if !strings.HasPrefix(p, "/") && !strings.HasPrefix(p, "http") {
		p = "/" + p
	}
	if strings.HasPrefix(p, "http://") || strings.HasPrefix(p, "https://") {
		u, err := url.Parse(p)
		if err != nil {
			return "", err
		}
		q := u.Query()
		for k, v := range query {
			q.Set(k, v)
		}
		u.RawQuery = q.Encode()
		return u.String(), nil
	}

	b.Path = strings.TrimRight(b.Path, "/") + p
	q := b.Query()
	for k, v := range query {
		q.Set(k, v)
	}
	b.RawQuery = q.Encode()
	return b.String(), nil
}

func safeHeaders(h map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range h {
		if strings.EqualFold(k, "Authorization") {
			out[k] = "[redacted]"
			continue
		}
		out[k] = v
	}
	return out
}

var _ = time.Second
