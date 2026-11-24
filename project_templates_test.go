package gitlab

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProjectTemplatesService_ListTemplates(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/templates/issues.templates", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testURL(t, r, r.Pattern)
		fmt.Fprintf(w, `
			[
				{
					"key": "epl-1.0",
					"name": "Eclipse Public License 1.0"
				  },
				  {
					"key": "lgpl-3.0",
					"name": "GNU Lesser General Public License v3.0"
				  }
			]
		`)
	})

	want := []*ProjectTemplate{
		{
			Key:  "epl-1.0",
			Name: "Eclipse Public License 1.0",
		},
		{
			Key:  "lgpl-3.0",
			Name: "GNU Lesser General Public License v3.0",
		},
	}

	ss, resp, err := client.ProjectTemplates.ListTemplates(1, "issues.templates", nil, nil)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Equal(t, want, ss)
}

func TestProjectTemplatesService_GetProjectTemplate(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/templates/issues.templates/test_issue.template", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testURL(t, r, r.Pattern)
		fmt.Fprintf(w, `
			{
			  "name": "test_issue.template",
			  "content": "## Test"
			}
		`)
	})

	want := &ProjectTemplate{
		Name:    "test_issue.template",
		Content: "## Test",
	}

	ss, resp, err := client.ProjectTemplates.GetProjectTemplate(1, "issues.templates", "test_issue.template", nil, nil)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Equal(t, want, ss)
}

func TestProjectTemplatesService_ListTemplates_TemplateType(t *testing.T) {
	t.Parallel()

	prefix := "/api/v4/projects/group%2Fproj/templates/"
	tests := []struct {
		name    string
		value   string
		wantURI string
		wantErr error
	}{
		{name: "plain name", value: "TOKEN", wantURI: prefix + "TOKEN"},
		{name: "dots inside the name", value: "apache-2.0..x", wantURI: prefix + "apache-2.0..x"},
		{name: "space keeps the project path encoded", value: "my key", wantURI: prefix + "my%20key"},
		{name: "double-dot", value: "..", wantErr: ErrInvalidPathSegment},
		{name: "dot", value: ".", wantErr: ErrInvalidPathSegment},
		{name: "encoded double-dot", value: "%2e%2e", wantErr: ErrInvalidPathSegment},
		{name: "double-dot segments", value: "../../users", wantErr: ErrInvalidPathSegment},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// GIVEN a server that records the URI of every request
			client, requestURIs := setupURIRecorder(t, "[]")

			// WHEN the value is the template type
			_, _, err := client.ProjectTemplates.ListTemplates("group/proj", tt.value, nil)

			// THEN it is sent as wanted, or rejected without a request
			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantURI, requestURIs())
		})
	}
}

func TestProjectTemplatesService_GetProjectTemplate_TemplateName(t *testing.T) {
	t.Parallel()

	prefix := "/api/v4/projects/group%2Fproj/templates/issues/"
	tests := []struct {
		name    string
		value   string
		wantURI string
		wantErr error
	}{
		{name: "plain name", value: "Bug", wantURI: prefix + "Bug"},
		{name: "space keeps the project path encoded", value: "Bug Report", wantURI: prefix + "Bug%20Report"},
		{name: "encoded value is kept", value: "Bug%20Report", wantURI: prefix + "Bug%20Report"},
		{name: "double-dot segments", value: "../../../users", wantErr: ErrInvalidPathSegment},
		{name: "encoded double-dot", value: "%2E%2E", wantErr: ErrInvalidPathSegment},
		{name: "dot", value: ".", wantErr: ErrInvalidPathSegment},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// GIVEN a server that records the URI of every request
			client, requestURIs := setupURIRecorder(t, "{}")

			// WHEN the value is the template name
			_, _, err := client.ProjectTemplates.GetProjectTemplate("group/proj", "issues", tt.value)

			// THEN it is sent as wanted, or rejected without a request
			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantURI, requestURIs())
		})
	}
}

func TestProjectTemplatesService_GetProjectTemplate_TemplateType(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		value   string
		wantURI string
		wantErr error
	}{
		{name: "plain type", value: "issues", wantURI: "/api/v4/projects/group%2Fproj/templates/issues/Bug"},
		{name: "double-dot", value: "..", wantErr: ErrInvalidPathSegment},
		{name: "encoded double-dot", value: "%2e%2e", wantErr: ErrInvalidPathSegment},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// GIVEN a server that records the URI of every request
			client, requestURIs := setupURIRecorder(t, "{}")

			// WHEN the value is the template type
			_, _, err := client.ProjectTemplates.GetProjectTemplate("group/proj", tt.value, "Bug")

			// THEN it is sent as wanted, or rejected without a request
			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantURI, requestURIs())
		})
	}
}
