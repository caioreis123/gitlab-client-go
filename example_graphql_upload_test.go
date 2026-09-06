package gitlab_test

import (
	"fmt"
	"strings"

	gitlab "gitlab.com/gitlab-org/api/client-go/v3"
)

// Example_graphQLFileUpload demonstrates uploading a file through the GraphQL
// API. A *gitlab.GraphQLUpload can be used anywhere a GraphQL mutation expects
// an Upload scalar: as a variable of a query passed to client.GraphQL.Do
// directly, as done here, or as a field of a service's options struct.
func Example_graphQLFileUpload() {
	// Note: The setupGraphQLUploadMock() function below is ONLY for the example purpose
	// and has nothing to do with how a user will use client-go.
	// In production, you would use a real authenticated GitLab client.
	client, server := setupGraphQLUploadMock()
	defer server.Close()

	// Any io.Reader works as the upload's content, for example an *os.File
	// opened from disk. Its data is buffered by NewGraphQLUpload, so the
	// upload can be sent again if the request is retried.
	avatar, err := gitlab.NewGraphQLUpload(strings.NewReader("fake-avatar-bytes"), "avatar.png", "image/png")
	if err != nil {
		fmt.Println(err)
		return
	}

	var response struct {
		Data struct {
			AchievementsCreate struct {
				Achievement struct {
					Name      string `json:"name"`
					AvatarURL string `json:"avatarUrl"`
				} `json:"achievement"`
			} `json:"achievementsCreate"`
		} `json:"data"`
	}

	_, _ = client.GraphQL.Do(
		gitlab.GraphQLQuery{
			Query: `
				mutation ($input: AchievementsCreateInput!) {
					achievementsCreate(input: $input) {
						achievement { name avatarUrl }
					}
				}`,
			Variables: map[string]any{
				"input": map[string]any{
					"namespaceId": "gid://gitlab/Namespace/10",
					"name":        "First Commit",
					"avatar":      avatar,
				},
			},
		},
		&response,
	)

	achievement := response.Data.AchievementsCreate.Achievement
	fmt.Printf("Created %s with avatar %s\n", achievement.Name, achievement.AvatarURL)

	// Output:
	// Created First Commit with avatar https://gitlab.example.com/uploads/avatar.png
}
