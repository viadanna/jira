package test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/coryb/oreo"
	jiraAPI "github.com/go-jira/jira"
)

func TestSearchDeploymentEndpoint(t *testing.T) {
	tests := []struct {
		name           string
		deploymentType string
		useDeployment  bool
		wantPath       string
	}{
		{name: "server", deploymentType: "server", useDeployment: true, wantPath: "/rest/api/2/search"},
		{name: "data center", deploymentType: "Data Center", useDeployment: true, wantPath: "/rest/api/2/search"},
		{name: "cloud", deploymentType: "cloud", useDeployment: true, wantPath: "/rest/api/3/search/jql"},
		{name: "unspecified", wantPath: "/rest/api/3/search/jql"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != tt.wantPath {
					t.Errorf("request path = %q, want %q", r.URL.Path, tt.wantPath)
				}
				fmt.Fprint(w, `{"issues":[],"total":0}`)
			}))
			defer server.Close()

			opts := []jiraAPI.SearchOpt{}
			if tt.useDeployment {
				opts = append(opts, jiraAPI.WithDeploymentType(tt.deploymentType))
			}
			_, err := jiraAPI.Search(oreo.New().WithRetries(0), server.URL, &jiraAPI.SearchOptions{}, opts...)
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
