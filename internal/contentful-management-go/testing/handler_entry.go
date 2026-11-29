package cmtesting

import (
	"cmp"
	"context"
	"net/http"
	"slices"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
)

//nolint:ireturn
func (ts *Handler) GetEntries(ctx context.Context, params cm.GetEntriesParams) (cm.GetEntriesRes, error) {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	environmentID := ts.requestEnvironmentID(ctx, params.SpaceID, params.EnvironmentID)

	if ts.environments.Get(params.SpaceID, environmentID) == nil {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeNotFound(new("Environment not found"), nil)), nil
	}

	skip := params.Skip.Or(0)
	if skip < 0 {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeInvalidQuery(new(`The value provided for "skip" is invalid. Please provide a value larger than or equal to 0`), nil)), nil
	}

	limit := params.Limit.Or(100) //nolint:mnd
	if limit < 0 || limit > 1000 {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeInvalidQuery(new(`The value provided for "limit" is invalid. Please provide a value between 0 and 1000`), nil)), nil
	}

	entries := make([]cm.Entry, 0)

	for _, entry := range ts.entries.List(params.SpaceID, environmentID) {
		if params.ContentType.IsSet() && entry.Sys.ContentType.Sys.ID != params.ContentType.Value {
			continue
		}

		entries = append(entries, projectEntryResponse(*entry, params.EnvironmentID))
	}

	slices.SortFunc(entries, func(a, b cm.Entry) int {
		return cmp.Compare(a.Sys.ID, b.Sys.ID)
	})

	start := min(skip, int64(len(entries)))
	end := min(start+limit, int64(len(entries)))

	collection := cm.EntryCollection{
		Sys: cm.EntryCollectionSys{
			Type: cm.EntryCollectionSysTypeArray,
		},
		Total: cm.NewOptInt(len(entries)),
		Skip:  cm.NewOptInt(int(skip)),
		Limit: cm.NewOptInt(int(limit)),
		Items: entries[start:end],
	}

	return snapshotResponse(&collection), nil
}

//nolint:ireturn
func (ts *Handler) CreateEntry(ctx context.Context, req *cm.EntryRequest, params cm.CreateEntryParams) (cm.CreateEntryRes, error) {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	environmentID := ts.requestEnvironmentID(ctx, params.SpaceID, params.EnvironmentID)

	if ts.environments.Get(params.SpaceID, environmentID) == nil {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeNotFound(new("Environment not found"), nil)), nil
	}

	entryID := generateResourceID()

	newEntry := NewEntryFromRequest(params.SpaceID, environmentID, params.XContentfulContentType, entryID, req)
	ts.entries.Set(params.SpaceID, environmentID, entryID, &newEntry)

	return snapshotResponse(&cm.EntryStatusCode{
		StatusCode: http.StatusCreated,
		Response:   ts.entryMutationResponse(newEntry, params.EnvironmentID),
	}), nil
}

//nolint:ireturn
func (ts *Handler) GetEntry(ctx context.Context, params cm.GetEntryParams) (cm.GetEntryRes, error) {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	environmentID := ts.requestEnvironmentID(ctx, params.SpaceID, params.EnvironmentID)

	entry := ts.entries.Get(params.SpaceID, environmentID, params.EntryID)
	if entry == nil {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeNotFound(new("Entry not found"), nil)), nil
	}

	response := projectEntryResponse(*entry, params.EnvironmentID)

	return snapshotResponse(&response), nil
}

//nolint:ireturn
func (ts *Handler) PutEntry(ctx context.Context, req *cm.EntryRequest, params cm.PutEntryParams) (cm.PutEntryRes, error) {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	environmentID := ts.requestEnvironmentID(ctx, params.SpaceID, params.EnvironmentID)

	if ts.environments.Get(params.SpaceID, environmentID) == nil {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeNotFound(new("Environment not found"), nil)), nil
	}

	entry := ts.entries.Get(params.SpaceID, environmentID, params.EntryID)
	if entry == nil {
		contentTypeID, contentTypeSet := params.XContentfulContentType.Get()
		if !contentTypeSet {
			return snapshotResponse(NewContentfulManagementErrorStatusCodeBadRequest(
				new("You should provide a content type in X-Contentful-Content-Type request header."), nil,
			)), nil
		}

		newEntry := NewEntryFromRequest(params.SpaceID, environmentID, contentTypeID, params.EntryID, req)
		ts.entries.Set(params.SpaceID, environmentID, params.EntryID, &newEntry)

		return snapshotResponse(&cm.EntryStatusCode{
			StatusCode: http.StatusCreated,
			Response:   ts.entryMutationResponse(newEntry, params.EnvironmentID),
		}), nil
	}

	version, versionSet := params.XContentfulVersion.Get()
	if !versionSet || version != entry.Sys.Version {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeVersionMismatch(nil, nil)), nil
	}

	if entry.Sys.ArchivedVersion.IsSet() {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeBadRequest(new("Entry is archived"), nil)), nil
	}

	UpdateEntryFromRequest(entry, req)

	return snapshotResponse(&cm.EntryStatusCode{
		StatusCode: http.StatusOK,
		Response:   ts.entryMutationResponse(*entry, params.EnvironmentID),
	}), nil
}

//nolint:ireturn
func (ts *Handler) DeleteEntry(ctx context.Context, params cm.DeleteEntryParams) (cm.DeleteEntryRes, error) {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	environmentID := ts.requestEnvironmentID(ctx, params.SpaceID, params.EnvironmentID)

	entry := ts.entries.Get(params.SpaceID, environmentID, params.EntryID)
	if entry == nil {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeNotFound(new("The resource could not be found."), nil)), nil
	}

	if entry.Sys.PublishedVersion.IsSet() {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeBadRequest(new("Cannot delete published"), nil)), nil
	}

	ts.entries.Delete(params.SpaceID, environmentID, params.EntryID)

	return snapshotResponse(&cm.NoContent{}), nil
}

//nolint:ireturn
func (ts *Handler) PublishEntry(ctx context.Context, params cm.PublishEntryParams) (cm.PublishEntryRes, error) {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	environmentID := ts.requestEnvironmentID(ctx, params.SpaceID, params.EnvironmentID)

	entry := ts.entries.Get(params.SpaceID, environmentID, params.EntryID)
	if entry == nil {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeNotFound(new("Entry not found"), nil)), nil
	}

	if params.XContentfulVersion != entry.Sys.Version {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeVersionMismatch(nil, nil)), nil
	}

	if entry.Sys.ArchivedVersion.IsSet() {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeBadRequest(new("Entry is archived"), nil)), nil
	}

	publishEntry(entry)

	return snapshotResponse(&cm.EntryStatusCode{
		StatusCode: http.StatusOK,
		Response:   ts.entryMutationResponse(*entry, params.EnvironmentID),
	}), nil
}

func (ts *Handler) entryMutationResponse(entry cm.Entry, environmentID string) cm.Entry {
	entry = projectEntryResponse(entry, environmentID)

	if ts.omitEntryMutationResponseFields {
		entry.Fields = cm.OptEntryFields{}
	}

	return entry
}

//nolint:ireturn
func (ts *Handler) UnpublishEntry(ctx context.Context, params cm.UnpublishEntryParams) (cm.UnpublishEntryRes, error) {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	environmentID := ts.requestEnvironmentID(ctx, params.SpaceID, params.EnvironmentID)

	entry := ts.entries.Get(params.SpaceID, environmentID, params.EntryID)
	if entry == nil {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeNotFound(new("The resource could not be found."), nil)), nil
	}

	if !entry.Sys.PublishedVersion.IsSet() {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeBadRequest(new("Not published"), nil)), nil
	}

	entry.Sys.Version++
	entry.Sys.PublishedVersion.Reset()

	response := ts.entryMutationResponse(*entry, params.EnvironmentID)

	return snapshotResponse(&response), nil
}

//nolint:ireturn
func (ts *Handler) ArchiveEntry(ctx context.Context, params cm.ArchiveEntryParams) (cm.ArchiveEntryRes, error) {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	environmentID := ts.requestEnvironmentID(ctx, params.SpaceID, params.EnvironmentID)

	entry := ts.entries.Get(params.SpaceID, environmentID, params.EntryID)
	if entry == nil {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeNotFound(new("Entry not found"), nil)), nil
	}

	if entry.Sys.PublishedVersion.IsSet() {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeBadRequest(new("Cannot archive published"), nil)), nil
	}

	if entry.Sys.ArchivedVersion.IsSet() {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeBadRequest(new("Entry is archived"), nil)), nil
	}

	entry.Sys.ArchivedVersion.SetTo(entry.Sys.Version)
	entry.Sys.Version++
	response := ts.entryMutationResponse(*entry, params.EnvironmentID)

	return snapshotResponse(&response), nil
}

//nolint:ireturn
func (ts *Handler) UnarchiveEntry(ctx context.Context, params cm.UnarchiveEntryParams) (cm.UnarchiveEntryRes, error) {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	environmentID := ts.requestEnvironmentID(ctx, params.SpaceID, params.EnvironmentID)

	entry := ts.entries.Get(params.SpaceID, environmentID, params.EntryID)
	if entry == nil {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeNotFound(new("Entry not found"), nil)), nil
	}

	if !entry.Sys.ArchivedVersion.IsSet() {
		return snapshotResponse(NewContentfulManagementErrorStatusCodeBadRequest(new("Not archived"), nil)), nil
	}

	entry.Sys.ArchivedVersion.Reset()
	entry.Sys.Version++
	response := ts.entryMutationResponse(*entry, params.EnvironmentID)

	return snapshotResponse(&response), nil
}
