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