//
// Copyright 2021, Igor Varavko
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
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// wantPlanLimit is what testdata/get_plan_limits.json decodes into. Every
// limit has a value of its own, so a field reading another limit's key fails.
func wantPlanLimit() *PlanLimit {
	return &PlanLimit{
		CIInstanceLevelVariables:         25,
		CIPipelineSize:                   2000,
		CIActiveJobs:                     600,
		CIProjectSubscriptions:           2,
		CIPipelineSchedules:              10,
		CINeedsSizeLimit:                 50,
		CIRegisteredGroupRunners:         1000,
		CIRegisteredProjectRunners:       1100,
		DotenvSize:                       5120,
		DotenvVariables:                  20,
		CargoMaxFileSize:                 5368709120,
		ConanMaxFileSize:                 3221225472,
		EnforcementLimit:                 15000,
		GenericPackagesMaxFileSize:       5368709121,
		HelmMaxFileSize:                  5242880,
		MavenMaxFileSize:                 3221225473,
		NotificationLimit:                14000,
		NPMMaxFileSize:                   524288000,
		NugetMaxFileSize:                 524288001,
		MaxPipelinesPerMergeTrain:        15,
		PipelineHierarchySize:            900,
		PyPiMaxFileSize:                  3221225474,
		ServiceDeskOutboundEmailsPerHour: 100,
		ServiceDeskOutboundEmailsPerDay:  700,
		TerraformModuleMaxFileSize:       1073741824,
		StorageSizeLimit:                 13000,
		WebHookCalls:                     500,
		WebHookCallsLow:                  400,
		WebHookCallsMid:                  450,
		LimitsHistory: PlanLimitsHistory{
			EnforcementLimit: []PlanLimitHistoryEntry{
				{UserID: 1, Username: "root", Timestamp: 1686909124, Value: 5},
				{UserID: 2, Username: "admin", Timestamp: 1686909200, Value: 15000},
			},
			NotificationLimit: []PlanLimitHistoryEntry{
				{UserID: 2, Username: "admin", Timestamp: 1686909300, Value: 14000},
			},
			StorageSizeLimit: []PlanLimitHistoryEntry{
				{UserID: 1, Username: "root", Timestamp: 1686909400, Value: 13000},
			},
			DashboardLimitEnabledAt: []PlanLimitHistoryEntry{
				{UserID: 1, Username: "root", Timestamp: 1686909500, Value: 1686909500},
			},
		},
	}
}

func TestGetCurrentPlanLimits(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN an instance that answers with every limit of the default plan and
	// the history of the limits it records
	mux.HandleFunc("/api/v4/application/plan_limits", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testParam(t, r, "plan_name", "default")
		mustWriteHTTPResponse(t, w, "testdata/get_plan_limits.json")
	})

	// WHEN getting the limits of the default plan
	opt := &GetCurrentPlanLimitsOptions{
		PlanName: new("default"),
	}
	planlimit, _, err := client.PlanLimits.GetCurrentPlanLimits(opt)
	require.NoError(t, err)

	// THEN every limit and every history entry is decoded
	assert.Equal(t, wantPlanLimit(), planlimit)
}

func TestChangePlanLimits(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN an instance that accepts every limit of a plan
	mux.HandleFunc("/api/v4/application/plan_limits", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		testBodyJSON(t, r, map[string]any{
			"plan_name":                             "default",
			"ci_instance_level_variables":           float64(30),
			"ci_pipeline_size":                      float64(0),
			"ci_active_jobs":                        float64(700),
			"ci_project_subscriptions":              float64(3),
			"ci_pipeline_schedules":                 float64(21),
			"ci_needs_size_limit":                   float64(60),
			"ci_registered_group_runners":           float64(1200),
			"ci_registered_project_runners":         float64(1300),
			"dotenv_size":                           float64(6144),
			"dotenv_variables":                      float64(40),
			"cargo_max_file_size":                   float64(5368709122),
			"conan_max_file_size":                   float64(3221225475),
			"enforcement_limit":                     float64(16000),
			"generic_packages_max_file_size":        float64(5368709123),
			"helm_max_file_size":                    float64(5242881),
			"maven_max_file_size":                   float64(3221225476),
			"notification_limit":                    float64(15500),
			"npm_max_file_size":                     float64(524288002),
			"nuget_max_file_size":                   float64(524288003),
			"max_pipelines_per_merge_train":         float64(35),
			"pipeline_hierarchy_size":               float64(850),
			"pypi_max_file_size":                    float64(3221225477),
			"service_desk_outbound_emails_per_hour": float64(150),
			"service_desk_outbound_emails_per_day":  float64(800),
			"terraform_module_max_file_size":        float64(1073741825),
			"storage_size_limit":                    float64(14500),
			"web_hook_calls":                        float64(550),
			"web_hook_calls_low":                    float64(410),
			"web_hook_calls_mid":                    float64(460),
		})
		mustWriteHTTPResponse(t, w, "testdata/get_plan_limits.json")
	})

	// WHEN changing every limit of the default plan, one of them to 0
	opt := &ChangePlanLimitOptions{
		PlanName:                         new("default"),
		CIInstanceLevelVariables:         new(int64(30)),
		CIPipelineSize:                   new(int64(0)),
		CIActiveJobs:                     new(int64(700)),
		CIProjectSubscriptions:           new(int64(3)),
		CIPipelineSchedules:              new(int64(21)),
		CINeedsSizeLimit:                 new(int64(60)),
		CIRegisteredGroupRunners:         new(int64(1200)),
		CIRegisteredProjectRunners:       new(int64(1300)),
		DotenvSize:                       new(int64(6144)),
		DotenvVariables:                  new(int64(40)),
		CargoMaxFileSize:                 new(int64(5368709122)),
		ConanMaxFileSize:                 new(int64(3221225475)),
		EnforcementLimit:                 new(int64(16000)),
		GenericPackagesMaxFileSize:       new(int64(5368709123)),
		HelmMaxFileSize:                  new(int64(5242881)),
		MavenMaxFileSize:                 new(int64(3221225476)),
		NotificationLimit:                new(int64(15500)),
		NPMMaxFileSize:                   new(int64(524288002)),
		NugetMaxFileSize:                 new(int64(524288003)),
		MaxPipelinesPerMergeTrain:        new(int64(35)),
		PipelineHierarchySize:            new(int64(850)),
		PyPiMaxFileSize:                  new(int64(3221225477)),
		ServiceDeskOutboundEmailsPerHour: new(int64(150)),
		ServiceDeskOutboundEmailsPerDay:  new(int64(800)),
		TerraformModuleMaxFileSize:       new(int64(1073741825)),
		StorageSizeLimit:                 new(int64(14500)),
		WebHookCalls:                     new(int64(550)),
		WebHookCallsLow:                  new(int64(410)),
		WebHookCallsMid:                  new(int64(460)),
	}
	planlimit, _, err := client.PlanLimits.ChangePlanLimits(opt)
	require.NoError(t, err)

	// THEN every limit is sent, the one set to 0 included, and the answer is
	// decoded
	assert.Equal(t, wantPlanLimit(), planlimit)
}

func TestChangePlanLimits_SendsOnlyTheLimitsSet(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN an instance that accepts a change to one limit of a plan
	mux.HandleFunc("/api/v4/application/plan_limits", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		testBodyJSON(t, r, map[string]any{
			"plan_name":             "default",
			"ci_pipeline_schedules": float64(21),
		})
		mustWriteHTTPResponse(t, w, "testdata/get_plan_limits.json")
	})

	// WHEN changing only the pipeline schedules limit of the default plan
	opt := &ChangePlanLimitOptions{
		PlanName:            new("default"),
		CIPipelineSchedules: new(int64(21)),
	}
	_, _, err := client.PlanLimits.ChangePlanLimits(opt)

	// THEN the request succeeds, and its body carried the plan name and that
	// limit alone
	require.NoError(t, err)
}
