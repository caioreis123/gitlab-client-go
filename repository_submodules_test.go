package gitlab

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRepositorySubmodulesService_UpdateSubmodule(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/13083/repository/submodules/app%2Fproject", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprintf(w, `
			{
			  "id": "6104942438c14ec7bd21c6cd5bd995272b3faff6",
			  "short_id": "6104942438c",
			  "title": "Update my submodule",
			  "author_name": "popdabubbles",
			  "author_email": "noty@gmail.com",
			  "committer_name": "Will",
			  "committer_email": "noty@gmail.com",
			  "message": "Update my submodule",
			  "parent_ids": [
			    "ae1d9fb46aa2b07ee9836d49862ec4e2c46fbbba"
			  ],
			  "trailers": {
			    "Signed-off-by": "Jane Doe <jane@example.com>"
			  },
			  "extended_trailers": {
			    "Signed-off-by": [
			      "John Doe <john@example.com>",
			      "Jane Doe <jane@example.com>"
			    ]
			  },
			  "web_url": "https://gitlab.example.com/group/project/-/commit/6104942438c14ec7bd21c6cd5bd995272b3faff6",
			  "status": "running",
			  "project_id": 13083,
			  "last_pipeline": {
			    "id": 8,
			    "iid": 3,
			    "project_id": 13083,
			    "status": "running",
			    "source": "push",
			    "ref": "main",
			    "sha": "6104942438c14ec7bd21c6cd5bd995272b3faff6",
			    "web_url": "https://gitlab.example.com/group/project/-/pipelines/8"
			  }
			}
		`)
	})

	want := &SubmoduleCommit{
		ID:             "6104942438c14ec7bd21c6cd5bd995272b3faff6",
		ShortID:        "6104942438c",
		Title:          "Update my submodule",
		AuthorName:     "popdabubbles",
		AuthorEmail:    "noty@gmail.com",
		CommitterName:  "Will",
		CommitterEmail: "noty@gmail.com",
		Message:        "Update my submodule",
		ParentIDs:      []string{"ae1d9fb46aa2b07ee9836d49862ec4e2c46fbbba"},
		Trailers:       map[string]string{"Signed-off-by": "Jane Doe <jane@example.com>"},
		ExtendedTrailerValues: map[string][]string{
			"Signed-off-by": {"John Doe <john@example.com>", "Jane Doe <jane@example.com>"},
		},
		WebURL:    "https://gitlab.example.com/group/project/-/commit/6104942438c14ec7bd21c6cd5bd995272b3faff6",
		Status:    new(Running),
		ProjectID: 13083,
		LastPipeline: &PipelineInfo{
			ID:        8,
			IID:       3,
			ProjectID: 13083,
			Status:    "running",
			Source:    "push",
			Ref:       "main",
			SHA:       "6104942438c14ec7bd21c6cd5bd995272b3faff6",
			WebURL:    "https://gitlab.example.com/group/project/-/pipelines/8",
		},
	}

	sc, resp, err := client.RepositorySubmodules.UpdateSubmodule(13083, "app/project", nil)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Equal(t, want, sc)
}
