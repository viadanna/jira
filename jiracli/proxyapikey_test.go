package jiracli

import (
	"bytes"
	"fmt"
	"io/ioutil"
	stdlog "log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coryb/figtree"
	"github.com/coryb/oreo"
	kingpin "gopkg.in/alecthomas/kingpin.v2"
)

func TestProxyAPIKeyConfig(t *testing.T) {
	for _, key := range []string{"test-proxy-key", ""} {
		t.Run(fmt.Sprintf("key=%t", key != ""), func(t *testing.T) {
			var endpointHeaders, externalHeaders []string
			external := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				externalHeaders = append(externalHeaders, r.Header.Get("X-Api-Key"))
				w.Header().Set("X-Ausername", "test")
			}))
			defer external.Close()
			endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				endpointHeaders = append(endpointHeaders, r.Header.Get("X-Api-Key"))
				w.Header().Set("X-Ausername", "test")
				switch r.URL.Path {
				case "/same":
					http.Redirect(w, r, "/final", http.StatusFound)
				case "/external":
					http.Redirect(w, r, external.URL, http.StatusFound)
				}
			}))
			defer endpoint.Close()

			dir, err := ioutil.TempDir("", "jira-proxy-key-test")
			if err != nil {
				t.Fatal(err)
			}
			defer os.RemoveAll(dir)
			configDir := filepath.Join(dir, ".jira.d")
			if err := os.Mkdir(configDir, 0700); err != nil {
				t.Fatal(err)
			}
			config := fmt.Sprintf("config:\n  stop: true\nendpoint: %s\n", endpoint.URL)
			if key != "" {
				config += "proxy_api_key: " + key + "\n"
			}
			if err := ioutil.WriteFile(filepath.Join(configDir, "config.yml"), []byte(config), 0600); err != nil {
				t.Fatal(err)
			}
			fig := figtree.NewFigTree(figtree.WithHome(dir), figtree.WithCwd(dir), figtree.WithConfigDir(".jira.d"))
			fig.WithIgnoreChangeSet()
			var trace bytes.Buffer

			previous := globalCommandRegistry
			defer func() { globalCommandRegistry = previous }()
			globalCommandRegistry = []CommandRegistry{{
				Command: "test",
				Entry: &CommandRegistryEntry{
					Help: "test",
					ExecuteFunc: func(client *oreo.Client, globals *GlobalOptions) error {
						for _, request := range []struct {
							client *oreo.Client
							method string
							url    string
						}{
							{client, "GET", endpoint.URL + "/same"},
							{client.WithoutCallbacks(), "POST", endpoint.URL + "/login"},
							{client, "GET", endpoint.URL + "/external"},
							{client, "GET", external.URL},
						} {
							req, err := http.NewRequest(request.method, request.url, nil)
							if err != nil {
								return err
							}
							resp, err := request.client.Do(req)
							if err != nil {
								return err
							}
							resp.Body.Close()
							if req.Header.Get("X-Api-Key") != "" {
								return fmt.Errorf("proxy key was added to the original request")
							}
						}
						return nil
					},
				},
			}}
			app := kingpin.New("jira", "")
			register(app, oreo.New().WithRetries(0).WithTrace(true).WithLogger(stdlog.New(&trace, "", 0)), fig)
			if _, err := app.Parse([]string{"test"}); err != nil {
				t.Fatal(err)
			}
			if key != "" && strings.Contains(trace.String(), key) {
				t.Error("proxy key appeared in request trace")
			}
			if len(endpointHeaders) != 4 {
				t.Fatalf("got %d endpoint requests, want 4", len(endpointHeaders))
			}
			for _, got := range endpointHeaders {
				if got != key {
					t.Errorf("endpoint X-Api-Key = %q, want %q", got, key)
				}
			}
			if len(externalHeaders) != 2 {
				t.Fatalf("got %d external requests, want 2", len(externalHeaders))
			}
			for _, got := range externalHeaders {
				if got != "" {
					t.Errorf("external request received X-Api-Key %q", got)
				}
			}
		})
	}
}
