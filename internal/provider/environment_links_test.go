package provider_test

import (
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToEnvironmentLinks(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	path := path.Root("test")

	tests := map[string]struct {
		value               TypedList[types.String]
		expected            []cm.EnvironmentLink
		expectedDiagnostics []string
	}{
		"null": {
			value:    NewTypedListNull[types.String](),
			expected: nil,
		},
		"unknown": {
			value:    NewTypedListUnknown[types.String](),
			expected: nil,
		},
		"unknown element": {
			value: NewTypedList([]types.String{
				types.StringUnknown(),
			}),
			expected:            nil,
			expectedDiagnostics: []string{"test[0]"},
		},
		"known and unknown elements": {
			value: NewTypedList([]types.String{
				types.StringValue("a"),
				types.StringUnknown(),
				types.StringValue("c"),
			}),
			expected:            nil,
			expectedDiagnostics: []string{"test[1]"},
		},
		"null element": {
			value: NewTypedList([]types.String{
				types.StringNull(),
			}),
			expected:            nil,
			expectedDiagnostics: []string{"test[0]"},
		},
		"empty": {
			value:    NewTypedList([]types.String{}),
			expected: []cm.EnvironmentLink{},
		},
		"known elements": {
			value: NewTypedList([]types.String{
				types.StringValue("env1"),
				types.StringValue("env2"),
			}),
			expected: []cm.EnvironmentLink{
				cm.NewEnvironmentLink("env1"),
				cm.NewEnvironmentLink("env2"),
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			result, diags := ToEnvironmentLinks(ctx, path, test.value)

			assert.Equal(t, test.expected, result)

			if len(test.expectedDiagnostics) > 0 {
				require.True(t, diags.HasError())
				assert.Equal(t, test.expectedDiagnostics, attributeDiagnosticPaths(t, diags))
			} else {
				assert.Empty(t, diags)
			}
		})
	}
}

func TestDeliveryAPIKeyEnvironmentRequestEncoding(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		planned       TypedList[types.String]
		configured    TypedList[types.String]
		expectedJSON  string
		expectedError bool
	}{
		"config null plan null is omitted": {
			planned:      NewTypedListNull[types.String](),
			configured:   NewTypedListNull[types.String](),
			expectedJSON: testJSON(map[string]any{"name": "key", "description": nil}),
		},
		"config null plan unknown is omitted": {
			planned:      NewTypedListUnknown[types.String](),
			configured:   NewTypedListNull[types.String](),
			expectedJSON: testJSON(map[string]any{"name": "key", "description": nil}),
		},
		"config null plan known uses planned value": {
			planned:    NewTypedListFromStringSlice([]string{"planned-default"}),
			configured: NewTypedListNull[types.String](),
			expectedJSON: testJSON(map[string]any{
				"name":        "key",
				"description": nil,
				"environments": []any{
					map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Environment", "id": "planned-default"}},
				},
			}),
		},
		"config known plan known uses plan": {
			planned:    NewTypedListFromStringSlice([]string{"resolved-plan"}),
			configured: NewTypedListFromStringSlice([]string{"configured-expression"}),
			expectedJSON: testJSON(map[string]any{
				"name":         "key",
				"description":  nil,
				"environments": []any{map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Environment", "id": "resolved-plan"}}},
			}),
		},
		"config known plan unknown fails closed": {
			planned:       NewTypedListUnknown[types.String](),
			configured:    NewTypedListFromStringSlice([]string{"configured-expression"}),
			expectedError: true,
		},
		"configured unknown cannot be omitted": {
			planned:       NewTypedListUnknown[types.String](),
			configured:    NewTypedListUnknown[types.String](),
			expectedError: true,
		},
		"known empty is explicit": {
			planned:      NewTypedList([]types.String{}),
			configured:   NewTypedList([]types.String{}),
			expectedJSON: testJSON(map[string]any{"name": "key", "description": nil, "environments": []any{}}),
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			model := DeliveryAPIKeyModel{
				Name:         types.StringValue("key"),
				Description:  types.StringNull(),
				Environments: test.planned,
			}

			request, diags := model.ToDeliveryAPIKeyRequestData(t.Context(), DeliveryAPIKeyModel{Environments: test.configured})
			if test.expectedError {
				require.True(t, diags.HasError())
				assert.Equal(t, []string{"environments"}, attributeDiagnosticPaths(t, diags))
				assert.Equal(t, cm.ApiKeyRequestData{}, request)

				return
			}

			require.False(t, diags.HasError(), diags.Errors())

			actualJSON, err := request.MarshalJSON()
			require.NoError(t, err)
			assert.JSONEq(t, test.expectedJSON, string(actualJSON))
		})
	}
}

func TestDeliveryAPIKeyEnvironmentResponse(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name         string
		environments []any
		want         TypedList[types.String]
	}{
		{name: "omitted", want: NewTypedListNull[types.String]()},
		{name: "empty", environments: []any{}, want: NewTypedList([]types.String{})},
		{
			name: "preserve order",
			environments: []any{
				map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Environment", "id": "staging"}},
				map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Environment", "id": "master"}},
			},
			want: NewTypedList([]types.String{types.StringValue("staging"), types.StringValue("master")}),
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			body := map[string]any{
				"sys": map[string]any{
					"type": "ApiKey", "id": "key", "version": 2,
					"space": map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Space", "id": "space"}},
				},
				"name": "key", "accessToken": "token",
			}
			if test.environments != nil {
				body["environments"] = test.environments
			}

			var key cm.ApiKey
			require.NoError(t, key.UnmarshalJSON([]byte(testJSON(body))))
			assert.Equal(t, test.want, NewEnvironmentIDsListValueFromEnvironmentLinks(key.Environments))

			encoded, err := key.MarshalJSON()
			require.NoError(t, err)
			assert.JSONEq(t, testJSON(body), string(encoded))
		})
	}
}
