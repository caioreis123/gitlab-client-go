# GitLab Go Client v3.0 Migration Guide

This document outlines the breaking changes introduced in GitLab Go Client v3.0 and provides guidance on how to migrate your code.

## Overview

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