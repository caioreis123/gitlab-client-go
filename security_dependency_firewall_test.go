package gitlab

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSecurityDependencyFirewallService_EvaluatePackage(t *testing.T) {
	t.Parallel()
	// GIVEN a project whose Dependency Firewall blocks a package
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/dependency_firewall/evaluate", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		testBodyJSON(t, r, map[string]string{
			"ecosystem": "npm",
			"name":      "left-pad",
			"version":   "1.3.0",
		})
		mustWriteJSONResponse(t, w, map[string]any{
			"outcome": "blocked",
			"reason":  "Package 'left-pad' violates 'deny-mit' policy",
		})
	})

	// WHEN a package coordinate is evaluated
	eval, resp, err := client.SecurityDependencyFirewall.EvaluatePackage(1, &EvaluatePackageOptions{
		Ecosystem: DependencyFirewallEcosystemNPM,
		Name:      "left-pad",
		Version:   "1.3.0",
	})

	// THEN the blocked outcome and reason are returned
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	require.NotNil(t, eval)
	assert.Equal(t, DependencyFirewallOutcomeBlocked, eval.Outcome)
	assert.Equal(t, Ptr("Package 'left-pad' violates 'deny-mit' policy"), eval.Reason)
}

func TestSecurityDependencyFirewallService_EvaluatePackage_warned(t *testing.T) {
	t.Parallel()
	// GIVEN a project whose matching Dependency Firewall policy is in warn mode
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/dependency_firewall/evaluate", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		testBodyJSON(t, r, map[string]string{
			"ecosystem": "maven",
			"name":      "com.example:trivial-lib",
			"version":   "1.0.0",
		})
		mustWriteJSONResponse(t, w, map[string]any{
			"outcome": "warned",
			"reason":  "Package 'com.example:trivial-lib' violates 'warn-gpl' policy",
		})
	})

	// WHEN a Maven coordinate is evaluated
	eval, _, err := client.SecurityDependencyFirewall.EvaluatePackage(1, &EvaluatePackageOptions{
		Ecosystem: DependencyFirewallEcosystemMaven,
		Name:      "com.example:trivial-lib",
		Version:   "1.0.0",
	})

	// THEN the warned outcome and reason are returned
	require.NoError(t, err)
	require.NotNil(t, eval)
	assert.Equal(t, DependencyFirewallOutcomeWarned, eval.Outcome)
	assert.Equal(t, Ptr("Package 'com.example:trivial-lib' violates 'warn-gpl' policy"), eval.Reason)
}

func TestSecurityDependencyFirewallService_EvaluatePackage_stringProjectID(t *testing.T) {
	t.Parallel()
	// GIVEN a project addressed by its URL-encoded path
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/group%2Fproject/dependency_firewall/evaluate", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		mustWriteJSONResponse(t, w, map[string]any{"outcome": "allowed", "reason": nil})
	})

	// WHEN evaluated with a string project ID
	eval, _, err := client.SecurityDependencyFirewall.EvaluatePackage("group/project", &EvaluatePackageOptions{
		Ecosystem: DependencyFirewallEcosystemNPM,
		Name:      "left-pad",
		Version:   "1.3.0",
	})

	// THEN the allowed outcome is returned, carrying no reason
	require.NoError(t, err)
	require.NotNil(t, eval)
	assert.Equal(t, DependencyFirewallOutcomeAllowed, eval.Outcome)
	assert.Nil(t, eval.Reason)
}
