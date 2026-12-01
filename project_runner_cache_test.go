package gitlab

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProjectsService_ClearRunnerCache(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		status   int
		response string
		wantErr  string
	}{
		{"success", http.StatusOK, `{"data":{"runnerCacheClear":{"errors":[]}}}`, ""},
		{"GraphQL errors", http.StatusOK, `{"errors":[{"message":"Not authorized"}]}`, "Not authorized"},
		{"mutation errors", http.StatusOK, `{"data":{"runnerCacheClear":{"errors":["Not permitted"]}}}`, "Not permitted"},
		{"missing mutation", http.StatusOK, `{"data":{}}`, "did not include the mutation result"},
		{"null mutation", http.StatusOK, `{"data":{"runnerCacheClear":null}}`, "did not include the mutation result"},
		{"HTTP failure", http.StatusForbidden, `{"message":"Forbidden"}`, "403"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// GIVEN a GraphQL endpoint with a cache-clear response.
			mux, client := setup(t)
			mux.HandleFunc(GraphQLAPIEndpoint, func(w http.ResponseWriter, r *http.Request) {
				testMethod(t, r, http.MethodPost)
				var request GraphQLQuery
				assert.NoError(t, json.NewDecoder(r.Body).Decode(&request))
				assert.Contains(t, request.Query, "runnerCacheClear(input: $input)")
				wantVariables := map[string]any{"input": map[string]any{"projectId": "gid://gitlab/Project/123"}}
				assert.Equal(t, wantVariables, request.Variables)
				assert.Equal(t, "forwarded", r.Header.Get("X-Test-Option"))
				w.WriteHeader(tt.status)
				fmt.Fprint(w, tt.response)
			})

			// WHEN clearing the project's runner cache.
			resp, err := client.Projects.ClearRunnerCache(
				123, WithContext(t.Context()), WithHeader("X-Test-Option", "forwarded"),
			)

			// THEN the caller receives the HTTP response and any reported error.
			require.NotNil(t, resp)
			assert.Equal(t, tt.status, resp.StatusCode)
			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
		})
	}
}
