package gitlab

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAchievementsService_CreateAchievement(t *testing.T) {
	t.Parallel()

	// GIVEN a valid namespace ID and creation options
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `
			{
				"data": {
					"achievementsCreate": {
						"achievement": {
							"id": "gid://gitlab/Achievements::Achievement/1",
							"namespace": {
								"id": "gid://gitlab/Namespace/10"
							},
							"name": "First Commit",
							"avatarUrl": null,
							"description": "Awarded for the first commit",
							"createdAt": "2025-05-25T13:47:41Z",
							"updatedAt": "2025-05-25T13:47:41Z"
						},
						"errors": []
					}
				}
			}
		`)
	})

	opt := &CreateAchievementOptions{
		Name:        new("First Commit"),
		Description: new("Awarded for the first commit"),
	}

	// WHEN CreateAchievement is called
	achievement, _, err := client.Achievements.CreateAchievement(10, opt)

	// THEN it returns the created achievement without error
	require.NoError(t, err)

	testTime, err := time.Parse(time.RFC3339, "2025-05-25T13:47:41Z")
	require.NoError(t, err)

	want := &Achievement{
		ID:          1,
		NamespaceID: 10,
		Name:        "First Commit",
		AvatarURL:   nil,
		Description: new("Awarded for the first commit"),
		CreatedAt:   testTime,
		UpdatedAt:   testTime,
	}
	assert.Equal(t, want, achievement)
}

func TestAchievementsService_CreateAchievement_nilOpt(t *testing.T) {
	t.Parallel()

	// GIVEN a nil options argument
	_, client := setup(t)

	// WHEN CreateAchievement is called with nil opt
	_, _, err := client.Achievements.CreateAchievement(10, nil)

	// THEN it returns an error without making an HTTP request
	assert.ErrorContains(t, err, "opt is required")
}

func TestAchievementsService_CreateAchievement_errors(t *testing.T) {
	t.Parallel()

	// GIVEN the API returns mutation errors
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `
			{
				"data": {
					"achievementsCreate": {
						"achievement": null,
						"errors": ["Name has already been taken"]
					}
				}
			}
		`)
	})

	opt := &CreateAchievementOptions{Name: new("First Commit")}

	// WHEN CreateAchievement is called
	_, _, err := client.Achievements.CreateAchievement(10, opt)

	// THEN it returns the mutation error
	assert.ErrorContains(t, err, "Name has already been taken")
}

func TestAchievementsService_CreateAchievement_notFound(t *testing.T) {
	t.Parallel()

	// GIVEN the API returns a null achievement without errors
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"data": {"achievementsCreate": {"achievement": null, "errors": []}}}`)
	})

	opt := &CreateAchievementOptions{Name: new("First Commit")}

	// WHEN CreateAchievement is called
	_, _, err := client.Achievements.CreateAchievement(10, opt)

	// THEN it returns ErrNotFound
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestAchievementsService_CreateAchievement_withAvatar(t *testing.T) {
	t.Parallel()

	// GIVEN creation options that include an avatar
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		if !assert.NoError(t, r.ParseMultipartForm(1<<20)) {
			return
		}

		assert.JSONEq(t, `{ "0": ["variables.input.avatar"] }`, r.FormValue("map"))

		var operations struct {
			Variables struct {
				Input map[string]any `json:"input"`
			} `json:"variables"`
		}
		if !assert.NoError(t, json.Unmarshal([]byte(r.FormValue("operations")), &operations)) {
			return
		}
		assert.Nil(t, operations.Variables.Input["avatar"])
		assert.Contains(t, operations.Variables.Input, "avatar")

		file, header, err := r.FormFile("0")
		if !assert.NoError(t, err) {
			return
		}
		defer file.Close()
		assert.Equal(t, "avatar.png", header.Filename)

		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `
			{
				"data": {
					"achievementsCreate": {
						"achievement": {
							"id": "gid://gitlab/Achievements::Achievement/1",
							"namespace": {
								"id": "gid://gitlab/Namespace/10"
							},
							"name": "First Commit",
							"avatarUrl": "https://gitlab.example.com/uploads/avatar.png",
							"description": null,
							"createdAt": "2025-05-25T13:47:41Z",
							"updatedAt": "2025-05-25T13:47:41Z"
						},
						"errors": []
					}
				}
			}
		`)
	})

	avatar, err := NewGraphQLUpload(strings.NewReader("fake-avatar-bytes"), "avatar.png", "")
	require.NoError(t, err)

	opt := &CreateAchievementOptions{
		Name:   new("First Commit"),
		Avatar: avatar,
	}

	// WHEN CreateAchievement is called
	achievement, _, err := client.Achievements.CreateAchievement(10, opt)

	// THEN it sends the avatar as a multipart file and returns the created achievement
	require.NoError(t, err)
	require.NotNil(t, achievement.AvatarURL)
	assert.Equal(t, "https://gitlab.example.com/uploads/avatar.png", *achievement.AvatarURL)
}

func TestAchievementsService_UpdateAchievement(t *testing.T) {
	t.Parallel()

	// GIVEN a valid achievement ID and update options
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `
			{
				"data": {
					"achievementsUpdate": {
						"achievement": {
							"id": "gid://gitlab/Achievements::Achievement/1",
							"namespace": {
								"id": "gid://gitlab/Namespace/10"
							},
							"name": "Renamed",
							"avatarUrl": null,
							"description": null,
							"createdAt": "2025-05-25T13:47:41Z",
							"updatedAt": "2025-05-25T13:47:41Z"
						},
						"errors": []
					}
				}
			}
		`)
	})

	opt := &UpdateAchievementOptions{Name: new("Renamed")}

	// WHEN UpdateAchievement is called
	achievement, _, err := client.Achievements.UpdateAchievement(1, opt)

	// THEN it returns the updated achievement without error
	require.NoError(t, err)

	testTime, err := time.Parse(time.RFC3339, "2025-05-25T13:47:41Z")
	require.NoError(t, err)

	want := &Achievement{
		ID:          1,
		NamespaceID: 10,
		Name:        "Renamed",
		CreatedAt:   testTime,
		UpdatedAt:   testTime,
	}
	assert.Equal(t, want, achievement)
}

func TestAchievementsService_UpdateAchievement_withAvatar(t *testing.T) {
	t.Parallel()

	// GIVEN update options that include a new avatar
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		if !assert.NoError(t, r.ParseMultipartForm(1<<20)) {
			return
		}

		assert.JSONEq(t, `{ "0": ["variables.input.avatar"] }`, r.FormValue("map"))

		var operations struct {
			Variables struct {
				Input map[string]any `json:"input"`
			} `json:"variables"`
		}
		if !assert.NoError(t, json.Unmarshal([]byte(r.FormValue("operations")), &operations)) {
			return
		}
		assert.Nil(t, operations.Variables.Input["avatar"])
		assert.Contains(t, operations.Variables.Input, "avatar")

		file, header, err := r.FormFile("0")
		if !assert.NoError(t, err) {
			return
		}
		defer file.Close()
		assert.Equal(t, "avatar.png", header.Filename)

		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `
			{
				"data": {
					"achievementsUpdate": {
						"achievement": {
							"id": "gid://gitlab/Achievements::Achievement/1",
							"namespace": {
								"id": "gid://gitlab/Namespace/10"
							},
							"name": "Renamed",
							"avatarUrl": "https://gitlab.example.com/uploads/avatar.png",
							"description": null,
							"createdAt": "2025-05-25T13:47:41Z",
							"updatedAt": "2025-05-25T13:47:41Z"
						},
						"errors": []
					}
				}
			}
		`)
	})

	avatar, err := NewGraphQLUpload(strings.NewReader("fake-avatar-bytes"), "avatar.png", "")
	require.NoError(t, err)

	opt := &UpdateAchievementOptions{
		Avatar: avatar,
	}

	// WHEN UpdateAchievement is called
	achievement, _, err := client.Achievements.UpdateAchievement(1, opt)

	// THEN it sends the avatar as a multipart file and returns the updated achievement
	require.NoError(t, err)
	require.NotNil(t, achievement.AvatarURL)
	assert.Equal(t, "https://gitlab.example.com/uploads/avatar.png", *achievement.AvatarURL)
}

func TestAchievementsService_UpdateAchievement_errors(t *testing.T) {
	t.Parallel()

	// GIVEN the API returns mutation errors
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"data": {"achievementsUpdate": {"achievement": null, "errors": ["Name is invalid"]}}}`)
	})

	// WHEN UpdateAchievement is called
	_, _, err := client.Achievements.UpdateAchievement(1, &UpdateAchievementOptions{Name: new("")})

	// THEN it returns the mutation error
	assert.ErrorContains(t, err, "Name is invalid")
}

func TestAchievementsService_UpdateAchievement_notFound(t *testing.T) {
	t.Parallel()

	// GIVEN the API returns a null achievement without errors
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"data": {"achievementsUpdate": {"achievement": null, "errors": []}}}`)
	})

	// WHEN UpdateAchievement is called with a non-existent ID
	_, _, err := client.Achievements.UpdateAchievement(999, nil)

	// THEN it returns ErrNotFound
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestAchievementsService_DeleteAchievement(t *testing.T) {
	t.Parallel()

	// GIVEN a valid achievement ID
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `
			{
				"data": {
					"achievementsDelete": {
						"achievement": {
							"id": "gid://gitlab/Achievements::Achievement/1",
							"namespace": {
								"id": "gid://gitlab/Namespace/10"
							},
							"name": "First Commit",
							"avatarUrl": null,
							"description": null,
							"createdAt": "2025-05-25T13:47:41Z",
							"updatedAt": "2025-05-25T13:47:41Z"
						},
						"errors": []
					}
				}
			}
		`)
	})

	// WHEN DeleteAchievement is called
	achievement, _, err := client.Achievements.DeleteAchievement(1)

	// THEN it returns the deleted achievement without error
	require.NoError(t, err)
	assert.Equal(t, int64(1), achievement.ID)
}

func TestAchievementsService_DeleteAchievement_errors(t *testing.T) {
	t.Parallel()

	// GIVEN the API returns mutation errors
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"data": {"achievementsDelete": {"achievement": null, "errors": ["Record not found"]}}}`)
	})

	// WHEN DeleteAchievement is called
	_, _, err := client.Achievements.DeleteAchievement(999)

	// THEN it returns the mutation error
	assert.ErrorContains(t, err, "Record not found")
}

func TestAchievementsService_DeleteAchievement_notFound(t *testing.T) {
	t.Parallel()

	// GIVEN the API returns a null achievement without errors
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"data": {"achievementsDelete": {"achievement": null, "errors": []}}}`)
	})

	// WHEN DeleteAchievement is called with a non-existent ID
	_, _, err := client.Achievements.DeleteAchievement(999)

	// THEN it returns ErrNotFound
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestAchievementsService_AwardAchievement(t *testing.T) {
	t.Parallel()

	// GIVEN a valid achievement ID, user ID, and award options
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `
			{
				"data": {
					"achievementsAward": {
						"userAchievement": {
							"id": "gid://gitlab/Achievements::UserAchievement/1",
							"achievement": {
								"id": "gid://gitlab/Achievements::Achievement/1"
							},
							"user": {
								"id": "gid://gitlab/User/2"
							},
							"awardedByUser": {
								"id": "gid://gitlab/User/3"
							},
							"revokedByUser": null,
							"createdAt": "2025-05-25T13:47:41Z",
							"updatedAt": "2025-05-25T13:47:41Z",
							"revokedAt": null,
							"priority": null,
							"showOnProfile": true,
							"awardMessage": "Congrats!"
						},
						"errors": []
					}
				}
			}
		`)
	})

	opt := &AwardAchievementOptions{AwardMessage: new("Congrats!")}

	// WHEN AwardAchievement is called
	userAchievement, _, err := client.Achievements.AwardAchievement(1, 2, opt)

	// THEN it returns the awarded user achievement without error
	require.NoError(t, err)

	testTime, err := time.Parse(time.RFC3339, "2025-05-25T13:47:41Z")
	require.NoError(t, err)

	want := &UserAchievement{
		ID:              1,
		AchievementID:   1,
		UserID:          2,
		AwardedByUserID: 3,
		RevokedByUserID: nil,
		CreatedAt:       testTime,
		UpdatedAt:       testTime,
		RevokedAt:       nil,
		Priority:        nil,
		ShowOnProfile:   true,
		AwardMessage:    new("Congrats!"),
	}
	assert.Equal(t, want, userAchievement)
}

func TestAchievementsService_AwardAchievement_errors(t *testing.T) {
	t.Parallel()

	// GIVEN the API returns mutation errors
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"data": {"achievementsAward": {"userAchievement": null, "errors": ["User has already been awarded this achievement"]}}}`)
	})

	// WHEN AwardAchievement is called
	_, _, err := client.Achievements.AwardAchievement(1, 2, nil)

	// THEN it returns the mutation error
	assert.ErrorContains(t, err, "User has already been awarded this achievement")
}

func TestAchievementsService_AwardAchievement_notFound(t *testing.T) {
	t.Parallel()

	// GIVEN the API returns a null user achievement without errors
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"data": {"achievementsAward": {"userAchievement": null, "errors": []}}}`)
	})

	// WHEN AwardAchievement is called with a non-existent achievement
	_, _, err := client.Achievements.AwardAchievement(999, 2, nil)

	// THEN it returns ErrNotFound
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestAchievementsService_RevokeAchievement(t *testing.T) {
	t.Parallel()

	// GIVEN a valid user achievement ID
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `
			{
				"data": {
					"achievementsRevoke": {
						"userAchievement": {
							"id": "gid://gitlab/Achievements::UserAchievement/1",
							"achievement": {
								"id": "gid://gitlab/Achievements::Achievement/1"
							},
							"user": {
								"id": "gid://gitlab/User/2"
							},
							"awardedByUser": {
								"id": "gid://gitlab/User/3"
							},
							"revokedByUser": {
								"id": "gid://gitlab/User/4"
							},
							"createdAt": "2025-05-25T13:47:41Z",
							"updatedAt": "2025-05-25T13:47:41Z",
							"revokedAt": "2025-05-26T09:00:00Z",
							"priority": null,
							"showOnProfile": false,
							"awardMessage": null
						},
						"errors": []
					}
				}
			}
		`)
	})

	// WHEN RevokeAchievement is called
	userAchievement, _, err := client.Achievements.RevokeAchievement(1)

	// THEN it returns the revoked user achievement without error
	require.NoError(t, err)

	revokedAt, err := time.Parse(time.RFC3339, "2025-05-26T09:00:00Z")
	require.NoError(t, err)

	assert.Equal(t, new(int64(4)), userAchievement.RevokedByUserID)
	assert.Equal(t, &revokedAt, userAchievement.RevokedAt)
	assert.False(t, userAchievement.ShowOnProfile)
}

func TestAchievementsService_RevokeAchievement_errors(t *testing.T) {
	t.Parallel()

	// GIVEN the API returns mutation errors
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"data": {"achievementsRevoke": {"userAchievement": null, "errors": ["Already revoked"]}}}`)
	})

	// WHEN RevokeAchievement is called
	_, _, err := client.Achievements.RevokeAchievement(1)

	// THEN it returns the mutation error
	assert.ErrorContains(t, err, "Already revoked")
}

func TestAchievementsService_RevokeAchievement_notFound(t *testing.T) {
	t.Parallel()

	// GIVEN the API returns a null user achievement without errors
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"data": {"achievementsRevoke": {"userAchievement": null, "errors": []}}}`)
	})

	// WHEN RevokeAchievement is called with a non-existent user achievement
	_, _, err := client.Achievements.RevokeAchievement(999)

	// THEN it returns ErrNotFound
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestAchievementsService_UpdateUserAchievement(t *testing.T) {
	t.Parallel()

	// GIVEN a valid user achievement ID and showOnProfile value
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `
			{
				"data": {
					"userAchievementsUpdate": {
						"userAchievement": {
							"id": "gid://gitlab/Achievements::UserAchievement/1",
							"achievement": {
								"id": "gid://gitlab/Achievements::Achievement/1"
							},
							"user": {
								"id": "gid://gitlab/User/2"
							},
							"awardedByUser": {
								"id": "gid://gitlab/User/3"
							},
							"revokedByUser": null,
							"createdAt": "2025-05-25T13:47:41Z",
							"updatedAt": "2025-05-25T13:47:41Z",
							"revokedAt": null,
							"priority": null,
							"showOnProfile": false,
							"awardMessage": null
						},
						"errors": []
					}
				}
			}
		`)
	})

	// WHEN UpdateUserAchievement is called
	userAchievement, _, err := client.Achievements.UpdateUserAchievement(1, &UpdateUserAchievementOptions{ShowOnProfile: new(false)})

	// THEN it returns the updated user achievement without error
	require.NoError(t, err)
	assert.False(t, userAchievement.ShowOnProfile)
}

func TestAchievementsService_UpdateUserAchievement_awardMessage(t *testing.T) {
	t.Parallel()

	// GIVEN a server that captures the mutation variables
	mux, client := setup(t)

	var got struct {
		Variables struct {
			Input map[string]any `json:"input"`
		} `json:"variables"`
	}
	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&got))
		fmt.Fprint(w, `
			{
				"data": {
					"userAchievementsUpdate": {
						"userAchievement": {
							"id": "gid://gitlab/Achievements::UserAchievement/1",
							"showOnProfile": true,
							"awardMessage": "Well done!"
						},
						"errors": []
					}
				}
			}
		`)
	})

	// WHEN UpdateUserAchievement is called with only an award message
	opt := &UpdateUserAchievementOptions{AwardMessage: new("Well done!")}
	userAchievement, _, err := client.Achievements.UpdateUserAchievement(1, opt)

	// THEN awardMessage is sent, showOnProfile is not, and the message is returned
	require.NoError(t, err)
	assert.Equal(t, map[string]any{
		"userAchievementId": "gid://gitlab/Achievements::UserAchievement/1",
		"awardMessage":      "Well done!",
	}, got.Variables.Input)
	assert.Equal(t, new("Well done!"), userAchievement.AwardMessage)
}

func TestAchievementsService_UpdateUserAchievement_errors(t *testing.T) {
	t.Parallel()

	// GIVEN the API returns mutation errors
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"data": {"userAchievementsUpdate": {"userAchievement": null, "errors": ["Record not found"]}}}`)
	})

	// WHEN UpdateUserAchievement is called
	_, _, err := client.Achievements.UpdateUserAchievement(999, &UpdateUserAchievementOptions{ShowOnProfile: new(true)})

	// THEN it returns the mutation error
	assert.ErrorContains(t, err, "Record not found")
}

func TestAchievementsService_UpdateUserAchievement_topLevelErrors(t *testing.T) {
	t.Parallel()

	// GIVEN the API rejects the mutation with a top-level GraphQL error
	// (e.g. the caller isn't the achievement's recipient), returned as
	// HTTP 200 with a null data payload rather than a mutation-level error.
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `
			{
				"errors": [
					{"message": "The resource that you are attempting to access does not exist or you don't have permission to perform this action"}
				],
				"data": {"userAchievementsUpdate": null}
			}
		`)
	})

	// WHEN UpdateUserAchievement is called
	_, _, err := client.Achievements.UpdateUserAchievement(1, &UpdateUserAchievementOptions{ShowOnProfile: new(false)})

	// THEN it surfaces the top-level GraphQL error instead of ErrNotFound
	assert.ErrorContains(t, err, "don't have permission")
	assert.NotErrorIs(t, err, ErrNotFound)
}

func TestAchievementsService_UpdateUserAchievement_notFound(t *testing.T) {
	t.Parallel()

	// GIVEN the API returns a null user achievement without errors
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"data": {"userAchievementsUpdate": {"userAchievement": null, "errors": []}}}`)
	})

	// WHEN UpdateUserAchievement is called with a non-existent ID
	_, _, err := client.Achievements.UpdateUserAchievement(999, &UpdateUserAchievementOptions{ShowOnProfile: new(true)})

	// THEN it returns ErrNotFound
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestAchievementsService_DeleteUserAchievement(t *testing.T) {
	t.Parallel()

	// GIVEN a valid user achievement ID
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `
			{
				"data": {
					"userAchievementsDelete": {
						"userAchievement": {
							"id": "gid://gitlab/Achievements::UserAchievement/1",
							"achievement": {
								"id": "gid://gitlab/Achievements::Achievement/1"
							},
							"user": {
								"id": "gid://gitlab/User/2"
							},
							"awardedByUser": {
								"id": "gid://gitlab/User/3"
							},
							"revokedByUser": null,
							"createdAt": "2025-05-25T13:47:41Z",
							"updatedAt": "2025-05-25T13:47:41Z",
							"revokedAt": null,
							"priority": null,
							"showOnProfile": true,
							"awardMessage": null
						},
						"errors": []
					}
				}
			}
		`)
	})

	// WHEN DeleteUserAchievement is called
	userAchievement, _, err := client.Achievements.DeleteUserAchievement(1)

	// THEN it returns the deleted user achievement without error
	require.NoError(t, err)
	assert.Equal(t, int64(1), userAchievement.ID)
}

func TestAchievementsService_DeleteUserAchievement_errors(t *testing.T) {
	t.Parallel()

	// GIVEN the API returns mutation errors
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"data": {"userAchievementsDelete": {"userAchievement": null, "errors": ["Record not found"]}}}`)
	})

	// WHEN DeleteUserAchievement is called
	_, _, err := client.Achievements.DeleteUserAchievement(999)

	// THEN it returns the mutation error
	assert.ErrorContains(t, err, "Record not found")
}

func TestAchievementsService_DeleteUserAchievement_notFound(t *testing.T) {
	t.Parallel()

	// GIVEN the API returns a null user achievement without errors
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"data": {"userAchievementsDelete": {"userAchievement": null, "errors": []}}}`)
	})

	// WHEN DeleteUserAchievement is called with a non-existent ID
	_, _, err := client.Achievements.DeleteUserAchievement(999)

	// THEN it returns ErrNotFound
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestAchievementsService_UpdateUserAchievementPriorities(t *testing.T) {
	t.Parallel()

	// GIVEN a list of user achievement IDs in priority order
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `
			{
				"data": {
					"userAchievementPrioritiesUpdate": {
						"userAchievements": [
							{
								"id": "gid://gitlab/Achievements::UserAchievement/1",
								"achievement": {
									"id": "gid://gitlab/Achievements::Achievement/1"
								},
								"user": {
									"id": "gid://gitlab/User/2"
								},
								"awardedByUser": {
									"id": "gid://gitlab/User/3"
								},
								"revokedByUser": null,
								"createdAt": "2025-05-25T13:47:41Z",
								"updatedAt": "2025-05-25T13:47:41Z",
								"revokedAt": null,
								"priority": 1,
								"showOnProfile": true,
								"awardMessage": null
							},
							{
								"id": "gid://gitlab/Achievements::UserAchievement/2",
								"achievement": {
									"id": "gid://gitlab/Achievements::Achievement/2"
								},
								"user": {
									"id": "gid://gitlab/User/2"
								},
								"awardedByUser": {
									"id": "gid://gitlab/User/3"
								},
								"revokedByUser": null,
								"createdAt": "2025-05-25T13:47:41Z",
								"updatedAt": "2025-05-25T13:47:41Z",
								"revokedAt": null,
								"priority": 2,
								"showOnProfile": true,
								"awardMessage": null
							}
						],
						"errors": []
					}
				}
			}
		`)
	})

	// WHEN UpdateUserAchievementPriorities is called
	userAchievements, _, err := client.Achievements.UpdateUserAchievementPriorities([]int64{1, 2})

	// THEN it returns the reordered user achievements without error
	require.NoError(t, err)
	require.Len(t, userAchievements, 2)
	assert.Equal(t, new(int64(1)), userAchievements[0].Priority)
	assert.Equal(t, new(int64(2)), userAchievements[1].Priority)
}

func TestAchievementsService_UpdateUserAchievementPriorities_empty(t *testing.T) {
	t.Parallel()

	// GIVEN an empty list of user achievement IDs
	_, client := setup(t)

	// WHEN UpdateUserAchievementPriorities is called with no IDs
	_, _, err := client.Achievements.UpdateUserAchievementPriorities(nil)

	// THEN it returns an error without making an HTTP request
	assert.ErrorContains(t, err, "userAchievementIDs is required")
}

func TestAchievementsService_UpdateUserAchievementPriorities_errors(t *testing.T) {
	t.Parallel()

	// GIVEN the API returns mutation errors
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"data": {"userAchievementPrioritiesUpdate": {"userAchievements": [], "errors": ["Invalid priority order"]}}}`)
	})

	// WHEN UpdateUserAchievementPriorities is called
	_, _, err := client.Achievements.UpdateUserAchievementPriorities([]int64{1, 2})

	// THEN it returns the mutation error
	assert.ErrorContains(t, err, "Invalid priority order")
}

func TestAchievementsService_ListUserAchievements(t *testing.T) {
	t.Parallel()

	// GIVEN a user with two awarded achievements
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `
			{
				"data": {
					"user": {
						"userAchievements": {
							"nodes": [
								{
									"id": "gid://gitlab/Achievements::UserAchievement/1",
									"achievement": {
										"id": "gid://gitlab/Achievements::Achievement/1"
									},
									"user": {
										"id": "gid://gitlab/User/2"
									},
									"awardedByUser": {
										"id": "gid://gitlab/User/3"
									},
									"revokedByUser": null,
									"createdAt": "2025-05-25T13:47:41Z",
									"updatedAt": "2025-05-25T13:47:41Z",
									"revokedAt": null,
									"priority": 1,
									"showOnProfile": true,
									"awardMessage": null
								},
								{
									"id": "gid://gitlab/Achievements::UserAchievement/2",
									"achievement": {
										"id": "gid://gitlab/Achievements::Achievement/2"
									},
									"user": {
										"id": "gid://gitlab/User/2"
									},
									"awardedByUser": {
										"id": "gid://gitlab/User/3"
									},
									"revokedByUser": null,
									"createdAt": "2025-05-25T13:47:41Z",
									"updatedAt": "2025-05-25T13:47:41Z",
									"revokedAt": null,
									"priority": 2,
									"showOnProfile": true,
									"awardMessage": null
								}
							],
							"pageInfo": {
								"endCursor": "cursor123",
								"hasNextPage": false,
								"startCursor": "cursor000",
								"hasPreviousPage": false
							}
						}
					}
				}
			}
		`)
	})

	// WHEN ListUserAchievements is called
	userAchievements, resp, err := client.Achievements.ListUserAchievements("octocat", &ListUserAchievementsOptions{IncludeHidden: new(true)})

	// THEN it returns the user's achievements with page info
	require.NoError(t, err)
	require.Len(t, userAchievements, 2)
	assert.Equal(t, new(int64(1)), userAchievements[0].Priority)
	assert.Equal(t, new(int64(2)), userAchievements[1].Priority)
	assert.Equal(t, &PageInfo{
		EndCursor:       "cursor123",
		HasNextPage:     false,
		StartCursor:     "cursor000",
		HasPreviousPage: false,
	}, resp.PageInfo)
}

func TestAchievementsService_ListUserAchievements_nilOpt(t *testing.T) {
	t.Parallel()

	// GIVEN a user with no achievements and nil options
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"data": {"user": {"userAchievements": {"nodes": [], "pageInfo": {"endCursor": "", "hasNextPage": false, "startCursor": "", "hasPreviousPage": false}}}}}`)
	})

	// WHEN ListUserAchievements is called with nil options
	userAchievements, _, err := client.Achievements.ListUserAchievements("octocat", nil)

	// THEN it does not panic and returns an empty slice
	require.NoError(t, err)
	assert.Empty(t, userAchievements)
}

func TestAchievementsService_ListUserAchievements_notFound(t *testing.T) {
	t.Parallel()

	// GIVEN the API returns a null user
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"data": {"user": null}}`)
	})

	// WHEN ListUserAchievements is called for a non-existent user
	_, _, err := client.Achievements.ListUserAchievements("nonexistent", nil)

	// THEN it returns ErrNotFound
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestAchievementsService_ListUserAchievements_topLevelErrors(t *testing.T) {
	t.Parallel()

	// GIVEN the API returns a top-level GraphQL error
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `
			{
				"errors": [
					{"message": "The resource that you are attempting to access does not exist or you don't have permission to perform this action"}
				],
				"data": {"user": null}
			}
		`)
	})

	// WHEN ListUserAchievements is called
	_, _, err := client.Achievements.ListUserAchievements("octocat", nil)

	// THEN it surfaces the top-level GraphQL error instead of ErrNotFound
	assert.ErrorContains(t, err, "don't have permission")
	assert.NotErrorIs(t, err, ErrNotFound)
}

func TestAchievementsService_ListAchievements(t *testing.T) {
	t.Parallel()

	// GIVEN a namespace with two achievements
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `
			{
				"data": {
					"namespace": {
						"achievements": {
							"nodes": [
								{
									"id": "gid://gitlab/Achievements::Achievement/1",
									"namespace": {
										"id": "gid://gitlab/Namespace/10"
									},
									"name": "First Commit",
									"avatarUrl": null,
									"description": "Awarded for the first commit",
									"createdAt": "2025-05-25T13:47:41Z",
									"updatedAt": "2025-05-25T13:47:41Z"
								},
								{
									"id": "gid://gitlab/Achievements::Achievement/2",
									"namespace": {
										"id": "gid://gitlab/Namespace/10"
									},
									"name": "Second Commit",
									"avatarUrl": null,
									"description": null,
									"createdAt": "2025-05-25T13:47:41Z",
									"updatedAt": "2025-05-25T13:47:41Z"
								}
							],
							"pageInfo": {
								"endCursor": "cursor123",
								"hasNextPage": false,
								"startCursor": "cursor000",
								"hasPreviousPage": false
							}
						}
					}
				}
			}
		`)
	})

	// WHEN ListAchievements is called
	achievements, resp, err := client.Achievements.ListAchievements("group/subgroup", &ListAchievementsOptions{IDs: []int64{1, 2}})

	// THEN it returns the namespace's achievements with page info
	require.NoError(t, err)
	require.Len(t, achievements, 2)
	assert.Equal(t, "First Commit", achievements[0].Name)
	assert.Equal(t, "Second Commit", achievements[1].Name)
	assert.Equal(t, &PageInfo{
		EndCursor:       "cursor123",
		HasNextPage:     false,
		StartCursor:     "cursor000",
		HasPreviousPage: false,
	}, resp.PageInfo)
}

func TestAchievementsService_ListAchievements_nilOpt(t *testing.T) {
	t.Parallel()

	// GIVEN a namespace with no achievements and nil options
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"data": {"namespace": {"achievements": {"nodes": [], "pageInfo": {"endCursor": "", "hasNextPage": false, "startCursor": "", "hasPreviousPage": false}}}}}`)
	})

	// WHEN ListAchievements is called with nil options
	achievements, _, err := client.Achievements.ListAchievements("group/subgroup", nil)

	// THEN it does not panic and returns an empty slice
	require.NoError(t, err)
	assert.Empty(t, achievements)
}

func TestAchievementsService_ListAchievements_notFound(t *testing.T) {
	t.Parallel()

	// GIVEN the API returns a null namespace
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"data": {"namespace": null}}`)
	})

	// WHEN ListAchievements is called for a non-existent namespace
	_, _, err := client.Achievements.ListAchievements("nonexistent", nil)

	// THEN it returns ErrNotFound
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestAchievementsService_ListAchievements_topLevelErrors(t *testing.T) {
	t.Parallel()

	// GIVEN the API returns a top-level GraphQL error
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `
			{
				"errors": [
					{"message": "The resource that you are attempting to access does not exist or you don't have permission to perform this action"}
				],
				"data": {"namespace": null}
			}
		`)
	})

	// WHEN ListAchievements is called
	_, _, err := client.Achievements.ListAchievements("group/subgroup", nil)

	// THEN it surfaces the top-level GraphQL error instead of ErrNotFound
	assert.ErrorContains(t, err, "don't have permission")
	assert.NotErrorIs(t, err, ErrNotFound)
}

func TestAchievementsService_ListAchievementRecipients(t *testing.T) {
	t.Parallel()

	// GIVEN an achievement with two recipients
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `
			{
				"data": {
					"namespace": {
						"achievements": {
							"nodes": [
								{
									"userAchievements": {
										"nodes": [
											{
												"id": "gid://gitlab/Achievements::UserAchievement/1",
												"achievement": {
													"id": "gid://gitlab/Achievements::Achievement/1"
												},
												"user": {
													"id": "gid://gitlab/User/2"
												},
												"awardedByUser": {
													"id": "gid://gitlab/User/3"
												},
												"revokedByUser": null,
												"createdAt": "2025-05-25T13:47:41Z",
												"updatedAt": "2025-05-25T13:47:41Z",
												"revokedAt": null,
												"priority": null,
												"showOnProfile": true,
												"awardMessage": null
											},
											{
												"id": "gid://gitlab/Achievements::UserAchievement/2",
												"achievement": {
													"id": "gid://gitlab/Achievements::Achievement/1"
												},
												"user": {
													"id": "gid://gitlab/User/4"
												},
												"awardedByUser": {
													"id": "gid://gitlab/User/3"
												},
												"revokedByUser": null,
												"createdAt": "2025-05-25T13:47:41Z",
												"updatedAt": "2025-05-25T13:47:41Z",
												"revokedAt": null,
												"priority": null,
												"showOnProfile": true,
												"awardMessage": null
											}
										],
										"pageInfo": {
											"endCursor": "cursor123",
											"hasNextPage": false,
											"startCursor": "cursor000",
											"hasPreviousPage": false
										}
									}
								}
							],
							"pageInfo": {
								"endCursor": "",
								"hasNextPage": false,
								"startCursor": "",
								"hasPreviousPage": false
							}
						}
					}
				}
			}
		`)
	})

	// WHEN ListAchievementRecipients is called
	userAchievements, resp, err := client.Achievements.ListAchievementRecipients("group/subgroup", 1, nil)

	// THEN it returns the achievement's recipients with page info
	require.NoError(t, err)
	require.Len(t, userAchievements, 2)
	assert.Equal(t, int64(2), userAchievements[0].UserID)
	assert.Equal(t, int64(4), userAchievements[1].UserID)
	assert.Equal(t, &PageInfo{
		EndCursor:       "cursor123",
		HasNextPage:     false,
		StartCursor:     "cursor000",
		HasPreviousPage: false,
	}, resp.PageInfo)
}

func TestAchievementsService_ListAchievementRecipients_notFound(t *testing.T) {
	t.Parallel()

	// GIVEN the API returns no matching achievement
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"data": {"namespace": {"achievements": {"nodes": []}}}}`)
	})

	// WHEN ListAchievementRecipients is called for a non-existent achievement
	_, _, err := client.Achievements.ListAchievementRecipients("group/subgroup", 999, nil)

	// THEN it returns ErrNotFound
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestAchievementsService_ListAchievementRecipients_topLevelErrors(t *testing.T) {
	t.Parallel()

	// GIVEN the API returns a top-level GraphQL error
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `
			{
				"errors": [
					{"message": "The resource that you are attempting to access does not exist or you don't have permission to perform this action"}
				],
				"data": {"namespace": null}
			}
		`)
	})

	// WHEN ListAchievementRecipients is called
	_, _, err := client.Achievements.ListAchievementRecipients("group/subgroup", 1, nil)

	// THEN it surfaces the top-level GraphQL error instead of ErrNotFound
	assert.ErrorContains(t, err, "don't have permission")
	assert.NotErrorIs(t, err, ErrNotFound)
}

func TestAchievementsService_ListAchievementUniqueUsers(t *testing.T) {
	t.Parallel()

	// GIVEN an achievement with two unique recipients
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `
			{
				"data": {
					"namespace": {
						"achievements": {
							"nodes": [
								{
									"uniqueUsers": {
										"nodes": [
											{
												"id": "gid://gitlab/User/2",
												"username": "octocat",
												"name": "Octo Cat",
												"state": "active",
												"createdAt": "2025-05-25T13:47:41Z",
												"avatarUrl": "https://example.com/avatar.png",
												"webUrl": "https://example.com/octocat"
											}
										],
										"pageInfo": {
											"endCursor": "cursor123",
											"hasNextPage": false,
											"startCursor": "cursor000",
											"hasPreviousPage": false
										}
									}
								}
							]
						}
					}
				}
			}
		`)
	})

	// WHEN ListAchievementUniqueUsers is called
	users, resp, err := client.Achievements.ListAchievementUniqueUsers("group/subgroup", 1, nil)

	// THEN it returns the achievement's unique recipients with page info
	require.NoError(t, err)
	require.Len(t, users, 1)
	assert.Equal(t, "octocat", users[0].Username)
	assert.Equal(t, &PageInfo{
		EndCursor:       "cursor123",
		HasNextPage:     false,
		StartCursor:     "cursor000",
		HasPreviousPage: false,
	}, resp.PageInfo)
}

func TestAchievementsService_ListAchievementUniqueUsers_notFound(t *testing.T) {
	t.Parallel()

	// GIVEN the API returns no matching achievement
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"data": {"namespace": {"achievements": {"nodes": []}}}}`)
	})

	// WHEN ListAchievementUniqueUsers is called for a non-existent achievement
	_, _, err := client.Achievements.ListAchievementUniqueUsers("group/subgroup", 999, nil)

	// THEN it returns ErrNotFound
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestAchievementsService_ListAchievementUniqueUsers_topLevelErrors(t *testing.T) {
	t.Parallel()

	// GIVEN the API returns a top-level GraphQL error
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `
			{
				"errors": [
					{"message": "The resource that you are attempting to access does not exist or you don't have permission to perform this action"}
				],
				"data": {"namespace": null}
			}
		`)
	})

	// WHEN ListAchievementUniqueUsers is called
	_, _, err := client.Achievements.ListAchievementUniqueUsers("group/subgroup", 1, nil)

	// THEN it surfaces the top-level GraphQL error instead of ErrNotFound
	assert.ErrorContains(t, err, "don't have permission")
	assert.NotErrorIs(t, err, ErrNotFound)
}
