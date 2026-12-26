package cmtesting

import (
	"context"
	"net/http"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
)

//nolint:ireturn
func (ts *Handler) GetAppSigningSecret(_ context.Context, params cm.GetAppSigningSecretParams) (cm.GetAppSigningSecretRes, error) {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	appSigningSecret := ts.appSigningSecrets.Get(params.OrganizationID, params.AppDefinitionID)
	if ts.appDefinition(params.OrganizationID, params.AppDefinitionID) == nil || appSigningSecret == nil {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeNotFound(new("AppSigningSecret not found"), nil)), nil
	}

	return snapshotResponse(appSigningSecret), nil
}

//nolint:ireturn
func (ts *Handler) PutAppSigningSecret(_ context.Context, req *cm.AppSigningSecretRequestData, params cm.PutAppSigningSecretParams) (cm.PutAppSigningSecretRes, error) {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	appDefinition := ts.appDefinition(params.OrganizationID, params.AppDefinitionID)
	if appDefinition == nil {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeNotFound(new("AppDefinition not found"), nil)), nil
	}

	appSigningSecret := ts.appSigningSecrets.Get(params.OrganizationID, params.AppDefinitionID)
	if appSigningSecret == nil {
		appSigningSecret := NewAppSigningSecretFromRequest(params.OrganizationID, params.AppDefinitionID, *req)

		ts.appSigningSecrets.Set(params.OrganizationID, params.AppDefinitionID, &appSigningSecret)

		return snapshotResponse(&cm.AppSigningSecretStatusCode{
			StatusCode: http.StatusCreated,
			Response:   appSigningSecret,
		}), nil
	}

	UpdateAppSigningSecretFromRequest(appSigningSecret, params.OrganizationID, params.AppDefinitionID, *req)

	return snapshotResponse(&cm.AppSigningSecretStatusCode{
		StatusCode: http.StatusOK,
		Response:   *appSigningSecret,
	}), nil
}

//nolint:ireturn
func (ts *Handler) DeleteAppSigningSecret(_ context.Context, params cm.DeleteAppSigningSecretParams) (cm.DeleteAppSigningSecretRes, error) {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	appSigningSecret := ts.appSigningSecrets.Get(params.OrganizationID, params.AppDefinitionID)
	if ts.appDefinition(params.OrganizationID, params.AppDefinitionID) == nil || appSigningSecret == nil {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeNotFound(new("AppSigningSecret not found"), nil)), nil
	}

	ts.appSigningSecrets.Delete(params.OrganizationID, params.AppDefinitionID)

	return snapshotResponse(&cm.NoContent{}), nil
}
