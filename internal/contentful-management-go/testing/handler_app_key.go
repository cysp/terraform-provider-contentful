package cmtesting

import (
	"context"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
)

const (
	maximumAppKeysPerAppDefinition = 3
	defaultAppKeyCollectionLimit   = 100
	maximumAppKeyCollectionLimit   = 1000
	minimumAppKeyX5CEncodedLength  = 736
	maximumAppKeyX5CEncodedLength  = 1416
)

//nolint:ireturn
func (ts *Handler) GetAppKeys(_ context.Context, params cm.GetAppKeysParams) (cm.GetAppKeysRes, error) {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	if ts.appDefinition(params.OrganizationID, params.AppDefinitionID) == nil {
		return snapshotResponse(appDefinitionDoesNotExistError()), nil
	}

	appKeys := ts.appKeys.List(params.OrganizationID, params.AppDefinitionID)
	skip := int(params.Skip.Or(0))
	limit := int(params.Limit.Or(defaultAppKeyCollectionLimit))

	if skip < 0 {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeBadRequest(new("Invalid skip parameter: should be a nonnegative integer"), nil)), nil
	}

	if limit < 1 || limit > maximumAppKeyCollectionLimit {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeBadRequest(new("Invalid limit parameter: should be a positive integer lower or equal 1000"), nil)), nil
	}

	start := min(skip, len(appKeys))
	end := min(start+limit, len(appKeys))

	return snapshotResponse(&cm.AppKeyCollection{
		Sys: cm.AppKeyCollectionSys{
			Type: cm.AppKeyCollectionSysTypeArray,
		},
		Total: len(appKeys),
		Skip:  skip,
		Limit: limit,
		Items: appKeys[start:end],
	}), nil
}

//nolint:ireturn
func (ts *Handler) CreateAppKey(_ context.Context, req *cm.AppKeyRequestData, params cm.CreateAppKeyParams) (cm.CreateAppKeyRes, error) {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	if ts.appDefinition(params.OrganizationID, params.AppDefinitionID) == nil {
		return snapshotResponse(appDefinitionDoesNotExistError()), nil
	}

	if !validAppKeyRequest(*req) {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeValidationFailed(new("Validation error"), nil)), nil
	}

	appKey := NewAppKeyFromRequest(params.OrganizationID, params.AppDefinitionID, *req)

	if ts.appKeys.Contains(appKey.Sys.ID) {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeBadRequest(new("The key is already in use"), nil)), nil
	}

	if len(ts.appKeys.List(params.OrganizationID, params.AppDefinitionID)) >= maximumAppKeysPerAppDefinition {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeAccessDenied(new("Forbidden"), []byte(`{"reasons":"Usage exceeded."}`))), nil
	}

	ts.appKeys.Set(params.OrganizationID, params.AppDefinitionID, appKey)

	return snapshotResponse(&appKey), nil
}

func validAppKeyRequest(request cm.AppKeyRequestData) bool {
	if request.Validate() != nil {
		return false
	}

	x5c := request.Jwk.X5c[0]
	if len(x5c) < minimumAppKeyX5CEncodedLength || len(x5c) > maximumAppKeyX5CEncodedLength {
		return false
	}

	fingerprint, err := cm.AppKeyJWKFingerprintFromX5C(x5c)

	return err == nil && request.Jwk.X5t == fingerprint && request.Jwk.Kid == fingerprint
}

func appDefinitionDoesNotExistError() *cm.ErrorStatusCode {
	return NewContentfulManagementErrorStatusCodeNotFound(new("The resource could not be found."), []byte(`"AppDefinition does not exist."`))
}

//nolint:ireturn
func (ts *Handler) GetAppKey(_ context.Context, params cm.GetAppKeyParams) (cm.GetAppKeyRes, error) {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	if ts.appDefinition(params.OrganizationID, params.AppDefinitionID) == nil {
		return snapshotResponse(appDefinitionDoesNotExistError()), nil
	}

	appKey, ok := ts.appKeys.Get(params.OrganizationID, params.AppDefinitionID, params.KeyKid)
	if !ok {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeNotFound(new("The resource could not be found."), []byte(`"AppKey does not exist."`))), nil
	}

	return snapshotResponse(&appKey), nil
}

//nolint:ireturn
func (ts *Handler) DeleteAppKey(_ context.Context, params cm.DeleteAppKeyParams) (cm.DeleteAppKeyRes, error) {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	if ts.appDefinition(params.OrganizationID, params.AppDefinitionID) == nil {
		return snapshotResponse(appDefinitionDoesNotExistError()), nil
	}

	_, ok := ts.appKeys.Get(params.OrganizationID, params.AppDefinitionID, params.KeyKid)
	if !ok {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeNotFound(new("The resource could not be found."), []byte(`"AppKey does not exist."`))), nil
	}

	ts.appKeys.Delete(params.OrganizationID, params.AppDefinitionID, params.KeyKid)

	return snapshotResponse(&cm.NoContent{}), nil
}
