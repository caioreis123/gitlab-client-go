# GitLab Go Client v3.0 Migration Guide

This document outlines the breaking changes introduced in GitLab Go Client v3.0 and provides guidance on how to migrate your code.

## Overview

## Update minimum required Go version

The client-go 3.0 major version upgrade aligns our supported Go versions to the Golang [Release Policy](https://go.dev/doc/devel/release#policy), and 
changes the minimum required Go version to 1.26 (up from 1.25). 

client-go 4.0 will release in roughly 6 months when Go version 1.28 releases, and will change the minimum required Go version to 1.27. 

With upgrading client-go to require go 1.26, the `gitlab.Ptr` function has been officially marked as deprecated, which will cause linters to flag its usage.
Starting in client-go 4.0, the Ptr function will be removed.

## `config` package extracted into a standalone module

In v2, the `config` package was part of the main module. In v3, it has been extracted into its own Go module at `gitlab.com/gitlab-org/api/client-go/config/v2`, with its own `go.mod` and independent dependency graph. This removes a significant number of heavy dependencies from the main module that were not required for using the module to make API calls.

> `config/v2` and `client-go/v3` were released at the same time. This is why there is no released v1 tag for the `config` package.

> **Note:** Due to a bug, `config.NewClient()` and `config.NewClientForContext()` returned a `client-go/v2` client for a while after this extraction — the `config` module's own dependency on `client-go` was never bumped to `v3` at the time. This has since been fixed; make sure you're on the latest `config/v2.x` release to get a `client-go/v3` client back from these functions.

**Why this matters:** If you were importing `config` or `config/v1beta1` from the main module path, those import paths no longer exist. You must update your `go.mod` to add the new module and update all import paths.

**Step 1 – Add the new module to your `go.mod`:**

```sh
go get gitlab.com/gitlab-org/api/client-go/config/v2@latest
```

**Step 2 – Update import paths:**

```go
// Before (v2.x) — config package
import "gitlab.com/gitlab-org/api/client-go/v2/config"

// After (v3.0)
import "gitlab.com/gitlab-org/api/client-go/config/v2"
```

```go
// Before (v2.x) — protobuf schema types
import "gitlab.com/gitlab-org/api/client-go/v2/config/v1beta1"

// After (v3.0)
import "gitlab.com/gitlab-org/api/client-go/config/v2/v1beta1"
```

The `config` package API itself is unchanged — only the module path and import paths differ. Usage of `config.New()`, `config.NewFromString()`, `config.Empty()`, `config.WithOAuth2Settings()`, and all other exported symbols remains the same:

```go
// After (v3.0) — usage is identical, only the import path changes
import (
    "gitlab.com/gitlab-org/api/client-go/config/v2"
    gitlab "gitlab.com/gitlab-org/api/client-go/v3"
)

cfg := config.New(
    config.WithOAuth2Settings(config.OAuth2Settings{
        AuthorizationFlowEnabled: true,
        // ...
    }),
)
if err := cfg.Load(); err != nil { /* ... */ }
client, err := cfg.NewClient(gitlab.WithUserAgent("my-app"))
```

## Remove "Approved" from "ListMergeRequestsOptions"

The `Approved` field is non-functional in most cases and ignored when making API
calls to newer versions of GitLab. Use the `ApprovedBy*` fields instead.

**Changes:**

```go
// Before (v2.x)
mergeRequests, _, err := client.MergeRequests.ListMergeRequests(
    &ListMergeRequestsOptions{
        Approved: Ptr("jane.doe"),
    },
)

// After (v3.0): list merge requests approved by a specific user ID.
mergeRequests, _, err := client.MergeRequests.ListMergeRequests(
    &ListMergeRequestsOptions{
        ApprovedByIDs: ApproverIDs([]int64{1}),
    },
)

// After (v3.0): filter by username
mergeRequests, _, err := client.MergeRequests.ListMergeRequests(
    &ListMergeRequestsOptions{
        ApprovedByUsernames: &[]string{"jane.doe"},
    },
)
```

## Split "FeatureFlagStrategyOptions" into create and update variants

`CreateProjectFeatureFlagOptions` and `UpdateProjectFeatureFlagOptions` both used
`FeatureFlagStrategyOptions` for their `Strategies` field, which exposed fields on
the create endpoint that only the update endpoint accepts. The struct is now split
so each endpoint only offers the attributes its API documentation lists.

**Changes:**

- Removed: `FeatureFlagStrategyOptions`
- Added: `CreateFeatureFlagStrategyOptions`, used by `CreateProjectFeatureFlagOptions`
- Added: `UpdateFeatureFlagStrategyOptions`, used by `UpdateProjectFeatureFlagOptions`

`CreateFeatureFlagStrategyOptions` omits the `ID` and `Destroy` fields, as the
create endpoint documents neither `strategies:id` nor `strategies:_destroy`.
There is no pre-existing strategy to identify or delete when creating a flag.

```go
// Before (v2.x)
_, _, err := client.ProjectFeatureFlags.CreateProjectFeatureFlag(1, &CreateProjectFeatureFlagOptions{
    Name: Ptr("awesome_feature"),
    Strategies: &[]*FeatureFlagStrategyOptions{
        {Name: Ptr("default")},
    },
})

// After (v3.0)
_, _, err := client.ProjectFeatureFlags.CreateProjectFeatureFlag(1, &CreateProjectFeatureFlagOptions{
    Name: Ptr("awesome_feature"),
    Strategies: &[]*CreateFeatureFlagStrategyOptions{
        {Name: Ptr("default")},
    },
})
```

Update calls keep the full set of fields, and only need the type renamed:

```go
// Before (v2.x)
_, _, err := client.ProjectFeatureFlags.UpdateProjectFeatureFlag(1, "awesome_feature", &UpdateProjectFeatureFlagOptions{
    Strategies: &[]*FeatureFlagStrategyOptions{
        {ID: Ptr(int64(38)), Destroy: Ptr(true)},
    },
})

// After (v3.0)
_, _, err := client.ProjectFeatureFlags.UpdateProjectFeatureFlag(1, "awesome_feature", &UpdateProjectFeatureFlagOptions{
    Strategies: &[]*UpdateFeatureFlagStrategyOptions{
        {ID: Ptr(int64(38)), Destroy: Ptr(true)},
    },
})
```

## Replaced "ProjectFeatureFlagScope" with create and update options variants

`FeatureFlagStrategyOptions`, now replaced by `CreateProjectFeatureFlagOptions` and `UpdateProjectFeatureFlagOptions` used
`ProjectFeatureFlagScope` for its `Scopes` field, which exposed fields on
the create endpoint that only the update endpoint accepts. The struct is now split
so each endpoint only offers the attributes its API documentation lists.

**Changes:**

- Added: `CreateProjectFeatureFlagScopeOptions`, used by `CreateFeatureFlagStrategyOptions`
- Added: `UpdateProjectFeatureFlagScopeOptions`, used by `UpdateFeatureFlagStrategyOptions`

`CreateProjectFeatureFlagScopeOptions` omits the `ID` and `Destroy` fields, as the
create endpoint documents neither `scopes:id` nor `scopes:_destroy`.
There is no pre-existing scope to identify or delete when creating a flag.

```go
// Before (v2.x)
_, _, err := client.ProjectFeatureFlags.CreateProjectFeatureFlag(1, &CreateProjectFeatureFlagOptions{
    Name: Ptr("awesome_feature"),
    Strategies: &[]*FeatureFlagStrategyOptions{
        {
            Name: Ptr("default"),
            Scopes: &[]*ProjectFeatureFlagScope{
                {
                    EnvironmentScope: "*",
                },
            },
        },
    },
})

// After (v3.0)
_, _, err := client.ProjectFeatureFlags.CreateProjectFeatureFlag(1, &CreateProjectFeatureFlagOptions{
    Name: Ptr("awesome_feature"),
    Strategies: &[]*CreateFeatureFlagStrategyOptions{
        {
            Name: Ptr("default"),
            Scopes: &[]*CreateProjectFeatureFlagScopeOptions{
                {
                    EnvironmentScope: Ptr("*"),
                },
            },
        },
    },
})
```

Update calls keep the full set of fields, and only need the type renamed:

```go
// Before (v2.x)
_, _, err := client.ProjectFeatureFlags.UpdateProjectFeatureFlag(1, "awesome_feature", &UpdateProjectFeatureFlagOptions{
    Strategies: &[]*FeatureFlagStrategyOptions{
        {
            ID: Ptr(int64(38)),
            Scopes: &[]*ProjectFeatureFlagScope{
                {
                    ID: int64(1),
                    Destroy: Ptr(true),
                },
            },
        },
    },
})

// After (v3.0)
_, _, err := client.ProjectFeatureFlags.UpdateProjectFeatureFlag(1, "awesome_feature", &UpdateProjectFeatureFlagOptions{
    Strategies: &[]*UpdateFeatureFlagStrategyOptions{
        {
            ID: Ptr(int64(38)),
            Scopes: &[]*UpdateProjectFeatureFlagScopeOptions{
                {
                    ID: Ptr(int64(1)),
                    Destroy: Ptr(true),
                },
            },
        },
    },
})
```

## Merge request webhook reviewers now use `EventReviewer`

Merge request webhook events model reviewers with a dedicated `EventReviewer`
type instead of `EventUser`. `EventReviewer` includes all the standard user
fields plus the reviewer-specific `State` and `ReRequested` fields that GitLab
emits, which were previously discarded on unmarshal.

The affected fields are `MergeEvent.Reviewers` and
`MergeEventChangesReviewers.Previous` / `MergeEventChangesReviewers.Current`,
which change from `[]*EventUser` to `[]*EventReviewer`.

**New type:**

```go
type EventReviewer struct {
    ID          int64  `json:"id"`
    Name        string `json:"name"`
    Username    string `json:"username"`
    AvatarURL   string `json:"avatar_url"`
    Email       string `json:"email"`
    State       string `json:"state"`
    ReRequested bool   `json:"re_requested"`
}
```

`State` is one of `unreviewed`, `review_started`, `reviewed`,
`requested_changes`, `approved`, or `unapproved`. `ReRequested` is `true` when
a reviewer has been re-requested to review.

**Changes:**

```go
// Before (v2.x): reviewers were []*EventUser
for _, reviewer := range event.Reviewers {
    fmt.Println(reviewer.Username)
}

// After (v3.0): reviewers are []*EventReviewer, exposing State and ReRequested
for _, reviewer := range event.Reviewers {
    fmt.Println(reviewer.Username, reviewer.State, reviewer.ReRequested)
}
```

## Return a single "BoardList" from group "UpdateIssueBoardList"

`GroupIssueBoardsService.UpdateIssueBoardList` declared `[]*BoardList` as its
return type, but the [edit group issue board list API](https://docs.gitlab.com/api/group_boards/#edit-group-issue-board-list)
returns the updated list as a single JSON object. Successful calls could never
be decoded (`json: cannot unmarshal object into Go value of type
[]*gitlab.BoardList`), so the method now returns `*BoardList`, matching the
project-level `IssueBoardsService.UpdateIssueBoardList`.

**Changes:**

```go
// Before (v2.x)
lists, _, err := client.GroupIssueBoards.UpdateIssueBoardList(5, 1, 2, &UpdateGroupIssueBoardListOptions{
    Position: Ptr(int64(1)),
})
// err was always non-nil on success responses; lists was never populated.

// After (v3.0)
list, _, err := client.GroupIssueBoards.UpdateIssueBoardList(5, 1, 2, &UpdateGroupIssueBoardListOptions{
    Position: Ptr(int64(1)),
})
// list is the updated board list.
```
