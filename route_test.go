package gitlab

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNormalizeTemplate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		template string
		want     string
	}{
		{name: "no parameters", template: "merge_requests", want: "/merge_requests"},
		{name: "leading slash is optional", template: "/user", want: "/user"},
		{name: "string parameter", template: "projects/%s/issues", want: "/projects/:id/issues"},
		{name: "integer parameter", template: "runners/%d", want: "/runners/:id"},
		{name: "value parameter", template: "projects/%v/foo", want: "/projects/:id/foo"},
		{
			name:     "several parameters",
			template: "projects/%s/merge_requests/%d/notes/%d",
			want:     "/projects/:id/merge_requests/:id/notes/:id",
		},
		{
			// The suffix is an optional archive format, so the literal part
			// still identifies the route.
			name:     "parameter embedded in a segment",
			template: "projects/%s/repository/archive%s",
			want:     "/projects/:id/repository/archive",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := normalizeTemplate(tt.template)

			assert.Equal(t, tt.want, got)
			assert.NotContains(t, got, "%", "no formatting verb may survive normalization")
		})
	}
}

// newTestMatcher builds a matcher over the given templates, so matching can be
// exercised independently of which routes the package happens to register.
func newTestMatcher(t *testing.T, templates ...string) *routeNode {
	t.Helper()

	root := &routeNode{}
	for _, tmpl := range templates {
		root.insert(Route{path: normalizeTemplate(tmpl)})
	}
	return root
}

func TestRouteNodeMatch(t *testing.T) {
	t.Parallel()

	templates := []string{
		"merge_requests",
		"projects/%s/issues",
		"projects/%s/merge_requests/%d/notes",
		"projects/%s/repository/branches",
		"users/%s/keys",
	}

	tests := []struct {
		name string
		path string
		want string
		ok   bool
	}{
		{name: "no parameters", path: "merge_requests", want: "/merge_requests", ok: true},
		{
			name: "numeric identifier",
			path: "projects/278964/issues",
			want: "/projects/:id/issues",
			ok:   true,
		},
		{
			name: "encoded project path",
			path: "projects/gitlab-org%2Fcli/issues",
			want: "/projects/:id/issues",
			ok:   true,
		},
		{
			name: "several parameters",
			path: "projects/1/merge_requests/2/notes",
			want: "/projects/:id/merge_requests/:id/notes",
			ok:   true,
		},
		{
			// A literal segment wins over the parameter branch, so a username
			// cannot be mistaken for a route noun.
			name: "identifier that looks like a noun",
			path: "users/some-username/keys",
			want: "/users/:id/keys",
			ok:   true,
		},
		{
			name: "literal preferred over parameter",
			path: "projects/1/repository/branches",
			want: "/projects/:id/repository/branches",
			ok:   true,
		},
		{name: "case insensitive", path: "Projects/1/Issues", want: "/projects/:id/issues", ok: true},
		{name: "unknown endpoint", path: "projects/1/not_a_real_resource", ok: false},
		{name: "prefix of a known route", path: "projects/1", ok: false},
	}

	matcher := newTestMatcher(t, templates...)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, ok := matcher.match(splitPath(tt.path))

			assert.Equal(t, tt.ok, ok)
			assert.Equal(t, tt.want, got.String())
		})
	}
}

func TestRouteRegistersAndReturnsTemplateUnchanged(t *testing.T) {
	t.Parallel()

	// GIVEN a template registered through route
	template := route("test_only/%s/registration_check")

	// THEN it is returned unchanged, so it can still be used as a format string
	require.Equal(t, "test_only/%s/registration_check", template)

	// AND it is reported by the registry in its normalized form. Routes reads
	// the registry directly, so this does not freeze the matcher before the
	// package's own routes have registered.
	var registered bool
	for _, r := range Routes() {
		if r.String() == "/test_only/:id/registration_check" {
			registered = true
		}
	}
	assert.True(t, registered, "route must register the template")
}

func TestMatchRouteRejectsEmptyPaths(t *testing.T) {
	t.Parallel()

	for _, path := range []string{"", "/"} {
		_, ok := MatchRoute(path)
		assert.False(t, ok, "path %q must not match", path)
	}
}
