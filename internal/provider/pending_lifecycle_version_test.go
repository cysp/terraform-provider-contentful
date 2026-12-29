//nolint:testpackage // The focused diagnostic adapter is intentionally private production behavior.
package provider

import (
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReconcilePendingDraftForPlan(t *testing.T) {
	t.Parallel()

	const key = "pending_publication_version"

	for name, test := range map[string]struct {
		marker, version string
		published       types.Int64
		pending         bool
		errorSummary    string
	}{
		"same draft":         {marker: "3", version: "3", published: types.Int64Value(1), pending: true},
		"no marker":          {version: `"invalid"`},
		"missing version":    {marker: "3"},
		"superseded draft":   {marker: "3", version: "4"},
		"already published":  {marker: "3", version: "3", published: types.Int64Value(3)},
		"unreadable version": {marker: "3", version: `"invalid"`, errorSummary: "Cannot decode the Contentful version in private state"},
		"unreadable marker":  {marker: `"invalid"`, version: "3", errorSummary: "Failed to decode pending Entry publication"},
		"nonpositive marker": {marker: "0", version: "0", errorSummary: "Invalid pending Entry publication"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			private := &testPrivateData{data: map[string][]byte{key: []byte(test.marker), "version": []byte(test.version)}}
			pending, diags := reconcilePendingDraftForPlan(t.Context(), private, key, "Entry publication", test.published)

			if test.errorSummary == "" {
				require.Empty(t, diags)
			} else {
				require.Len(t, diags.Errors(), 1)
				assert.Equal(t, test.errorSummary, diags.Errors()[0].Summary())
			}

			assert.Equal(t, test.pending, pending)
			assert.Equal(t, test.version, string(private.data["version"]))

			if test.pending {
				assert.Equal(t, test.marker, string(private.data[key]))
			} else {
				assert.Empty(t, private.data[key])
			}
		})
	}
}

func TestPendingLifecycleDraftMatchesCheckpoint(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		markedVersion    int
		version          int
		publishedVersion cm.OptInt
		checkpointed     types.Int64
		expected         bool
	}{
		"unpublished exact draft":       {markedVersion: 3, version: 3, checkpointed: types.Int64Null(), expected: true},
		"older publication":             {markedVersion: 3, version: 3, publishedVersion: cm.NewOptInt(1), checkpointed: types.Int64Value(1), expected: true},
		"zero publication":              {markedVersion: 3, version: 3, publishedVersion: cm.NewOptInt(0), checkpointed: types.Int64Value(0), expected: true},
		"older publication disappeared": {markedVersion: 3, version: 3, checkpointed: types.Int64Value(1)},
		"older publication changed":     {markedVersion: 3, version: 3, publishedVersion: cm.NewOptInt(2), checkpointed: types.Int64Value(1)},
		"negative publication":          {markedVersion: 3, version: 3, publishedVersion: cm.NewOptInt(-1), checkpointed: types.Int64Value(-1)},
		"publication equals version":    {markedVersion: 3, version: 3, publishedVersion: cm.NewOptInt(3), checkpointed: types.Int64Value(3)},
		"future publication":            {markedVersion: 3, version: 3, publishedVersion: cm.NewOptInt(4), checkpointed: types.Int64Value(4)},
		"superseded draft":              {markedVersion: 3, version: 4, publishedVersion: cm.NewOptInt(1), checkpointed: types.Int64Value(1)},
		"unknown checkpoint":            {markedVersion: 3, version: 3, checkpointed: types.Int64Unknown()},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, test.expected, pendingLifecycleDraftMatchesCheckpoint(
				test.markedVersion, test.version, test.publishedVersion, test.checkpointed,
			))
		})
	}
}

func TestAppendDiagnosticsWithErrorsAsWarningsPreservesAttributePath(t *testing.T) {
	t.Parallel()

	publishedVersionPath := path.Root("published_version")
	source := diag.Diagnostics{}
	source.AddAttributeError(publishedVersionPath, "Publication contradiction", "The tuple was contradictory.")

	destination := diag.Diagnostics{}

	appendDiagnosticsWithErrorsAsWarnings(&destination, source, "Check the draft version.")

	require.Len(t, destination, 1)
	assert.Equal(t, diag.SeverityWarning, destination[0].Severity())
	diagnosticWithPath, ok := destination[0].(diag.DiagnosticWithPath)
	require.True(t, ok)
	assert.Equal(t, publishedVersionPath, diagnosticWithPath.Path())
	assert.Equal(t, "Publication contradiction", diagnosticWithPath.Summary())
	assert.Equal(t, "The tuple was contradictory. Check the draft version.", diagnosticWithPath.Detail())
}
