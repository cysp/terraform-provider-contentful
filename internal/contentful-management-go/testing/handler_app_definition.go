package cmtesting

import (
	"context"
	"net/http"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
)

func (ts *Handler) appDefinition(organizationID, appDefinitionID string) *cm.AppDefinition {
	appDefinition := ts.appDefinitions[appDefinitionID]
	if appDefinition == nil || appDefinition.Sys.Organization.Sys.ID != organizationID {
		return nil
	}

	return appDefinition
}

//nolint:ireturn
func (ts *Handler) CreateAppDefinition(_ context.Context, req *cm.AppDefinitionData, params cm.CreateAppDefinitionParams) (cm.CreateAppDefinitionRes, error) {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	appDefinitionID := generateResourceID()
	appDefinition := NewAppDefinitionFromFields(params.OrganizationID, appDefinitionID, *req)
	ts.appDefinitions[appDefinition.Sys.ID] = &appDefinition

	return snapshotResponse(&cm.AppDefinitionStatusCode{
		StatusCode: http.StatusCreated,
		Response:   appDefinition,
	}), nil
}

//nolint:ireturn
func (ts *Handler) GetAppDefinition(_ context.Context, params cm.GetAppDefinitionParams) (cm.GetAppDefinitionRes, error) {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	appDefinition := ts.appDefinition(params.OrganizationID, params.AppDefinitionID)
	if appDefinition == nil {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeNotFound(new("AppDefinition not found"), nil)), nil
	}

	return snapshotResponse(appDefinition), nil
}

//nolint:ireturn
func (ts *Handler) PutAppDefinition(_ context.Context, req *cm.AppDefinitionData, params cm.PutAppDefinitionParams) (cm.PutAppDefinitionRes, error) {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	appDefinition := ts.appDefinitions[params.AppDefinitionID]
	if appDefinition == nil {
		newAppDefinition := NewAppDefinitionFromFields(params.OrganizationID, params.AppDefinitionID, *req)
		ts.appDefinitions[newAppDefinition.Sys.ID] = &newAppDefinition

		return snapshotResponse(&cm.AppDefinitionStatusCode{
			StatusCode: http.StatusCreated,
			Response:   newAppDefinition,
		}), nil
	}

	if ts.appDefinition(params.OrganizationID, params.AppDefinitionID) == nil {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeNotFound(new("AppDefinition not found"), nil)), nil
	}

	UpdateAppDefinitionFromFields(appDefinition, params.OrganizationID, params.AppDefinitionID, *req)

	return snapshotResponse(&cm.AppDefinitionStatusCode{
		StatusCode: http.StatusOK,
		Response:   *appDefinition,
	}), nil
}

//nolint:ireturn
func (ts *Handler) DeleteAppDefinition(_ context.Context, params cm.DeleteAppDefinitionParams) (cm.DeleteAppDefinitionRes, error) {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	appDefinition := ts.appDefinition(params.OrganizationID, params.AppDefinitionID)
	if appDefinition == nil {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeNotFound(new("AppDefinition not found"), nil)), nil
	}

	for key := range ts.appActions {
		if key[0] == appDefinition.Sys.Organization.Sys.ID && key[1] == params.AppDefinitionID {
			delete(ts.appActions, key)
		}
	}

	for key := range ts.appDefinitionResourceTypes {
		if key.organizationID == params.OrganizationID && key.appDefinitionID == params.AppDefinitionID {
			delete(ts.appDefinitionResourceTypes, key)
		}
	}

	ts.appDefinitionResourceProviders.Delete(params.OrganizationID, params.AppDefinitionID)
	ts.appSigningSecrets.Delete(params.OrganizationID, params.AppDefinitionID)
	ts.appKeys.DeleteForAppDefinition(params.OrganizationID, params.AppDefinitionID)
	delete(ts.appDefinitions, params.AppDefinitionID)
	delete(ts.appEventSubscriptions, [2]string{params.OrganizationID, params.AppDefinitionID})

	return snapshotResponse(&cm.NoContent{}), nil
}
