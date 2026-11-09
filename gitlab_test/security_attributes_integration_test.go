//go:build integration

package gitlab_test

import (
	"fmt"
	"math"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gitlab "gitlab.com/gitlab-org/api/client-go/v3"
)

func TestSecurityAttributeLifeCycle(t *testing.T) {
	t.Parallel()

	client := SetupIntegrationClient(t)
	SkipIfNotUltimate(t, client)

	// GIVEN a test group, a project in it, and a security category in the
	// group
	group := CreateTestGroup(t, client)
	project := CreateTestProjectWithOptions(t, client, &gitlab.CreateProjectOptions{
		Name:        new(fmt.Sprintf("project%d", time.Now().UnixNano())),
		NamespaceID: new(group.ID),
	})
	category := CreateTestSecurityCategory(t, client, group.ID)

	// STEP 1: Create security attributes
	// WHEN creating two attributes in the category
	attributes, _, err := client.SecurityAttributes.CreateSecurityAttributes(group.ID, category.ID, &gitlab.CreateSecurityAttributesOptions{
		Attributes: new([]gitlab.SecurityAttributeInput{
			{Name: new("Internal"), Description: new("Used inside the company"), Color: new("#ff0000")},
			{Name: new("External"), Description: new("Exposed to customers"), Color: new("#00ff00")},
		}),
	})
	require.NoError(t, err, "CreateSecurityAttributes failed")
	require.Len(t, attributes, 2)

	byName := make(map[string]*gitlab.SecurityAttribute, len(attributes))
	for _, a := range attributes {
		byName[a.Name] = a
	}
	internal, external := byName["Internal"], byName["External"]
	require.NotNil(t, internal, "attribute Internal not returned")
	require.NotNil(t, external, "attribute External not returned")

	// THEN the attributes should have the provided fields set correctly
	assert.NotZero(t, internal.ID, "Field: ID")
	assert.Equal(t, "Used inside the company", internal.Description, "Field: Description")
	assert.Equal(t, "#ff0000", strings.ToLower(internal.Color), "Field: Color")
	assert.Equal(t, gitlab.SecurityCategoryEditableStateEditable, internal.EditableState, "Field: EditableState")
	require.NotNil(t, internal.SecurityCategory, "Field: SecurityCategory")
	assert.Equal(t, category.ID, internal.SecurityCategory.ID, "Field: SecurityCategory.ID")
	assert.Equal(t, "Exposed to customers", external.Description, "Field: Description")
	assert.Equal(t, "#00ff00", strings.ToLower(external.Color), "Field: Color")

	// STEP 2: Update a security attribute
	// WHEN updating one attribute with new values
	updatedAttribute, _, err := client.SecurityAttributes.UpdateSecurityAttribute(internal.ID, &gitlab.UpdateSecurityAttributeOptions{
		Name:        new("Confidential"),
		Description: new("Updated description"),
		Color:       new("#0000ff"),
	})
	require.NoError(t, err, "UpdateSecurityAttribute failed")
	require.NotNil(t, updatedAttribute)

	// THEN the attribute should have the updated fields set correctly
	assert.Equal(t, internal.ID, updatedAttribute.ID, "Field: ID")
	assert.Equal(t, "Confidential", updatedAttribute.Name, "Field: Name")
	assert.Equal(t, "Updated description", updatedAttribute.Description, "Field: Description")
	assert.Equal(t, "#0000ff", strings.ToLower(updatedAttribute.Color), "Field: Color")

	// STEP 3: Add the attributes to the project
	// WHEN adding both attributes to the project
	added, _, err := client.SecurityAttributes.ProjectUpdateSecurityAttribute(project.ID, &gitlab.ProjectUpdateSecurityAttributeOptions{
		AddAttributeIDs: new([]int64{internal.ID, external.ID}),
	})
	require.NoError(t, err, "ProjectUpdateSecurityAttribute (add) failed")
	require.NotNil(t, added)

	// THEN GitLab should report both as added
	assert.Equal(t, int64(2), added.AddedCount, "Field: AddedCount")
	assert.Zero(t, added.RemovedCount, "Field: RemovedCount")

	// STEP 4: Remove an attribute from the project
	// WHEN removing one of them
	removed, _, err := client.SecurityAttributes.ProjectUpdateSecurityAttribute(project.ID, &gitlab.ProjectUpdateSecurityAttributeOptions{
		RemoveAttributeIDs: new([]int64{external.ID}),
	})
	require.NoError(t, err, "ProjectUpdateSecurityAttribute (remove) failed")
	require.NotNil(t, removed)

	// THEN GitLab should report it as removed
	assert.Zero(t, removed.AddedCount, "Field: AddedCount")
	assert.Equal(t, int64(1), removed.RemovedCount, "Field: RemovedCount")

	// STEP 5: Bulk update the project's attributes
	// WHEN adding an attribute the project already carries, in bulk
	_, err = client.SecurityAttributes.BulkUpdateSecurityAttributes(&gitlab.BulkUpdateSecurityAttributesOptions{
		ProjectIDs:   new([]int64{project.ID}),
		AttributeIDs: new([]int64{internal.ID}),
		Mode:         new(gitlab.SecurityAttributeBulkUpdateModeAdd),
	})

	// THEN GitLab should accept it (the change itself runs in a background
	// job, so there is nothing more to read back here)
	require.NoError(t, err, "BulkUpdateSecurityAttributes failed")

	// STEP 6: Destroy a security attribute
	// WHEN destroying the attribute no longer on the project
	_, err = client.SecurityAttributes.DestroySecurityAttribute(external.ID)

	// THEN GitLab should accept it
	require.NoError(t, err, "DestroySecurityAttribute failed")

	// STEP 7: Apply the destroyed attribute
	// WHEN applying the destroyed attribute in bulk
	resp, err := client.SecurityAttributes.BulkUpdateSecurityAttributes(&gitlab.BulkUpdateSecurityAttributesOptions{
		ProjectIDs:   new([]int64{project.ID}),
		AttributeIDs: new([]int64{external.ID}),
		Mode:         new(gitlab.SecurityAttributeBulkUpdateModeAdd),
	})

	// THEN GitLab's refusal is returned as an error rather than as a success
	requireResourceNotAvailable(t, resp, err)
}

func TestSecurityAttributeMutationsOnAttributeThatDoesNotExist(t *testing.T) {
	t.Parallel()

	// GitLab refuses an ID that resolves to no attribute before it checks
	// anything a license decides, so this runs on an unlicensed instance too.
	client := SetupIntegrationClient(t)

	// GIVEN the ID of a security attribute that does not exist
	var id int64 = math.MaxInt32

	t.Run("DestroySecurityAttribute", func(t *testing.T) {
		t.Parallel()

		// WHEN destroying it
		resp, err := client.SecurityAttributes.DestroySecurityAttribute(id)

		// THEN GitLab's refusal is returned as an error rather than as a
		// success
		requireResourceNotAvailable(t, resp, err)
	})

	t.Run("UpdateSecurityAttribute", func(t *testing.T) {
		t.Parallel()

		// WHEN updating it
		attribute, resp, err := client.SecurityAttributes.UpdateSecurityAttribute(id, &gitlab.UpdateSecurityAttributeOptions{
			Name: new("Renamed"),
		})

		// THEN GitLab's refusal is returned with its message, and still
		// matches ErrNotFound
		requireResourceNotAvailable(t, resp, err)
		assert.ErrorIs(t, err, gitlab.ErrNotFound)
		assert.Nil(t, attribute)
	})
}

func TestSecurityAttributeMutationsOnNamespaceOrProjectThatDoesNotExist(t *testing.T) {
	t.Parallel()

	// GitLab refuses a namespace or project ID that resolves to nothing
	// before it checks anything a license decides, so this runs on an
	// unlicensed instance too.
	client := SetupIntegrationClient(t)

	// GIVEN an ID that no namespace, project, security category or security
	// attribute has
	var id int64 = math.MaxInt32

	t.Run("CreateSecurityAttributes", func(t *testing.T) {
		t.Parallel()

		// WHEN creating an attribute in a namespace that does not exist
		attributes, resp, err := client.SecurityAttributes.CreateSecurityAttributes(id, id, &gitlab.CreateSecurityAttributesOptions{
			Attributes: new([]gitlab.SecurityAttributeInput{
				{Name: new("Internal"), Description: new("Used inside the company"), Color: new("#ff0000")},
			}),
		})

		// THEN GitLab's refusal is returned as an error rather than as an
		// empty list
		requireResourceNotAvailable(t, resp, err)
		assert.Nil(t, attributes)
	})

	t.Run("ProjectUpdateSecurityAttribute", func(t *testing.T) {
		t.Parallel()

		// WHEN adding an attribute to a project that does not exist
		result, resp, err := client.SecurityAttributes.ProjectUpdateSecurityAttribute(id, &gitlab.ProjectUpdateSecurityAttributeOptions{
			AddAttributeIDs: new([]int64{id}),
		})

		// THEN GitLab's refusal is returned as an error rather than as zero
		// counts
		requireResourceNotAvailable(t, resp, err)
		assert.Nil(t, result)
	})
}

// requireResourceNotAvailable asserts that err is the refusal GitLab answers
// a security attribute or category mutation with when the object it names
// does not exist or may not be changed: HTTP 200, a top-level GraphQL error
// and a null payload, returned as a *gitlab.GraphQLResponseError that carries
// GitLab's message.
func requireResourceNotAvailable(t *testing.T, resp *gitlab.Response, err error) {
	t.Helper()

	var gqlErr *gitlab.GraphQLResponseError
	require.ErrorAs(t, err, &gqlErr)
	require.NotEmpty(t, gqlErr.Errors.Errors, "the error should carry GitLab's GraphQL errors")

	message := gqlErr.Errors.Errors[0].Message
	assert.Contains(t, message, "does not exist or you don't have permission")
	assert.ErrorContains(t, err, message)

	require.NotNil(t, resp)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}
