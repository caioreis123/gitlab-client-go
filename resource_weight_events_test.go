package gitlab

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResourceWeightEventsService_ListIssueWightEvents(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/5/issues/11/resource_weight_events", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprintf(w, `[
			{
			  "id": 142,
			  "user": {
				"id": 1,
				"name": "Administrator",
				"username": "root",
				"state": "active",
				"avatar_url": "https://www.gravatar.com/avatar/e64c7d89f26bd1972efa854d13d7dd61?s=80&d=identicon",
				"web_url": "http://gitlab.example.com/root"
			  },
			  "created_at": "2018-08-20T13:38:20.077Z",
			  "issue_id": 253,
			  "weight": 3
			}
		]`)
	})

	opt := &ListWeightEventsOptions{ListOptions{Page: 1, PerPage: 10}}

	wes, _, err := client.ResourceWeightEvents.ListIssueWeightEvents(5, 11, opt)
	require.NoError(t, err)

	want := []*WeightEvent{{
		ID: 142,
		User: &BasicUser{
			ID:        1,
			Username:  "root",
			Name:      "Administrator",
			State:     "active",
			AvatarURL: "https://www.gravatar.com/avatar/e64c7d89f26bd1972efa854d13d7dd61?s=80&d=identicon",
			WebURL:    "http://gitlab.example.com/root",
		},
		CreatedAt: new(time.Date(2018, time.August, 20, 13, 38, 20, 77000000, time.UTC)),
		IssueID:   253,
		Weight:    3,
	}}
	require.Equal(t, want, wes)
}

func TestResourceWeightEventsService_ListIssueWeightEvents_Pagination(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a server that lists weight events of issue 11
	mux.HandleFunc("/api/v4/projects/5/issues/11/resource_weight_events", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testParam(t, r, "page", "2")
		testParam(t, r, "per_page", "5")
		fmt.Fprint(w, `[{"id": 142, "issue_id": 253, "weight": 3}]`)
	})

	// WHEN listing with pagination
	opt := &ListWeightEventsOptions{ListOptions{Page: 2, PerPage: 5}}
	events, resp, err := client.ResourceWeightEvents.ListIssueWeightEvents(5, 11, opt)

	// THEN the pagination query is sent and the events are returned
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Len(t, events, 1)
	assert.Equal(t, int64(142), events[0].ID)
	assert.Equal(t, int64(3), events[0].Weight)
}

func TestResourceWeightEventsService_ListIssueWeightEvents_InvalidIDType(t *testing.T) {
	t.Parallel()
	_, client := setup(t)

	// GIVEN a project ID of an unsupported type
	// WHEN listing the weight events
	opt := &ListWeightEventsOptions{ListOptions{Page: 2, PerPage: 5}}
	events, resp, err := client.ResourceWeightEvents.ListIssueWeightEvents(1.01, 11, opt)

	// THEN an invalid ID error is returned
	require.ErrorIs(t, err, ErrInvalidIDType)
	assert.Nil(t, resp)
	assert.Nil(t, events)
}

func TestResourceWeightEventsService_ListIssueWeightEvents_RequestOptionError(t *testing.T) {
	t.Parallel()
	_, client := setup(t)

	// GIVEN a request option that fails
	// WHEN listing the weight events
	opt := &ListWeightEventsOptions{ListOptions{Page: 2, PerPage: 5}}
	events, resp, err := client.ResourceWeightEvents.ListIssueWeightEvents(5, 11, opt, errorOption)

	// THEN the request option error is returned
	require.ErrorIs(t, err, errRequestOptionFunc)
	assert.Nil(t, resp)
	assert.Nil(t, events)
}

func TestResourceWeightEventsService_ListIssueWeightEvents_NotFound(t *testing.T) {
	t.Parallel()
	_, client := setup(t)

	// GIVEN a project that has no matching endpoint
	// WHEN listing the weight events
	opt := &ListWeightEventsOptions{ListOptions{Page: 2, PerPage: 5}}
	events, resp, err := client.ResourceWeightEvents.ListIssueWeightEvents(6, 11, opt)

	// THEN a 404 error is returned
	require.Error(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assert.Nil(t, events)
}
