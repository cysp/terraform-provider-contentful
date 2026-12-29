package provider

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type resourceOperationContextFunc func(context.Context, timeouts.Value) (context.Context, context.CancelFunc, diag.Diagnostics)

func TestResourceOperationTimeouts(t *testing.T) {
	t.Parallel()

	for operation, test := range map[string]struct {
		start resourceOperationContextFunc
		short time.Duration
	}{
		"create": {resourceCreateContext, time.Second},
		"read":   {resourceReadContext, 10 * time.Second},
		"update": {resourceUpdateContext, time.Second},
		"delete": {resourceDeleteContext, 10 * time.Second},
	} {
		t.Run(operation, func(t *testing.T) {
			t.Parallel()

			for name, timeout := range map[string]struct {
				value timeouts.Value
				want  time.Duration
			}{
				"default":         {TimeoutsNull(), 2 * time.Minute},
				"short":           {resourceTimeoutValue(operation, types.StringValue("1s")), test.short},
				"explicit":        {resourceTimeoutValue(operation, types.StringValue("45s")), 45 * time.Second},
				"parent deadline": {resourceTimeoutValue(operation, types.StringValue("1h")), 5 * time.Minute},
			} {
				t.Run(name, func(t *testing.T) {
					t.Parallel()

					synctest.Test(t, func(t *testing.T) {
						parent, stop := context.WithTimeout(t.Context(), 5*time.Minute)
						defer stop()

						ctx, cancel, diags := test.start(parent, timeout.value)
						defer cancel()

						require.Empty(t, diags)

						deadline, ok := ctx.Deadline()
						require.True(t, ok)
						assert.Equal(t, timeout.want, time.Until(deadline))
						cancel()
						require.ErrorIs(t, ctx.Err(), context.Canceled)
						require.NoError(t, parent.Err())
					})
				})
			}

			t.Run("invalid", func(t *testing.T) {
				t.Parallel()

				_, cancel, diags := test.start(t.Context(), resourceTimeoutValue(operation, types.StringValue("invalid")))
				defer cancel()

				require.Len(t, diags.Errors(), 1)
				assert.Equal(t, "Timeout Cannot Be Parsed", diags.Errors()[0].Summary())
				assert.Contains(t, diags.Errors()[0].Detail(), operation)
			})
		})
	}
}

func resourceTimeoutValue(operation string, value types.String) timeouts.Value {
	return timeouts.Value{Object: types.ObjectValueMust(
		map[string]attr.Type{operation: types.StringType},
		map[string]attr.Value{operation: value},
	)}
}
