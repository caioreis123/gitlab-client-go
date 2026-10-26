package gitlab

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProtectedPackagesService_ListPackageProtectionRules(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/packages/protection/rules", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `
			[
			  {
				"id": 1,
				"project_id": 1,
				"package_name_pattern": "@my-scope/my-package-*",
				"package_type": "npm",
				"minimum_access_level_for_delete": "owner",
				"minimum_access_level_for_push": "maintainer"
			  }
			]
		`)
	})

	want := []*PackageProtectionRule{{
		ID:                          1,
		ProjectID:                   1,
		PackageNamePattern:          "@my-scope/my-package-*",
		PackageType:                 "npm",
		MinimumAccessLevelForDelete: "owner",
		MinimumAccessLevelForPush:   "maintainer",
	}}

	rules, resp, err := client.ProtectedPackages.ListPackageProtectionRules(1, nil)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Equal(t, want, rules)
}

func TestProtectedPackagesService_CreatePackageProtectionRules(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/packages/protection/rules", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		fmt.Fprint(w, `
			{
				"id": 1,
				"project_id": 1,
				"package_name_pattern": "@my-scope/my-package-*",
				"package_type": "npm",
				"minimum_access_level_for_delete": "owner",
				"minimum_access_level_for_push": "maintainer"
			}
		`)
	})

	want := &PackageProtectionRule{
		ID:                          1,
		ProjectID:                   1,
		PackageNamePattern:          "@my-scope/my-package-*",
		PackageType:                 "npm",
		MinimumAccessLevelForDelete: "owner",
		MinimumAccessLevelForPush:   "maintainer",
	}

	opts := &CreatePackageProtectionRulesOptions{
		PackageNamePattern:          new("@my-scope/my-package-*"),
		PackageType:                 new("npm"),
		MinimumAccessLevelForDelete: NewNullableWithValue(ProtectionRuleAccessLevelMaintainer),
		MinimumAccessLevelForPush:   NewNullableWithValue(ProtectionRuleAccessLevelOwner),
	}

	rule, resp, err := client.ProtectedPackages.CreatePackageProtectionRules(1, opts)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Equal(t, want, rule)
}

func TestProtectedPackagesService_UpdatePackageProtectionRules(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/packages/protection/rules/123", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPatch)
		fmt.Fprint(w, `
			{
				"id": 123,
				"project_id": 1,
				"package_name_pattern": "@my-scope/my-package-updated",
				"package_type": "npm",
				"minimum_access_level_for_delete": "owner",
				"minimum_access_level_for_push": "owner"
			}
		`)
	})

	want := &PackageProtectionRule{
		ID:                          123,
		ProjectID:                   1,
		PackageNamePattern:          "@my-scope/my-package-updated",
		PackageType:                 "npm",
		MinimumAccessLevelForDelete: "owner",
		MinimumAccessLevelForPush:   "owner",
	}

	opts := &UpdatePackageProtectionRulesOptions{
		PackageNamePattern:        new("@my-scope/my-package-updated"),
		MinimumAccessLevelForPush: NewNullableWithValue(ProtectionRuleAccessLevelOwner),
	}

	rule, resp, err := client.ProtectedPackages.UpdatePackageProtectionRules(1, int64(123), opts)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Equal(t, want, rule)
}

func TestProtectedPackagesService_UpdatePackageProtectionRulesWithNullValues(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/packages/protection/rules/123", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPatch)
		testJSONBody(t, r, `{
			"package_name_pattern": "@my-scope/my-package-updated",
			"package_type": "npm",
			"minimum_access_level_for_delete": null,
			"minimum_access_level_for_push": null
		}`)

		fmt.Fprint(w, `
			{
				"id": 123,
				"project_id": 1,
				"package_name_pattern": "@my-scope/my-package-updated",
				"package_type": "npm",
				"minimum_access_level_for_delete": "maintainer",
				"minimum_access_level_for_push": "developer"
			}
		`)
	})

	want := &PackageProtectionRule{
		ID:                          123,
		ProjectID:                   1,
		PackageNamePattern:          "@my-scope/my-package-updated",
		PackageType:                 "npm",
		MinimumAccessLevelForDelete: "maintainer",
		MinimumAccessLevelForPush:   "developer",
	}

	opts := &UpdatePackageProtectionRulesOptions{
		PackageNamePattern:          new("@my-scope/my-package-updated"),
		PackageType:                 new("npm"),
		MinimumAccessLevelForPush:   NewNullNullable[ProtectionRuleAccessLevel](),
		MinimumAccessLevelForDelete: NewNullNullable[ProtectionRuleAccessLevel](),
	}

	rule, resp, err := client.ProtectedPackages.UpdatePackageProtectionRules(1, int64(123), opts)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Equal(t, want, rule)
}

func TestProtectedPackagesService_UpdatePackageProtectionRulesOmitsUnsetFields(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN: An update that changes only the minimum access level for push
	opts := &UpdatePackageProtectionRulesOptions{
		MinimumAccessLevelForPush: NewNullableWithValue(ProtectionRuleAccessLevelOwner),
	}

	mux.HandleFunc("/api/v4/projects/1/packages/protection/rules/123", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPatch)
		// THEN: The body carries that field alone, and neither the pattern
		// nor the type as null, which GitLab would read as blank
		testBodyJSON(t, r, map[string]any{
			"minimum_access_level_for_push": "owner",
		})

		fmt.Fprint(w, `
			{
				"id": 123,
				"project_id": 1,
				"package_name_pattern": "@my-scope/my-package-*",
				"package_type": "npm",
				"minimum_access_level_for_delete": "owner",
				"minimum_access_level_for_push": "owner"
			}
		`)
	})

	// WHEN: The rule is updated
	rule, resp, err := client.ProtectedPackages.UpdatePackageProtectionRules(1, int64(123), opts)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Equal(t, "@my-scope/my-package-*", rule.PackageNamePattern)
}

func TestProtectedPackagesService_DeletePackageProtectionRules(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/packages/protection/rules/123", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
		w.WriteHeader(http.StatusNoContent)
	})

	resp, err := client.ProtectedPackages.DeletePackageProtectionRules(1, int64(123))
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Equal(t, http.StatusNoContent, resp.StatusCode)

	resp, err = client.ProtectedPackages.DeletePackageProtectionRules(1.23, int64(123))
	require.ErrorIs(t, err, ErrInvalidIDType)
	require.Nil(t, resp)

	resp, err = client.ProtectedPackages.DeletePackageProtectionRules(1, int64(123), errorOption)
	require.ErrorIs(t, err, errRequestOptionFunc)
	require.Nil(t, resp)

	resp, err = client.ProtectedPackages.DeletePackageProtectionRules(7, int64(123))
	require.Error(t, err)
	require.Equal(t, http.StatusNotFound, resp.StatusCode)
}
