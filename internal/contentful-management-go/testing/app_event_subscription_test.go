package cmtesting_test

import (
	"net/http"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	cmt "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

//nolint:paralleltest,tparallel // These steps intentionally share and mutate one parent lifecycle.
func TestAppEventSubscriptionParentAndValidation(t *testing.T) {
	t.Parallel()

	server, err := cmt.NewContentfulManagementServer()
	require.NoError(t, err)

	handler := server.Handler()
	params := cm.PutAppEventSubscriptionParams{OrganizationID: "organization", AppDefinitionID: "app"}
	request := cm.AppEventSubscriptionData{Topics: []string{"Entry.publish"}, TargetUrl: cm.NewOptString("https://example.invalid/events")}
	result, err := handler.PutAppEventSubscription(t.Context(), &request, params)
	require.NoError(t, err)
	appEventAssertNotFound(t, result)
	server.SetAppDefinition("organization", "app", cm.AppDefinitionData{Name: "App"})

	result, err = handler.PutAppEventSubscription(t.Context(), &request, params)
	require.NoError(t, err)
	require.IsType(t, &cm.PutAppEventSubscriptionCreated{}, result)

	for name, test := range map[string]struct {
		data        cm.AppEventSubscriptionData
		status      int
		id, message string
	}{
		"no topics": {
			data:    cm.AppEventSubscriptionData{TargetUrl: request.TargetUrl},
			status:  http.StatusUnprocessableEntity,
			id:      "ValidationFailed",
			message: "At least one topic is required",
		},
		"duplicate topics": {
			data:    cm.AppEventSubscriptionData{Topics: []string{"Entry.publish", "Entry.publish"}, TargetUrl: request.TargetUrl},
			status:  http.StatusUnprocessableEntity,
			id:      "ValidationFailed",
			message: "Topics must be nonempty and unique",
		},
		"empty topic": {
			data:    cm.AppEventSubscriptionData{Topics: []string{""}, TargetUrl: request.TargetUrl},
			status:  http.StatusUnprocessableEntity,
			id:      "ValidationFailed",
			message: "Topics must be nonempty and unique",
		},
		"missing HTTP target": {
			data:    cm.AppEventSubscriptionData{Topics: request.Topics},
			status:  http.StatusBadRequest,
			id:      "BadRequest",
			message: "A target is required for HTTP subscriptions",
		},
		"empty target": {
			data:    cm.AppEventSubscriptionData{Topics: request.Topics, TargetUrl: cm.NewOptString("")},
			status:  http.StatusUnprocessableEntity,
			id:      "ValidationFailed",
			message: "An HTTPS target is required",
		},
		"non HTTPS target": {
			data:    cm.AppEventSubscriptionData{Topics: request.Topics, TargetUrl: cm.NewOptString("http://example.invalid/events")},
			status:  http.StatusUnprocessableEntity,
			id:      "ValidationFailed",
			message: "An HTTPS target is required",
		},
	} {
		t.Run(name, func(t *testing.T) {
			result, err := handler.PutAppEventSubscription(t.Context(), &test.data, params)
			require.NoError(t, err)
			requireContentfulError(t, result, test.status, test.id, test.message)
			resultRead, err := handler.GetAppEventSubscription(t.Context(), cm.GetAppEventSubscriptionParams(params))
			require.NoError(t, err)

			actual, ok := resultRead.(*cm.AppEventSubscription)
			require.True(t, ok)
			assert.Equal(t, []string{"Entry.publish"}, actual.Topics)
			assert.Equal(t, cm.NewOptString("https://example.invalid/events"), actual.TargetUrl)
		})
	}

	wrong := cm.PutAppEventSubscriptionParams{OrganizationID: "other", AppDefinitionID: "app"}
	result, err = handler.PutAppEventSubscription(t.Context(), &request, wrong)
	require.NoError(t, err)
	appEventAssertNotFound(t, result)
	read, err := handler.GetAppEventSubscription(t.Context(), cm.GetAppEventSubscriptionParams(wrong))
	require.NoError(t, err)
	appEventAssertNotFound(t, read)
	deleted, err := handler.DeleteAppEventSubscription(t.Context(), cm.DeleteAppEventSubscriptionParams(wrong))
	require.NoError(t, err)
	appEventAssertNotFound(t, deleted)
	parentDeleted, err := handler.DeleteAppDefinition(t.Context(), cm.DeleteAppDefinitionParams{OrganizationID: "organization", AppDefinitionID: "app"})
	require.NoError(t, err)
	require.IsType(t, &cm.NoContent{}, parentDeleted)
	read, err = handler.GetAppEventSubscription(t.Context(), cm.GetAppEventSubscriptionParams(params))
	require.NoError(t, err)
	appEventAssertNotFound(t, read)
	deleted, err = handler.DeleteAppEventSubscription(t.Context(), cm.DeleteAppEventSubscriptionParams(params))
	require.NoError(t, err)
	appEventAssertNotFound(t, deleted)

	server.SetAppDefinition("organization", "app", cm.AppDefinitionData{Name: "Recreated"})

	read, err = handler.GetAppEventSubscription(t.Context(), cm.GetAppEventSubscriptionParams(params))
	require.NoError(t, err)
	appEventAssertNotFound(t, read)
}

func appEventAssertNotFound(t *testing.T, result any) {
	t.Helper()

	status, ok := result.(cm.StatusCodeResponse)
	require.True(t, ok)
	assert.Equal(t, http.StatusNotFound, status.GetStatusCode())
}
