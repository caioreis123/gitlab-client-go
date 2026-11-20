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
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mustParseTime is a helper that returns a time.Time pointer to v
func mustParseTime(v string) *time.Time {
	t, err := time.Parse(timeLayout, v)
	if err != nil {
		panic(fmt.Sprintf("invalid time string %q: %v", v, err))
	}

	return &t
}

func TestBoolValue(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name     string
		data     []byte
		expected bool
	}{
		{
			name:     "should unmarshal true as true",
			data:     []byte("true"),
			expected: true,
		},
		{
			name:     "should unmarshal false as false",
			data:     []byte("false"),
			expected: false,
		},
		{
			name:     "should unmarshal true as true",
			data:     []byte(`"true"`),
			expected: true,
		},
		{
			name:     "should unmarshal false as false",
			data:     []byte(`"false"`),
			expected: false,
		},
		{
			name:     "should unmarshal \"1\" as true",
			data:     []byte(`"1"`),
			expected: true,
		},
		{
			name:     "should unmarshal \"0\" as false",
			data:     []byte(`"0"`),
			expected: false,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var b BoolValue
			err := json.Unmarshal(testCase.data, &b)
			require.NoError(t, err)

			assert.Equal(t, testCase.expected, bool(b))
		})
	}
}

func TestAssigneeIDValue_UnmarshalJSON(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name     string
		data     string
		initial  *AssigneeIDValue
		expected *AssigneeIDValue
		wantErr  bool
	}{
		{
			name:     "should unmarshal a number as an int64 ID",
			data:     `5`,
			expected: AssigneeID(int64(5)),
		},
		{
			name:     "should unmarshal None as UserIDNone",
			data:     `"None"`,
			expected: AssigneeID(UserIDNone),
		},
		{
			name:     "should unmarshal Any as UserIDAny",
			data:     `"Any"`,
			expected: AssigneeID(UserIDAny),
		},
		{
			name:     "should replace a value that is already set",
			data:     `7`,
			initial:  AssigneeID(UserIDAny),
			expected: AssigneeID(int64(7)),
		},
		{
			name:     "should leave the value unchanged on null",
			data:     `null`,
			initial:  AssigneeID(int64(3)),
			expected: AssigneeID(int64(3)),
		},
		{
			name:    "should reject a boolean",
			data:    `true`,
			wantErr: true,
		},
		{
			name:    "should reject a list",
			data:    `[1,2]`,
			wantErr: true,
		},
		{
			name:    "should reject a fractional number",
			data:    `1.5`,
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := &AssigneeIDValue{}
			if tc.initial != nil {
				*got = *tc.initial
			}
			err := json.Unmarshal([]byte(tc.data), got)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.expected, got)
		})
	}
}

func TestReviewerIDValue_UnmarshalJSON(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name     string
		data     string
		initial  *ReviewerIDValue
		expected *ReviewerIDValue
		wantErr  bool
	}{
		{
			name:     "should unmarshal a number as an int64 ID",
			data:     `5`,
			expected: ReviewerID(int64(5)),
		},
		{
			name:     "should unmarshal None as UserIDNone",
			data:     `"None"`,
			expected: ReviewerID(UserIDNone),
		},
		{
			name:     "should unmarshal Any as UserIDAny",
			data:     `"Any"`,
			expected: ReviewerID(UserIDAny),
		},
		{
			name:     "should replace a value that is already set",
			data:     `7`,
			initial:  ReviewerID(UserIDAny),
			expected: ReviewerID(int64(7)),
		},
		{
			name:     "should leave the value unchanged on null",
			data:     `null`,
			initial:  ReviewerID(int64(3)),
			expected: ReviewerID(int64(3)),
		},
		{
			name:    "should reject a boolean",
			data:    `true`,
			wantErr: true,
		},
		{
			name:    "should reject a list",
			data:    `[1,2]`,
			wantErr: true,
		},
		{
			name:    "should reject a fractional number",
			data:    `1.5`,
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := &ReviewerIDValue{}
			if tc.initial != nil {
				*got = *tc.initial
			}
			err := json.Unmarshal([]byte(tc.data), got)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.expected, got)
		})
	}
}

func TestApproverIDsValue_UnmarshalJSON(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name       string
		data       string
		initial    *ApproverIDsValue
		expected   *ApproverIDsValue
		wantErr    bool
		wantErrMsg string
	}{
		{
			name:     "should unmarshal a list of numbers as int64 IDs",
			data:     `[1,2]`,
			expected: ApproverIDs([]int64{1, 2}),
		},
		{
			name:     "should unmarshal an empty list",
			data:     `[]`,
			expected: ApproverIDs([]int64{}),
		},
		{
			name:     "should unmarshal None as UserIDNone",
			data:     `"None"`,
			expected: ApproverIDs(UserIDNone),
		},
		{
			name:     "should unmarshal Any as UserIDAny",
			data:     `"Any"`,
			expected: ApproverIDs(UserIDAny),
		},
		{
			name:     "should replace a value that is already set",
			data:     `[4]`,
			initial:  ApproverIDs(UserIDAny),
			expected: ApproverIDs([]int64{4}),
		},
		{
			name:     "should leave the value unchanged on null",
			data:     `null`,
			initial:  ApproverIDs([]int64{3}),
			expected: ApproverIDs([]int64{3}),
		},
		{
			name:    "should reject a single number",
			data:    `5`,
			wantErr: true,
		},
		{
			name:    "should reject a list of strings",
			data:    `["1"]`,
			wantErr: true,
		},
		{
			name:       "should reject a null element instead of decoding it as ID 0",
			data:       `[12,null,34]`,
			wantErr:    true,
			wantErrMsg: "element 1 is null or 0",
		},
		{
			name:       "should reject a list holding only null",
			data:       `[null]`,
			wantErr:    true,
			wantErrMsg: "element 0 is null or 0",
		},
		{
			name:       "should reject ID 0, which no user has",
			data:       `[12,0,34]`,
			wantErr:    true,
			wantErrMsg: "element 1 is null or 0",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := &ApproverIDsValue{}
			if tc.initial != nil {
				*got = *tc.initial
			}
			err := json.Unmarshal([]byte(tc.data), got)
			if tc.wantErr {
				require.ErrorContains(t, err, tc.wantErrMsg)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.expected, got)
		})
	}
}

func TestUserIDValueOptions_JSONRoundTrip(t *testing.T) {
	t.Parallel()

	// GIVEN options that hold every ID value type in both of its forms
	mergeRequests := []*ListMergeRequestsOptions{
		{
			AssigneeID:    AssigneeID(int64(1)),
			NotAssigneeID: AssigneeID(int64(7)),
			ReviewerID:    ReviewerID(int64(2)),
			ApproverIDs:   ApproverIDs([]int64{3, 4}),
			ApprovedByIDs: ApproverIDs([]int64{5}),
		},
		{
			AssigneeID:    AssigneeID(UserIDNone),
			NotAssigneeID: AssigneeID(UserIDAny),
			ReviewerID:    ReviewerID(UserIDAny),
			ApproverIDs:   ApproverIDs(UserIDAny),
			ApprovedByIDs: ApproverIDs(UserIDNone),
		},
	}

	for _, in := range mergeRequests {
		// WHEN they are marshaled and unmarshaled again
		data, err := json.Marshal(in)
		require.NoError(t, err)

		out := &ListMergeRequestsOptions{}
		err = json.Unmarshal(data, out)

		// THEN the result equals the original options
		require.NoError(t, err, "decoding %s", data)
		assert.Equal(t, in, out)
	}

	issues := &ListIssuesOptions{AssigneeID: AssigneeID(int64(6))}
	data, err := json.Marshal(issues)
	require.NoError(t, err)

	out := &ListIssuesOptions{}
	require.NoError(t, json.Unmarshal(data, out), "decoding %s", data)
	assert.Equal(t, issues, out)
}

func TestUserIDValueOptions_JSONRoundTripRejectsNullApproverID(t *testing.T) {
	t.Parallel()

	for _, field := range []string{"approver_ids", "approved_by_ids"} {
		t.Run(field, func(t *testing.T) {
			t.Parallel()

			// GIVEN filters marshaled with a null approver ID
			data, err := json.Marshal(map[string]any{field: []any{12, nil, 34}})
			require.NoError(t, err)

			// WHEN they are unmarshaled into the list options
			out := &ListMergeRequestsOptions{}
			err = json.Unmarshal(data, out)

			// THEN decoding fails instead of filtering on approver ID 0
			require.ErrorContains(t, err, "element 1 is null or 0", "decoding %s", data)
		})
	}
}

func TestLabelOptions_UnmarshalJSON(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		data     string
		initial  LabelOptions
		expected LabelOptions
		wantErr  bool
	}{
		{
			name:     "should unmarshal a list of labels",
			data:     `["bug","ui"]`,
			expected: LabelOptions{"bug", "ui"},
		},
		{
			name:     "should unmarshal an empty list",
			data:     `[]`,
			expected: LabelOptions{},
		},
		{
			name:     "should unmarshal a string with one label",
			data:     `"bug"`,
			expected: LabelOptions{"bug"},
		},
		{
			name:     "should split a comma-separated string into labels",
			data:     `"bug,ui,scope::value"`,
			expected: LabelOptions{"bug", "ui", "scope::value"},
		},
		{
			name:     "should unmarshal an empty string as no labels",
			data:     `""`,
			expected: LabelOptions{},
		},
		{
			name:     "should replace labels that are already set",
			data:     `"ui"`,
			initial:  LabelOptions{"bug", "backend"},
			expected: LabelOptions{"ui"},
		},
		{
			name:     "should leave the value unchanged on null",
			data:     `null`,
			initial:  LabelOptions{"bug", "ui"},
			expected: LabelOptions{"bug", "ui"},
		},
		{
			name:     "should leave a nil value nil on null",
			data:     `null`,
			expected: nil,
		},
		{
			name:    "should reject a number",
			data:    `42`,
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := slices.Clone(tc.initial)
			err := json.Unmarshal([]byte(tc.data), &got)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.expected, got)
		})
	}
}

func TestLabelOptions_JSONRoundTrip(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		labels *LabelOptions
	}{
		{name: "should keep nil labels", labels: nil},
		{name: "should keep no labels", labels: &LabelOptions{}},
		{name: "should keep one label", labels: &LabelOptions{"bug"}},
		{name: "should keep several labels", labels: &LabelOptions{"bug", "ui", "scope::value"}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// GIVEN issue options whose label fields hold the labels
			in := UpdateIssueOptions{Labels: tc.labels, AddLabels: tc.labels}

			// WHEN they are marshaled and unmarshaled again
			data, err := json.Marshal(in)
			require.NoError(t, err)

			var out UpdateIssueOptions
			err = json.Unmarshal(data, &out)

			// THEN the labels equal the original ones
			require.NoError(t, err, "decoding %s", data)
			assert.Equal(t, in.Labels, out.Labels, "labels, JSON: %s", data)
			assert.Equal(t, in.AddLabels, out.AddLabels, "add_labels, JSON: %s", data)
		})
	}
}

func TestNotificationLevelValue_UnmarshalJSON(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input string
		want  NotificationLevelValue
	}{
		"name":         {input: `"watch"`, want: WatchNotificationLevel},
		"last name":    {input: `"custom"`, want: CustomNotificationLevel},
		"number":       {input: `2`, want: WatchNotificationLevel},
		"unknown name": {input: `"unknown"`, want: DisabledNotificationLevel},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			// GIVEN a notification level encoded as JSON
			var got NotificationLevelValue

			// WHEN it is unmarshaled
			err := json.Unmarshal([]byte(tt.input), &got)

			// THEN it decodes to the matching level
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestNotificationLevelValue_String(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		level NotificationLevelValue
		want  string
	}{
		"known":    {level: WatchNotificationLevel, want: "watch"},
		"too big":  {level: 99, want: "disabled"},
		"negative": {level: -1, want: "disabled"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			// GIVEN a notification level
			// WHEN it is converted to a string
			got := tt.level.String()

			// THEN it returns its name, or "disabled" if it has no name
			assert.Equal(t, tt.want, got)
		})
	}
}
