//
// Copyright 2021, Sander van Harmelen
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package gitlab

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTopicsService_ListTopics(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/topics", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `[
      {
        "id": 1,
        "name": "gitlab",
        "title": "GitLab",
        "description": "GitLab is a version control system",
        "total_projects_count": 1000,
        "organization_id": 1,
        "avatar_url": "http://www.gravatar.com/avatar/a0d477b3ea21970ce6ffcbb817b0b435?s=80&d=identicon"
      },
      {
        "id": 3,
        "name": "git",
        "title": "Git",
        "description": "Git is free and open source",
        "total_projects_count": 900,
        "organization_id": 1,
        "avatar_url": "http://www.gravatar.com/avatar/e64c7d89f26bd1972efa854d13d7dd61?s=80&d=identicon"
      },
      {
        "id": 2,
        "name": "git-lfs",
        "title": "Git LFS",
        "description": null,
        "total_projects_count": 300,
        "organization_id": 2,
        "avatar_url": null
      }
    ]`)
	})

	opt := &ListTopicsOptions{Search: new("git")}
	topics, _, err := client.Topics.ListTopics(opt)
	assert.NoError(t, err)

	want := []*Topic{{
		ID:                 1,
		Name:               "gitlab",
		Title:              "GitLab",
		Description:        "GitLab is a version control system",
		TotalProjectsCount: 1000,
		OrganizationID:     1,
		AvatarURL:          "http://www.gravatar.com/avatar/a0d477b3ea21970ce6ffcbb817b0b435?s=80&d=identicon",
	}, {
		ID:                 3,
		Name:               "git",
		Title:              "Git",
		Description:        "Git is free and open source",
		TotalProjectsCount: 900,
		OrganizationID:     1,
		AvatarURL:          "http://www.gravatar.com/avatar/e64c7d89f26bd1972efa854d13d7dd61?s=80&d=identicon",
	}, {
		ID:                 2,
		Name:               "git-lfs",
		Title:              "Git LFS",
		TotalProjectsCount: 300,
		OrganizationID:     2,
	}}
	assert.Equal(t, want, topics)
}

func TestTopicsService_ListTopics_WithoutProjects(t *testing.T) {
	t.Parallel()

	// GIVEN a server that returns a topic without projects
	mux, client := setup(t)
	mux.HandleFunc("/api/v4/topics", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testParam(t, r, "without_projects", "true")
		fmt.Fprint(w, `[{"id": 4, "name": "unused", "total_projects_count": 0}]`)
	})

	// WHEN listing topics without projects
	opt := &ListTopicsOptions{WithoutProjects: new(true)}
	topics, _, err := client.Topics.ListTopics(opt)

	// THEN the filter is sent and the topic is returned
	assert.NoError(t, err)
	assert.Equal(t, []*Topic{{ID: 4, Name: "unused"}}, topics)
}

func TestTopicsService_GetTopic(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/topics/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{
      "id": 1,
      "name": "gitlab",
      "title": "GitLab",
      "Description": "GitLab is a version control system",
      "total_projects_count": 1000,
      "organization_id": 1,
      "avatar_url": "http://www.gravatar.com/avatar/a0d477b3ea21970ce6ffcbb817b0b435?s=80&d=identicon"
    }`)
	})

	release, _, err := client.Topics.GetTopic(1)
	assert.NoError(t, err)

	want := &Topic{
		ID:                 1,
		Name:               "gitlab",
		Title:              "GitLab",
		Description:        "GitLab is a version control system",
		TotalProjectsCount: 1000,
		OrganizationID:     1,
		AvatarURL:          "http://www.gravatar.com/avatar/a0d477b3ea21970ce6ffcbb817b0b435?s=80&d=identicon",
	}
	assert.Equal(t, want, release)
}

func TestTopicsService_CreateTopic(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/topics", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		fmt.Fprint(w, `{
      "id": 1,
      "name": "topic1",
      "title": "Topic 1",
      "description": "description",
      "total_projects_count": 0,
      "organization_id": 1,
      "avatar_url": null
    }`)
	})

	opt := &CreateTopicOptions{Name: new("topic1"), Title: new("Topic 1"), Description: new("description")}
	release, _, err := client.Topics.CreateTopic(opt)
	assert.NoError(t, err)

	want := &Topic{
		ID:                 1,
		Name:               "topic1",
		Title:              "Topic 1",
		Description:        "description",
		TotalProjectsCount: 0,
		OrganizationID:     1,
	}
	assert.Equal(t, want, release)
}

func TestTopicsService_UpdateTopic(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/topics/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprint(w, `{
      "id": 1,
      "name": "topic1",
      "title": "Topic 1",
      "description": "description",
      "total_projects_count": 0,
      "organization_id": 1,
      "avatar_url": null
    }`)
	})

	opt := &UpdateTopicOptions{Name: new("topic1"), Title: new("Topic 1"), Description: new("description")}
	release, _, err := client.Topics.UpdateTopic(1, opt)
	assert.NoError(t, err)

	want := &Topic{
		ID:                 1,
		Name:               "topic1",
		Title:              "Topic 1",
		Description:        "description",
		TotalProjectsCount: 0,
		OrganizationID:     1,
	}
	assert.Equal(t, want, release)
}
