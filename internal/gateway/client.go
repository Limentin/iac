// Package gateway talks to the config API of a gateway.
package gateway

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	timeout       = 60 * time.Second
	largestAnswer = 64 << 20
	// Every gateway answers there, whatever is in its config.
	whoAmI = "/me"
)

// ErrMissing means that the config has no such part.
var ErrMissing = errors.New("the config has no such part")

// ErrThere means that the part to be made exists already.
var ErrThere = errors.New("it is in the config already")

// Options say where the config API is, and who asks.
type Options struct {
	// `https://gateway.example.com/api`, or `unix:/run/limentin/admin.sock`.
	Address string
	Key     string
	// Certificates of a private authority, as PEM.
	Authority []byte
	// Writes the config into the file of the gateway after each change.
	Save bool
}

// Client asks one gateway, or the cluster that it belongs to.
type Client struct {
	base string
	key  string
	save bool
	http *http.Client
	// One change after the other: each is a config of its own.
	changes sync.Mutex
}

// Applied is what the gateway says after a change.
type Applied struct {
	Version int64 `json:"version"`
	// What only a restart can change.
	Notes []string `json:"notes"`
}

// New makes a client, without asking anything yet.
func New(options Options) (*Client, error) {
	transport := &http.Transport{Proxy: http.ProxyFromEnvironment, ForceAttemptHTTP2: true}
	client := &Client{
		base: strings.TrimSuffix(options.Address, "/"),
		key:  options.Key,
		save: options.Save,
		http: &http.Client{
			Transport: transport,
			Timeout:   timeout,
			// The key would go along to wherever this leads.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
	if path, ok := strings.CutPrefix(options.Address, "unix:"); ok {
		client.base = "http://gateway"
		// A proxy would be asked through the socket, for a host that doesn't exist.
		transport.Proxy = nil
		transport.DialContext = func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "unix", path)
		}
		return client, nil
	}
	address, err := url.Parse(options.Address)
	if err != nil {
		return nil, err
	}
	if address.Scheme != "https" && address.Scheme != "http" || address.Host == "" {
		return nil, fmt.Errorf("%q is neither https://… nor unix:/…", options.Address)
	}
	if address.Scheme == "http" && options.Key != "" && !isHere(address.Hostname()) {
		return nil, errors.New("over http://, everybody on the way could read the key: use https://")
	}
	if len(options.Authority) > 0 {
		roots := x509.NewCertPool()
		if !roots.AppendCertsFromPEM(options.Authority) {
			return nil, errors.New("there is no certificate in the file of the authority")
		}
		transport.TLSClientConfig = &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}
	}
	return client, nil
}

func isHere(host string) bool {
	address, err := netip.ParseAddr(host)
	return host == "localhost" || err == nil && address.IsLoopback()
}

func path(setting, entry string) string {
	if entry == "" {
		return "/config/" + url.PathEscape(setting)
	}
	return "/config/" + url.PathEscape(setting) + "/" + url.PathEscape(entry)
}

// Read gives a part of the config, or ErrMissing. An entry without a name is the whole setting.
func (c *Client) Read(ctx context.Context, setting, entry string) (any, error) {
	var value any
	err := c.ask(ctx, http.MethodGet, path(setting, entry), nil, &value, nil)
	return value, err
}

// Create writes a new part, or says ErrThere.
func (c *Client) Create(ctx context.Context, setting, entry string, value any) (Applied, error) {
	onlyNew := http.Header{"If-None-Match": {"*"}}
	applied, err := c.change(ctx, http.MethodPut, path(setting, entry), value, onlyNew)
	if err == nil {
		return applied, nil
	}
	if _, missing := c.Read(ctx, setting, entry); missing == nil {
		return applied, ErrThere
	}
	return applied, err
}

// Update writes a part, whatever was there.
func (c *Client) Update(ctx context.Context, setting, entry string, value any) (Applied, error) {
	return c.change(ctx, http.MethodPut, path(setting, entry), value, nil)
}

// Delete removes a part. It is fine if there is none.
func (c *Client) Delete(ctx context.Context, setting, entry string) (Applied, error) {
	applied, err := c.change(ctx, http.MethodDelete, path(setting, entry), nil, nil)
	if err == nil {
		return applied, nil
	}
	if _, missing := c.Read(ctx, setting, entry); errors.Is(missing, ErrMissing) {
		return Applied{}, nil
	}
	return applied, err
}

// Status gives the state of everything into `answer`.
func (c *Client) Status(ctx context.Context, answer any) error {
	return c.ask(ctx, http.MethodGet, "/status", nil, answer, nil)
}

// Program is the version of the gateway.
func (c *Client) Program(ctx context.Context) (string, error) {
	var me struct {
		Program string `json:"program"`
	}
	err := c.ask(ctx, http.MethodGet, whoAmI, nil, &me, nil)
	return me.Program, err
}

func (c *Client) change(
	ctx context.Context, method, path string, value any, headers http.Header,
) (Applied, error) {
	c.changes.Lock()
	defer c.changes.Unlock()
	var applied Applied
	if err := c.ask(ctx, method, path, value, &applied, headers); err != nil || !c.save {
		return applied, err
	}
	if err := c.ask(ctx, http.MethodPost, "/config/save", nil, nil, nil); err != nil {
		note := fmt.Sprintf("The change counts, but the gateway couldn't write its file: %s. "+
			"A restart would bring back the old config.", err)
		applied.Notes = append(applied.Notes, note)
	}
	return applied, nil
}

func (c *Client) ask(
	ctx context.Context, method, path string, value, answer any, headers http.Header,
) error {
	var body io.Reader
	if value != nil {
		text, err := json.Marshal(value)
		if err != nil {
			return err
		}
		body = bytes.NewReader(text)
	}
	request, err := http.NewRequestWithContext(ctx, method, c.base+path, body)
	if err != nil {
		return err
	}
	for name, values := range headers {
		request.Header[name] = values
	}
	if c.key != "" {
		request.Header.Set("X-API-Key", c.key)
	}
	response, err := c.http.Do(request)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	text, err := io.ReadAll(io.LimitReader(response.Body, largestAnswer))
	if err != nil {
		return err
	}
	if response.StatusCode == http.StatusNotFound && method == http.MethodGet {
		return c.missing(ctx, path)
	}
	if response.StatusCode != http.StatusOK {
		return refusal(response.StatusCode, text)
	}
	if answer == nil {
		return nil
	}
	decoder := json.NewDecoder(bytes.NewReader(text))
	decoder.UseNumber()
	if err := decoder.Decode(answer); err != nil {
		return fmt.Errorf("this isn't the config API of a gateway: %w", err)
	}
	return nil
}

// missing says what it means that nothing is at a path. Terraform forgets what is missing, so an
// address that leads somewhere else must not look like a config without this part.
func (c *Client) missing(ctx context.Context, path string) error {
	if path != whoAmI {
		program, err := c.Program(ctx)
		if err != nil {
			return err
		}
		if program != "" {
			return ErrMissing
		}
	}
	return errors.New("this isn't the config API of a gateway: there is nothing at " + whoAmI)
}

func refusal(status int, text []byte) error {
	var said struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(text, &said) == nil && said.Error != "" {
		return errors.New(strings.TrimSpace(said.Error))
	}
	switch status {
	case http.StatusUnauthorized:
		return errors.New("the gateway wants another key")
	case http.StatusForbidden:
		return errors.New("this key has no right to do that")
	default:
		return fmt.Errorf("the gateway answered %d %s", status, http.StatusText(status))
	}
}
