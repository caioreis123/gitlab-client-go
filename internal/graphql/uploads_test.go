package graphql

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testUpload stands in for the client's GraphQLUpload: the marker type the
// collector looks for, marshaling to null wherever it sits, as the multipart
// request specification requires.
type testUpload struct {
	name string
}

func (testUpload) MarshalJSON() ([]byte, error) {
	return []byte("null"), nil
}

func newUpload(name string) *testUpload {
	return &testUpload{name: name}
}

// The types below stand in for the input types a service builds for a
// mutation, covering the field shapes CollectUploads has to name the same way
// encoding/json does.
type (
	testEmbedded struct {
		Logo *testUpload `json:"logo,omitempty"`
	}

	testNested struct {
		Files []*testUpload `json:"files,omitempty"`
	}

	testInput struct {
		testEmbedded
		Avatar   *testUpload `json:"avatar,omitempty"`
		Nested   *testNested `json:"nested,omitempty"`
		Ignored  *testUpload `json:"-"`
		Untagged *testUpload
		secret   *testUpload // present to check that it is skipped
	}

	// testOpaque marshals itself, so the shape of its JSON - and with it any
	// path into it - cannot be derived from its Go type.
	testOpaque struct {
		Avatar *testUpload
	}

	// testOpaqueText marshals itself to text rather than to JSON, which
	// encoding/json turns into a JSON string.
	testOpaqueText struct {
		Avatar *testUpload
	}

	// testOpaqueContainer marshals itself and holds its uploads behind every
	// container the reachability scan has to look through, including the
	// unexported field a custom marshaler is free to emit.
	testOpaqueContainer struct {
		Files      []*testUpload
		ByName     map[string]*testUpload
		Fixed      [2]*testUpload
		Deep       *testNested
		Data       []byte
		Empty      []*testUpload
		Any        any
		unexported *testUpload // reached by the scan, not by encoding/json
	}

	// testOpaqueByValue holds its upload by value, which the scan always sees
	// as present: a zero-valued upload is a value of the type it looks for.
	testOpaqueByValue struct {
		Avatar testUpload
	}

	// testHiddenIface is an unexported, non-struct type used to check that an
	// anonymous field of an unexported non-struct type is skipped like
	// encoding/json skips it, even when it holds an upload.
	testHiddenIface any

	testWithHiddenAnonymous struct {
		testHiddenIface
		Avatar *testUpload `json:"avatar,omitempty"`
	}

	// testOmitemptyByValue holds its upload by value, so a zero-valued Avatar
	// is indistinguishable from one that was never set. encoding/json ignores
	// omitempty on a struct field and marshals it anyway, so the null it
	// leaves behind is deliberately not claimed by an upload.
	testOmitemptyByValue struct {
		Avatar testUpload `json:"avatar,omitempty"`
	}

	testOmitzeroByValue struct {
		Avatar testUpload `json:"avatar,omitzero"`
	}

	// testTextKey is a map key that names itself through its TextMarshaler,
	// so the key it marshals to cannot be derived from its Go type.
	testTextKey struct {
		Name string
	}

	// testTextIntKey is an integer key with a TextMarshaler, which
	// encoding/json marshals through the marshaler rather than as a number.
	testTextIntKey int

	// testHiddenMap is an unexported, non-struct type embedded by pointer, to
	// check that an anonymous *pointer* to an unexported non-struct type is
	// skipped like encoding/json skips it, the same as testHiddenIface but
	// exercising the branch that dereferences the pointer first.
	testHiddenMap map[string]*testUpload

	testWithHiddenPointerAnonymous struct {
		*testHiddenMap
		Avatar *testUpload `json:"avatar,omitempty"`
	}

	// testEmbeddedPtr is embedded by a non-nil pointer, to check that the
	// anonymous-field flattening dereferences a pointer that actually needs
	// dereferencing, rather than only ever seeing a nil one.
	testEmbeddedPtr struct {
		Logo *testUpload `json:"logo,omitempty"`
	}

	testWithEmbeddedPtr struct {
		*testEmbeddedPtr
		Avatar *testUpload `json:"avatar,omitempty"`
	}

	// testOpaqueCycle marshals itself and holds a value that can cycle back on
	// itself, to check that reachability scanning under a custom marshaler
	// gives up instead of recursing forever.
	testOpaqueCycle struct {
		Data map[string]any
	}
)

func (testOpaqueCycle) MarshalJSON() ([]byte, error) {
	return []byte(`"opaque"`), nil
}

func (testOpaque) MarshalJSON() ([]byte, error) {
	return []byte(`"opaque"`), nil
}

func (testOpaqueText) MarshalText() ([]byte, error) {
	return []byte("opaque"), nil
}

func (testOpaqueContainer) MarshalJSON() ([]byte, error) {
	return []byte(`"opaque"`), nil
}

func (testOpaqueByValue) MarshalJSON() ([]byte, error) {
	return []byte(`"opaque"`), nil
}

func (k testTextKey) MarshalText() ([]byte, error) {
	return []byte("key-" + k.Name), nil
}

func (k testTextIntKey) MarshalText() ([]byte, error) {
	return []byte("int-" + strconv.Itoa(int(k))), nil
}

func TestCollectUploads(t *testing.T) {
	t.Parallel()

	shared := newUpload("shared.png")

	tests := []struct {
		name      string
		variables map[string]any
		// wantPaths holds the paths of every collected upload, in the order
		// the uploads are collected in.
		wantPaths [][]string
		// wantErr, when set, is a substring of the error the collection must
		// fail with.
		wantErr string
	}{
		{
			name:      "no variables",
			variables: nil,
		},
		{
			name:      "no uploads",
			variables: map[string]any{"input": map[string]any{"name": "First Commit"}},
		},
		{
			name: "nil upload stays a plain null",
			variables: map[string]any{
				"input": map[string]any{"avatar": (*testUpload)(nil)},
			},
		},
		{
			name: "upload nested in maps",
			variables: map[string]any{
				"input": map[string]any{"avatar": newUpload("avatar.png")},
			},
			wantPaths: [][]string{{"variables.input.avatar"}},
		},
		{
			name: "upload held by value",
			variables: map[string]any{
				"input": map[string]any{"avatar": *newUpload("avatar.png")},
			},
			wantPaths: [][]string{{"variables.input.avatar"}},
		},
		{
			name: "map keys are visited in sorted order",
			variables: map[string]any{
				"zeta":  newUpload("zeta.png"),
				"alpha": newUpload("alpha.png"),
				"mid":   newUpload("mid.png"),
			},
			wantPaths: [][]string{{"variables.alpha"}, {"variables.mid"}, {"variables.zeta"}},
		},
		{
			name: "integer map keys are named by their decimal form",
			variables: map[string]any{
				"input": map[int]any{10: newUpload("ten.png"), 2: newUpload("two.png")},
			},
			wantPaths: [][]string{{"variables.input.10"}, {"variables.input.2"}},
		},
		{
			name: "unsigned map keys are named by their decimal form",
			variables: map[string]any{
				"input": map[uint8]any{7: newUpload("seven.png")},
			},
			wantPaths: [][]string{{"variables.input.7"}},
		},
		{
			name: "uploads in a list",
			variables: map[string]any{
				"files": []any{newUpload("first.png"), nil, newUpload("third.png")},
			},
			wantPaths: [][]string{{"variables.files.0"}, {"variables.files.2"}},
		},
		{
			name: "uploads in an array",
			variables: map[string]any{
				"files": [2]*testUpload{newUpload("first.png"), newUpload("second.png")},
			},
			wantPaths: [][]string{{"variables.files.0"}, {"variables.files.1"}},
		},
		{
			name:      "one upload used by several variables",
			variables: map[string]any{"logo": shared, "avatar": shared},
			wantPaths: [][]string{{"variables.avatar", "variables.logo"}},
		},
		{
			name: "uploads in struct fields",
			variables: map[string]any{
				"input": &testInput{
					testEmbedded: testEmbedded{Logo: newUpload("logo.png")},
					Avatar:       newUpload("avatar.png"),
					Nested: &testNested{
						Files: []*testUpload{newUpload("nested.png")},
					},
					Ignored:  newUpload("ignored.png"),
					Untagged: newUpload("untagged.png"),
					secret:   newUpload("secret.png"),
				},
			},
			wantPaths: [][]string{
				{"variables.input.logo"},
				{"variables.input.avatar"},
				{"variables.input.nested.files.0"},
				{"variables.input.Untagged"},
			},
		},
		{
			name: "a byte slice is not walked as a list",
			variables: map[string]any{
				"input": map[string]any{"data": []byte("not an upload")},
			},
		},
		{
			name: "upload behind an anonymous unexported non-struct field is left alone",
			variables: map[string]any{
				"input": &testWithHiddenAnonymous{
					testHiddenIface: newUpload("hidden.png"),
					Avatar:          newUpload("avatar.png"),
				},
			},
			wantPaths: [][]string{{"variables.input.avatar"}},
		},
		{
			name: "upload behind an anonymous unexported pointer to a non-struct field is left alone",
			variables: map[string]any{
				"input": &testWithHiddenPointerAnonymous{
					testHiddenMap: &testHiddenMap{"logo": newUpload("hidden.png")},
					Avatar:        newUpload("avatar.png"),
				},
			},
			wantPaths: [][]string{{"variables.input.avatar"}},
		},
		{
			name: "upload behind a non-nil embedded pointer is flattened",
			variables: map[string]any{
				"input": &testWithEmbeddedPtr{
					testEmbeddedPtr: &testEmbeddedPtr{Logo: newUpload("logo.png")},
					Avatar:          newUpload("avatar.png"),
				},
			},
			wantPaths: [][]string{{"variables.input.logo"}, {"variables.input.avatar"}},
		},
		{
			name: "a nil map value is left alone",
			variables: map[string]any{
				"input": map[string]*testUpload(nil),
			},
		},
		{
			name: "an error in one variable stops the walk before the next",
			variables: map[string]any{
				"a": testOpaque{Avatar: newUpload("a.png")},
				"b": newUpload("b.png"),
			},
			wantErr: "variables.a is held by graphql.testOpaque",
		},
		{
			name: "a map key that is neither string, integer, nor self-naming is reported",
			variables: map[string]any{
				"input": map[bool]any{true: newUpload("flag.png")},
			},
			wantErr: "held under a map key of type bool",
		},
		{
			name: "a cyclic value behind a custom marshaler does not overflow the stack",
			variables: map[string]any{
				"input": func() testOpaqueCycle {
					cyclic := map[string]any{}
					cyclic["self"] = cyclic
					return testOpaqueCycle{Data: cyclic}
				}(),
			},
		},
		{
			// encoding/json still marshals the field, since omitempty has no
			// effect on a struct, so the null it writes is left unclaimed
			// rather than pointed at by a file that does not exist.
			name: "zero-valued omitempty upload is left alone",
			variables: map[string]any{
				"input": testOmitemptyByValue{},
			},
		},
		{
			name: "non-zero omitempty upload is still collected",
			variables: map[string]any{
				"input": testOmitemptyByValue{Avatar: *newUpload("avatar.png")},
			},
			wantPaths: [][]string{{"variables.input.avatar"}},
		},
		{
			name: "zero-valued omitzero upload is left alone",
			variables: map[string]any{
				"input": testOmitzeroByValue{},
			},
		},
		{
			name: "non-zero omitzero upload is still collected",
			variables: map[string]any{
				"input": testOmitzeroByValue{Avatar: *newUpload("avatar.png")},
			},
			wantPaths: [][]string{{"variables.input.avatar"}},
		},
		{
			name: "a custom marshaler holding no upload is skipped",
			variables: map[string]any{
				"input": testOpaque{},
			},
		},
		{
			name: "a map key that names itself and holds no upload is skipped",
			variables: map[string]any{
				"input": map[testTextKey]any{{Name: "a"}: "value"},
			},
		},
		{
			name: "an upload behind a custom JSON marshaler is reported",
			variables: map[string]any{
				"input": testOpaque{Avatar: newUpload("avatar.png")},
			},
			wantErr: "variables.input is held by graphql.testOpaque, which marshals itself to JSON",
		},
		{
			name: "an upload behind a custom text marshaler is reported",
			variables: map[string]any{
				"input": testOpaqueText{Avatar: newUpload("avatar.png")},
			},
			wantErr: "variables.input is held by graphql.testOpaqueText, which marshals itself to JSON",
		},
		{
			name: "a custom marshaler holding only empty containers is skipped",
			variables: map[string]any{
				"input": testOpaqueContainer{
					Data:  []byte("bytes are not uploads"),
					Empty: []*testUpload{},
					Deep:  &testNested{},
				},
			},
		},
		{
			name: "an upload behind a slice inside a custom marshaler is reported",
			variables: map[string]any{
				"input": testOpaqueContainer{Files: []*testUpload{newUpload("a.png")}},
			},
			wantErr: "variables.input is held by graphql.testOpaqueContainer",
		},
		{
			name: "an upload behind a map inside a custom marshaler is reported",
			variables: map[string]any{
				"input": testOpaqueContainer{ByName: map[string]*testUpload{"a": newUpload("a.png")}},
			},
			wantErr: "variables.input is held by graphql.testOpaqueContainer",
		},
		{
			name: "an upload behind an array inside a custom marshaler is reported",
			variables: map[string]any{
				"input": testOpaqueContainer{Fixed: [2]*testUpload{nil, newUpload("a.png")}},
			},
			wantErr: "variables.input is held by graphql.testOpaqueContainer",
		},
		{
			name: "an upload behind nested structs inside a custom marshaler is reported",
			variables: map[string]any{
				"input": testOpaqueContainer{Deep: &testNested{Files: []*testUpload{newUpload("a.png")}}},
			},
			wantErr: "variables.input is held by graphql.testOpaqueContainer",
		},
		{
			name: "an upload behind an interface inside a custom marshaler is reported",
			variables: map[string]any{
				"input": testOpaqueContainer{Any: map[string]any{"a": newUpload("a.png")}},
			},
			wantErr: "variables.input is held by graphql.testOpaqueContainer",
		},
		{
			name: "an upload held by value inside a custom marshaler is reported",
			variables: map[string]any{
				"input": testOpaqueByValue{Avatar: *newUpload("a.png")},
			},
			wantErr: "variables.input is held by graphql.testOpaqueByValue",
		},
		{
			name: "an upload behind an unexported field inside a custom marshaler is reported",
			variables: map[string]any{
				"input": testOpaqueContainer{unexported: newUpload("a.png")},
			},
			wantErr: "variables.input is held by graphql.testOpaqueContainer",
		},
		{
			name: "an upload behind a map key that names itself is reported",
			variables: map[string]any{
				"input": map[testTextKey]any{{Name: "a"}: newUpload("avatar.png")},
			},
			wantErr: "held under a map key of type graphql.testTextKey",
		},
		{
			name: "an upload behind an integer map key that names itself is reported",
			variables: map[string]any{
				"input": map[testTextIntKey]any{1: newUpload("avatar.png")},
			},
			wantErr: "held under a map key of type graphql.testTextIntKey",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// WHEN the uploads are collected from the variables
			refs, err := CollectUploads[testUpload](tt.variables)

			// THEN the collection fails when a path cannot be derived
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
				assert.Nil(t, refs)
				return
			}

			// AND every upload is found once, with the paths it occupies
			require.NoError(t, err)

			paths := make([][]string, 0, len(refs))
			for _, ref := range refs {
				paths = append(paths, ref.Paths)
			}
			assert.Equal(t, tt.wantPaths, nilIfEmpty(paths))

			// AND every path resolves to a null in the marshaled query, which
			// is what GitLab substitutes the uploaded file into
			operations, err := json.Marshal(map[string]any{"variables": tt.variables})
			require.NoError(t, err)

			var decoded any
			require.NoError(t, json.Unmarshal(operations, &decoded))

			for _, ref := range refs {
				for _, path := range ref.Paths {
					value, ok := resolveJSONPath(decoded, path)
					assert.True(t, ok, "path %q does not resolve in %s", path, operations)
					assert.Nil(t, value, "path %q is not null in %s", path, operations)
				}
			}
		})
	}
}

// TestCollectUploads_EveryPathResolves marshals a query holding uploads in
// every shape the collector supports and checks that the paths it returned
// name exactly the nulls the query marshals to. It is the invariant the
// multipart map field depends on: a path that does not resolve, or a null the
// map does not point at, makes GitLab reject the request. Any change to the
// walk that stops matching encoding/json fails here.
func TestCollectUploads_EveryPathResolves(t *testing.T) {
	t.Parallel()

	// GIVEN variables holding uploads across maps, slices, structs, embedded
	// structs, pointers and integer-keyed maps
	shared := newUpload("shared.png")
	variables := map[string]any{
		"input": &testInput{
			testEmbedded: testEmbedded{Logo: shared},
			Avatar:       newUpload("avatar.png"),
			Nested:       &testNested{Files: []*testUpload{newUpload("a.png"), newUpload("b.png")}},
			Untagged:     shared,
		},
		"byValue": map[string]any{"avatar": *newUpload("value.png")},
		"list":    []any{newUpload("list.png"), map[string]any{"nested": newUpload("deep.png")}},
		"numbered": map[int]any{
			3: newUpload("three.png"),
			1: newUpload("one.png"),
		},
		"untouched": map[string]any{"name": "First Commit", "count": 3},
	}

	// WHEN the uploads are collected and the query is marshaled
	refs, err := CollectUploads[testUpload](variables)
	require.NoError(t, err)

	operations, err := json.Marshal(map[string]any{"variables": variables})
	require.NoError(t, err)

	var decoded any
	require.NoError(t, json.Unmarshal(operations, &decoded))

	// THEN every collected path resolves to a null in the marshaled query
	collected := make(map[string]bool)
	for _, ref := range refs {
		for _, path := range ref.Paths {
			value, ok := resolveJSONPath(decoded, path)
			require.True(t, ok, "path %q does not resolve in %s", path, operations)
			require.Nil(t, value, "path %q is not null in %s", path, operations)
			collected[path] = true
		}
	}

	// AND no null in the marshaled query is left without a path pointing at
	// it, which would send a query with an upload GitLab never fills
	for _, path := range nullPaths(decoded, "") {
		assert.True(t, collected[path], "null at %q has no upload pointing at it in %s", path, operations)
	}
}

func TestCollectUploads_Cycle(t *testing.T) {
	t.Parallel()

	// GIVEN variables that hold themselves
	variables := map[string]any{"input": map[string]any{}}
	variables["input"].(map[string]any)["self"] = variables

	// WHEN the uploads are collected
	_, err := CollectUploads[testUpload](variables)

	// THEN the walk stops instead of running out of stack
	require.Error(t, err)
	assert.Contains(t, err.Error(), "nested too deeply")
}

func TestBuildMultipartBody(t *testing.T) {
	t.Parallel()

	// GIVEN operations and two files, one of them filling two variables
	operations := []byte(`{"query":"mutation {}","variables":{"a":null,"b":null,"c":null}}`)
	files := []File{
		{
			Filename:    `we"ird\name.png`,
			ContentType: "image/png",
			Content:     []byte("first"),
			Paths:       []string{"variables.a", "variables.b"},
		},
		{
			Filename:    "second.txt",
			ContentType: "text/plain",
			Content:     []byte("second"),
			Paths:       []string{"variables.c"},
		},
	}

	// WHEN the body is built
	body, contentType, err := BuildMultipartBody(operations, files)
	require.NoError(t, err)

	// THEN it parses back as a multipart body carrying the operations, the
	// map pointing each part at its paths, and one part per file
	_, params, err := mime.ParseMediaType(contentType)
	require.NoError(t, err)
	require.Contains(t, params, "boundary")

	reader := multipart.NewReader(strings.NewReader(string(body)), params["boundary"])

	fields := make(map[string]string)
	type part struct {
		filename    string
		contentType string
		content     string
	}
	parts := make(map[string]part)

	for {
		p, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		require.NoError(t, err)

		content, err := io.ReadAll(p)
		require.NoError(t, err)

		if p.FileName() == "" {
			fields[p.FormName()] = string(content)
			continue
		}
		parts[p.FormName()] = part{
			filename:    p.FileName(),
			contentType: p.Header.Get("Content-Type"),
			content:     string(content),
		}
	}

	assert.JSONEq(t, string(operations), fields["operations"])
	assert.JSONEq(t, `{"0":["variables.a","variables.b"],"1":["variables.c"]}`, fields["map"])

	assert.Equal(t, part{`we"ird\name.png`, "image/png", "first"}, parts["0"])
	assert.Equal(t, part{"second.txt", "text/plain", "second"}, parts["1"])
}

func TestBuildMultipartBody_NoFiles(t *testing.T) {
	t.Parallel()

	// WHEN a body is built without files
	body, contentType, err := BuildMultipartBody([]byte(`{"query":"{}"}`), nil)

	// THEN it holds an empty map field rather than failing
	require.NoError(t, err)
	assert.Contains(t, contentType, "multipart/form-data")
	assert.Contains(t, string(body), `{}`)
}

// spyWriter records how many bytes a write sequence produces, without ever
// failing, so a following limitedWriter can be sized to let that exact
// sequence through and fail on whatever comes right after it. Measuring
// rather than hardcoding the count keeps the tests below independent of how
// many individual Write calls mime/multipart happens to make internally,
// which is not part of its documented behavior.
type spyWriter struct{ n int }

func (w *spyWriter) Write(p []byte) (int, error) {
	w.n += len(p)
	return len(p), nil
}

// limitedWriter accepts writes up to limit bytes and rejects the first one
// that would exceed it.
type limitedWriter struct {
	limit   int
	written int
}

var errWriteLimitExceeded = errors.New("write limit exceeded")

func (w *limitedWriter) Write(p []byte) (int, error) {
	if w.written+len(p) > w.limit {
		return 0, errWriteLimitExceeded
	}
	w.written += len(p)
	return len(p), nil
}

// TestBuildMultipartBody_Errors drives writeMultipartBody - the function
// BuildMultipartBody itself delegates to - with a destination writer sized to
// reject the write immediately after a specific step, so each of
// BuildMultipartBody's failure branches is exercised through the exact code
// path it runs in production, rather than through a copy of it.
func TestBuildMultipartBody_Errors(t *testing.T) {
	t.Parallel()

	operations := []byte(`{"query":"mutation {}","variables":{"a":null}}`)
	fileMapJSON := []byte(`{"0":["variables.a"]}`)
	files := []File{{Filename: "a.png", ContentType: "image/png", Content: []byte("data"), Paths: []string{"variables.a"}}}

	tests := []struct {
		name string
		// limit is measured by running the steps that must succeed against a
		// spyWriter, so it stays correct however many bytes mime/multipart
		// happens to write for them.
		limit   func(t *testing.T) int
		wantErr string
	}{
		{
			name:    "operations field",
			limit:   func(*testing.T) int { return 0 },
			wantErr: "failed to write GraphQL operations field",
		},
		{
			name: "map field",
			limit: func(t *testing.T) int {
				spy := &spyWriter{}
				require.NoError(t, writeOperationsField(multipart.NewWriter(spy), operations))
				return spy.n
			},
			wantErr: "failed to write GraphQL upload map field",
		},
		{
			name: "file part header",
			limit: func(t *testing.T) int {
				spy := &spyWriter{}
				w := multipart.NewWriter(spy)
				require.NoError(t, writeOperationsField(w, operations))
				require.NoError(t, writeMapField(w, fileMapJSON))
				return spy.n
			},
			wantErr: `failed to create GraphQL file part for "a.png"`,
		},
		{
			name: "file part content",
			limit: func(t *testing.T) int {
				spy := &spyWriter{}
				w := multipart.NewWriter(spy)
				require.NoError(t, writeOperationsField(w, operations))
				require.NoError(t, writeMapField(w, fileMapJSON))
				_, err := createFilePart(w, 0, files[0])
				require.NoError(t, err)
				return spy.n
			},
			wantErr: `failed to write GraphQL file part for "a.png"`,
		},
		{
			name: "close",
			limit: func(t *testing.T) int {
				spy := &spyWriter{}
				w := multipart.NewWriter(spy)
				require.NoError(t, writeOperationsField(w, operations))
				require.NoError(t, writeMapField(w, fileMapJSON))
				require.NoError(t, writeFilePart(w, 0, files[0]))
				return spy.n
			},
			wantErr: "failed to close GraphQL multipart body",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// GIVEN a writer that accepts exactly the bytes the steps before
			// the one under test need, and rejects the next one

			// WHEN the body is written
			_, err := writeMultipartBody(&limitedWriter{limit: tt.limit(t)}, operations, fileMapJSON, files)

			// THEN the failing step's own error is reported
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func nilIfEmpty(paths [][]string) [][]string {
	if len(paths) == 0 {
		return nil
	}
	return paths
}

// resolveJSONPath resolves a path of the form used by the multipart request
// specification's map field, such as "variables.input.files.0", against
// decoded JSON.
func resolveJSONPath(doc any, path string) (any, bool) {
	current := doc

	for segment := range strings.SplitSeq(path, ".") {
		switch node := current.(type) {
		case map[string]any:
			value, ok := node[segment]
			if !ok {
				return nil, false
			}
			current = value
		case []any:
			i, err := strconv.Atoi(segment)
			if err != nil || i < 0 || i >= len(node) {
				return nil, false
			}
			current = node[i]
		default:
			return nil, false
		}
	}

	return current, true
}

// nullPaths returns the path of every null in decoded JSON, in the same form
// resolveJSONPath takes.
func nullPaths(doc any, path string) []string {
	switch node := doc.(type) {
	case nil:
		return []string{path}
	case map[string]any:
		var paths []string
		for key, value := range node {
			paths = append(paths, nullPaths(value, join(path, key))...)
		}
		return paths
	case []any:
		var paths []string
		for i, value := range node {
			paths = append(paths, nullPaths(value, join(path, strconv.Itoa(i)))...)
		}
		return paths
	default:
		return nil
	}
}

func join(path, segment string) string {
	if path == "" {
		return segment
	}
	return fmt.Sprintf("%s.%s", path, segment)
}
