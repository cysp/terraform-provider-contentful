package provider_test

import (
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/go-faster/jx"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContentTypeMutationStateRetainsCompleteResponseOnAnyOwnedMismatch(t *testing.T) {
	t.Parallel()

	plan := contentTypeMutationStateTestPlan()
	plan.IDIdentityModel = NewIDIdentityModelFromMultipartID("planned-space", "planned-environment", "planned-content-type")
	plan.ContentTypeIdentityModel = NewContentTypeIdentityModel("planned-space", "planned-environment", "planned-content-type")
	plan.Name = types.StringValue("Planned name")
	plan.Description = types.StringValue("Planned description")
	plan.DisplayField = types.StringValue("planned-field")
	plan.Fields = NewTypedList([]TypedObject[ContentTypeFieldValue]{})
	plan.Metadata = NewTypedObjectNull[ContentTypeMetadataValue]()

	mutationResponse := contentTypeMutationStateTestResponse()
	mutationState, mutationStateDiags, consistencyDiags, confirmed := ProjectContentTypeMutationResponse(t.Context(), mutationResponse, plan)
	require.False(t, mutationStateDiags.HasError())
	assert.True(t, consistencyDiags.HasError())
	assert.False(t, confirmed)

	assert.Equal(t, types.StringValue("planned-space/planned-environment/planned-content-type"), mutationState.ID)
	assert.Equal(t, types.StringValue("planned-space"), mutationState.SpaceID)
	assert.Equal(t, types.StringValue("planned-environment"), mutationState.EnvironmentID)
	assert.Equal(t, types.StringValue("planned-content-type"), mutationState.ContentTypeID)
	assert.Equal(t, types.Int64Value(7), mutationState.PublishedVersion)
	assert.Equal(t, types.StringValue("Response name"), mutationState.Name)
	assert.Equal(t, types.StringValue("Response description"), mutationState.Description)
	assert.Equal(t, types.StringValue("response-field"), mutationState.DisplayField)
	assert.Equal(t, contentTypeMutationStateTestPlan().Fields, mutationState.Fields)
}

func TestContentTypeMutationStateRejectsOwnedContradictions(t *testing.T) {
	t.Parallel()

	check := func(t *testing.T, plan ContentTypeModel, response cm.ContentType, wantPath string) ContentTypeModel {
		t.Helper()

		state, responseDiags, consistencyDiags, confirmed := ProjectContentTypeMutationResponse(t.Context(), response, plan)
		require.Empty(t, responseDiags)
		requireReconciliationPaths(t, consistencyDiags, wantPath)
		assert.True(t, confirmed)
		assert.Equal(t, types.Int64Value(7), state.PublishedVersion)
		assert.Equal(t, "response-space/response-environment/response-content-type", state.ID.ValueString())

		return state
	}

	t.Run("unknown fields", func(t *testing.T) {
		t.Parallel()

		plan := contentTypeMutationStateTestPlan()
		plan.Fields = NewTypedListUnknown[TypedObject[ContentTypeFieldValue]]()

		state := check(t, plan, contentTypeMutationStateTestResponse(), "fields")
		assert.Equal(t, contentTypeMutationStateTestPlan().Fields, state.Fields)
	})

	t.Run("unknown item validations", func(t *testing.T) {
		t.Parallel()

		plan := contentTypeMutationStateTestPlan()
		field := plan.Fields.Elements()[0].Value()
		items := field.Items.Value()
		items.Validations = NewTypedListUnknown[jsontypes.Normalized]()
		field.Items = NewTypedObject(items)
		plan.Fields = NewTypedList([]TypedObject[ContentTypeFieldValue]{NewTypedObject(field)})

		state := check(t, plan, contentTypeMutationStateTestResponse(), "fields[0].items.validations")
		assert.Equal(t, contentTypeMutationStateTestPlan().Fields, state.Fields)
	})

	t.Run("name", func(t *testing.T) {
		t.Parallel()

		response := contentTypeMutationStateTestResponse()
		response.Name = "different"

		state := check(t, contentTypeMutationStateTestPlan(), response, "name")
		assert.Equal(t, "different", state.Name.ValueString())
	})

	t.Run("description", func(t *testing.T) {
		t.Parallel()

		response := contentTypeMutationStateTestResponse()
		response.Description = cm.NewOptNilString("different")

		state := check(t, contentTypeMutationStateTestPlan(), response, "description")
		assert.Equal(t, "different", state.Description.ValueString())
	})

	t.Run("display field", func(t *testing.T) {
		t.Parallel()

		response := contentTypeMutationStateTestResponse()
		response.DisplayField = cm.NewNilString("different")

		state := check(t, contentTypeMutationStateTestPlan(), response, "display_field")
		assert.Equal(t, "different", state.DisplayField.ValueString())
	})

	t.Run("extra field", func(t *testing.T) {
		t.Parallel()

		response := contentTypeMutationStateTestResponse()
		response.Fields = append(response.Fields, cm.ContentTypeFieldsItem{ID: "extra", Name: "Extra", Type: "Symbol"})

		state := check(t, contentTypeMutationStateTestPlan(), response, "fields[1]")
		require.Len(t, state.Fields.Elements(), 2)
		assert.Equal(t, "extra", state.Fields.Elements()[1].Value().ID.ValueString())
	})

	t.Run("missing taxonomy", func(t *testing.T) {
		t.Parallel()

		response := contentTypeMutationStateTestResponse()
		response.Metadata.Value.Taxonomy = nil

		state := check(t, contentTypeMutationStateTestPlan(), response, "metadata.taxonomy")
		assert.True(t, state.Metadata.Value().Taxonomy.IsNull())
	})

	t.Run("taxonomy concept ID", func(t *testing.T) {
		t.Parallel()

		response := contentTypeMutationStateTestResponse()
		response.Metadata.Value.Taxonomy[0].Sys.ID = "other"

		state := check(t, contentTypeMutationStateTestPlan(), response, "metadata.taxonomy")
		concept := state.Metadata.Value().Taxonomy.Elements()[0].Value().TaxonomyConcept.Value()
		assert.Equal(t, "other", concept.ID.ValueString())
		assert.Equal(t, types.BoolValue(false), concept.Required)
	})
}

func TestContentTypeMutationStateMissingMetadataUsesNullChildSemantics(t *testing.T) {
	t.Parallel()

	response := contentTypeMutationStateTestResponse()
	response.Metadata = cm.OptContentTypeMetadata{}
	plan := contentTypeMutationStateTestPlan()
	plan.Metadata = NewTypedObject(ContentTypeMetadataValue{
		Annotations: jsontypes.NewNormalizedNull(),
		Taxonomy:    NewTypedListNull[TypedObject[ContentTypeMetadataTaxonomyItemValue]](),
	})

	_, mutationDiags, consistencyDiags, _ := ProjectContentTypeMutationResponse(t.Context(), response, plan)
	require.False(t, mutationDiags.HasError())
	assert.False(t, consistencyDiags.HasError())

	configured := plan
	configured.Metadata = NewTypedObject(ContentTypeMetadataValue{
		Annotations: jsontypes.NewNormalizedValue(testJSON(map[string]any{"configured": true})),
		Taxonomy:    NewTypedListNull[TypedObject[ContentTypeMetadataTaxonomyItemValue]](),
	})
	state, mutationDiags, consistencyDiags, _ := ProjectContentTypeMutationResponse(t.Context(), response, configured)
	require.False(t, mutationDiags.HasError())
	requireReconciliationPaths(t, consistencyDiags, "metadata.annotations")
	assert.True(t, state.Metadata.IsNull())
	assert.Equal(t, types.Int64Value(7), state.PublishedVersion)
}

func contentTypeMutationStateTestResponse() cm.ContentType {
	response := cm.ContentType{
		Sys:          cm.NewContentTypeSys("response-space", "response-environment", "response-content-type"),
		Name:         "Response name",
		Description:  cm.NewOptNilString("Response description"),
		DisplayField: cm.NewNilString("response-field"),
		Fields: []cm.ContentTypeFieldsItem{{
			ID:   "response-field",
			Name: "Response field",
			Type: "Array",
			Items: cm.NewOptContentTypeFieldsItemItems(cm.ContentTypeFieldsItemItems{
				Type:        cm.NewOptString("Symbol"),
				Validations: []jx.Raw{jx.Raw(`{"size":{"min":1}}`)},
			}),
		}},
		Metadata: cm.NewOptContentTypeMetadata(cm.ContentTypeMetadata{
			Taxonomy: []cm.ContentTypeMetadataTaxonomyItem{{
				Sys: cm.ContentTypeMetadataTaxonomyItemSys{
					Type:     cm.ContentTypeMetadataTaxonomyItemSysTypeLink,
					ID:       "taxonomy-concept",
					LinkType: cm.ContentTypeMetadataTaxonomyItemSysLinkTypeTaxonomyConcept,
				},
				Required: cm.NewOptBool(false),
			}},
		}),
	}
	response.Sys.Version = 8
	response.Sys.PublishedVersion.SetTo(7)

	return response
}

func contentTypeMutationStateTestPlan() ContentTypeModel {
	planTaxonomy := NewTypedList([]TypedObject[ContentTypeMetadataTaxonomyItemValue]{
		NewTypedObject(ContentTypeMetadataTaxonomyItemValue{
			TaxonomyConcept: NewTypedObject(ContentTypeMetadataTaxonomyItemConceptValue{
				ID:       types.StringValue("taxonomy-concept"),
				Required: types.BoolValue(false),
			}),
			TaxonomyConceptScheme: NewTypedObjectNull[ContentTypeMetadataTaxonomyItemConceptSchemeValue](),
		}),
	})

	return ContentTypeModel{
		IDIdentityModel:          NewIDIdentityModelFromMultipartID("response-space", "response-environment", "response-content-type"),
		ContentTypeIdentityModel: NewContentTypeIdentityModel("response-space", "response-environment", "response-content-type"),
		Name:                     types.StringValue("Response name"),
		Description:              types.StringValue("Response description"),
		DisplayField:             types.StringValue("response-field"),
		PublishedVersion:         types.Int64Value(99),
		Fields: NewTypedList([]TypedObject[ContentTypeFieldValue]{
			NewTypedObject(ContentTypeFieldValue{
				ID:           types.StringValue("response-field"),
				Name:         types.StringValue("Response field"),
				FieldType:    types.StringValue("Array"),
				DefaultValue: jsontypes.NewNormalizedNull(),
				Items: NewTypedObject(ContentTypeFieldItemsValue{
					ItemsType:   types.StringValue("Symbol"),
					Validations: NewTypedList([]jsontypes.Normalized{jsontypes.NewNormalizedValue(`{"size":{"min":1}}`)}),
				}),
				Validations:      NewTypedList([]jsontypes.Normalized{}),
				AllowedResources: NewTypedListNull[TypedObject[ContentTypeFieldAllowedResourceItemValue]](),
			}),
		}),
		Metadata: NewTypedObject(ContentTypeMetadataValue{
			Annotations: jsontypes.NewNormalizedNull(),
			Taxonomy:    planTaxonomy,
		}),
		Timeouts: TimeoutsNull(),
	}
}

func editorLayoutPlanGroup(id, name string, items TypedList[TypedObject[EditorInterfaceEditorLayoutItemGroupItemValue]]) TypedObject[EditorInterfaceEditorLayoutItemValue] {
	return NewTypedObject(EditorInterfaceEditorLayoutItemValue{
		Group: NewTypedObject(EditorInterfaceEditorLayoutItemGroupValue{
			GroupID: types.StringValue(id),
			Name:    types.StringValue(name),
			Items:   items,
		}),
	})
}

func editorLayoutResponseGroup(id, name string) cm.EditorInterfaceEditorLayoutItem {
	return cm.NewEditorInterfaceEditorLayoutGroupItemEditorInterfaceEditorLayoutItem(cm.EditorInterfaceEditorLayoutGroupItem{
		GroupId: id,
		Name:    name,
		Items:   []cm.EditorInterfaceEditorLayoutItem{},
	})
}

func TestEditorInterfaceMutationStateRejectsLossyLayoutProjection(t *testing.T) {
	t.Parallel()

	plannedLayout := NewTypedList([]TypedObject[EditorInterfaceEditorLayoutItemValue]{
		editorLayoutPlanGroup("layout-group", "Layout group", NewTypedList([]TypedObject[EditorInterfaceEditorLayoutItemGroupItemValue]{})),
	})
	response := cm.EditorInterface{
		Sys: cm.NewEditorInterfaceSys("space", "environment", "content_type", "default"),
		EditorLayout: cm.NewOptNilEditorInterfaceEditorLayoutItemArray([]cm.EditorInterfaceEditorLayoutItem{
			cm.NewEditorInterfaceEditorLayoutFieldItemEditorInterfaceEditorLayoutItem(cm.EditorInterfaceEditorLayoutFieldItem{FieldId: "title"}),
		}),
	}

	mutationState, mutationStateDiags, consistencyDiags, _ := ReconcileEditorInterfaceMutationResponse(t.Context(), response, EditorInterfaceModel{EditorLayout: plannedLayout})
	assert.False(t, mutationStateDiags.HasError())
	assert.Len(t, mutationStateDiags.Warnings(), 1)
	assert.True(t, consistencyDiags.HasError())
	assert.False(t, mutationState.EditorLayout.Equal(plannedLayout))
	assert.True(t, mutationState.EditorLayout.Elements()[0].Value().Group.IsNull())

	unknownPlanState, unknownPlanDiags, unknownConsistencyDiags, _ := ReconcileEditorInterfaceMutationResponse(t.Context(), response, EditorInterfaceModel{EditorLayout: NewTypedListUnknown[TypedObject[EditorInterfaceEditorLayoutItemValue]]()})
	assert.False(t, unknownPlanDiags.HasError())
	assert.Empty(t, unknownConsistencyDiags)
	assert.False(t, unknownPlanState.EditorLayout.IsUnknown())
	assert.True(t, unknownPlanState.EditorLayout.Elements()[0].Value().Group.IsNull())

	nullPlanState, nullPlanDiags, nullConsistencyDiags, _ := ReconcileEditorInterfaceMutationResponse(t.Context(), response, EditorInterfaceModel{EditorLayout: NewTypedListNull[TypedObject[EditorInterfaceEditorLayoutItemValue]]()})
	assert.False(t, nullPlanDiags.HasError())
	assert.True(t, nullConsistencyDiags.HasError())
	assert.False(t, nullPlanState.EditorLayout.IsNull())
	assert.True(t, nullPlanState.EditorLayout.Elements()[0].Value().Group.IsNull())
}

func TestEditorInterfaceMutationStateRejectsRepresentableLayoutContradiction(t *testing.T) {
	t.Parallel()

	plannedLayout := NewTypedList([]TypedObject[EditorInterfaceEditorLayoutItemValue]{
		editorLayoutPlanGroup("planned-group", "Planned group", NewTypedList([]TypedObject[EditorInterfaceEditorLayoutItemGroupItemValue]{})),
	})
	response := cm.EditorInterface{
		Sys: cm.NewEditorInterfaceSys("space", "environment", "content_type", "default"),
		EditorLayout: cm.NewOptNilEditorInterfaceEditorLayoutItemArray([]cm.EditorInterfaceEditorLayoutItem{
			editorLayoutResponseGroup("response-group", "Response group"),
		}),
	}

	mutationState, mutationStateDiags, consistencyDiags, _ := ReconcileEditorInterfaceMutationResponse(
		t.Context(), response, EditorInterfaceModel{EditorLayout: plannedLayout},
	)

	require.False(t, mutationStateDiags.HasError())
	require.True(t, consistencyDiags.HasError())
	assert.Equal(t, []string{"editor_layout"}, attributeDiagnosticPaths(t, consistencyDiags))
	assert.Equal(t, "Contentful returned a different Editor Interface layout", consistencyDiags.Errors()[0].Summary())
	assert.Equal(t, "response-group", mutationState.EditorLayout.Elements()[0].Value().Group.Value().GroupID.ValueString())

	nullPlanState, nullPlanResponseDiags, nullPlanConsistencyDiags, _ := ReconcileEditorInterfaceMutationResponse(
		t.Context(), response, EditorInterfaceModel{EditorLayout: NewTypedListNull[TypedObject[EditorInterfaceEditorLayoutItemValue]]()},
	)

	assert.Empty(t, nullPlanResponseDiags)
	require.True(t, nullPlanConsistencyDiags.HasError())
	assert.Equal(t, []string{"editor_layout"}, attributeDiagnosticPaths(t, nullPlanConsistencyDiags))
	require.Len(t, nullPlanState.EditorLayout.Elements(), 1)
	nullPlanLayoutItem := nullPlanState.EditorLayout.Elements()[0].Value()
	require.False(t, nullPlanLayoutItem.Group.IsNull())
	assert.Equal(t, "response-group", nullPlanLayoutItem.Group.Value().GroupID.ValueString())
	assert.Equal(t, "Response group", nullPlanLayoutItem.Group.Value().Name.ValueString())
	assert.Empty(t, nullPlanLayoutItem.Group.Value().Items.Elements())
}

func TestEditorInterfaceMutationStateReconcilesLayoutGroupItems(t *testing.T) {
	t.Parallel()

	// A known, empty planned list may have a nil backing slice.
	emptyItems := NewTypedList[TypedObject[EditorInterfaceEditorLayoutItemGroupItemValue]](nil)
	nestedGroup := func(
		items TypedList[TypedObject[EditorInterfaceEditorLayoutItemGroupItemGroupItemValue]],
	) TypedList[TypedObject[EditorInterfaceEditorLayoutItemGroupItemValue]] {
		return NewTypedList([]TypedObject[EditorInterfaceEditorLayoutItemGroupItemValue]{
			NewTypedObject(editorLayoutNestedGroupUnion(items)),
		})
	}
	layout := func(items TypedList[TypedObject[EditorInterfaceEditorLayoutItemGroupItemValue]]) TypedList[TypedObject[EditorInterfaceEditorLayoutItemValue]] {
		return NewTypedList([]TypedObject[EditorInterfaceEditorLayoutItemValue]{editorLayoutPlanGroup("main", "Main", items)})
	}
	nestedEmpty := nestedGroup(NewTypedList([]TypedObject[EditorInterfaceEditorLayoutItemGroupItemGroupItemValue]{}))

	for _, test := range []struct {
		name          string
		responseGroup map[string]any
		plannedItems  TypedList[TypedObject[EditorInterfaceEditorLayoutItemGroupItemValue]]
		wantItems     TypedList[TypedObject[EditorInterfaceEditorLayoutItemGroupItemValue]]
		wantMismatch  bool
	}{
		{
			name:          "empty outer items",
			responseGroup: map[string]any{"groupId": "main", "name": "Main", "items": []any{}},
			plannedItems:  emptyItems,
			wantItems:     emptyItems,
		},
		{
			name:          "omitted outer items",
			responseGroup: map[string]any{"groupId": "main", "name": "Main"},
			plannedItems:  emptyItems,
			wantItems:     NewTypedListNull[TypedObject[EditorInterfaceEditorLayoutItemGroupItemValue]](),
			wantMismatch:  true,
		},
		{
			name: "empty nested items",
			responseGroup: map[string]any{
				"groupId": "main", "name": "Main",
				"items": []map[string]any{{"groupId": "nested-group", "name": "nested name", "items": []any{}}},
			},
			plannedItems: nestedEmpty,
			wantItems:    nestedEmpty,
		},
		{
			name: "omitted nested items",
			responseGroup: map[string]any{
				"groupId": "main", "name": "Main",
				"items": []map[string]any{{"groupId": "nested-group", "name": "nested name"}},
			},
			plannedItems: nestedEmpty,
			wantItems:    nestedGroup(NewTypedListNull[TypedObject[EditorInterfaceEditorLayoutItemGroupItemGroupItemValue]]()),
			wantMismatch: true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			plan := completeEditorInterfaceMutationPlan()
			plan.EditorLayout = layout(test.plannedItems)
			response := completeEditorInterfaceMutationResponse()
			require.NoError(t, response.EditorLayout.UnmarshalJSON([]byte(testJSON([]map[string]any{test.responseGroup}))))

			state, responseDiags, consistencyDiags, identityConfirmed := ReconcileEditorInterfaceMutationResponse(t.Context(), response, plan)

			assert.True(t, identityConfirmed)
			assert.Empty(t, responseDiags)
			assert.Equal(t, layout(test.wantItems), state.EditorLayout)

			if test.wantMismatch {
				assert.Equal(t, []string{"editor_layout"}, attributeDiagnosticPaths(t, consistencyDiags))
			} else {
				assert.Empty(t, consistencyDiags)
			}
		})
	}
}

func TestEditorInterfaceMutationStateReconcilesOmittedLayout(t *testing.T) {
	t.Parallel()

	editorState, editorResponseDiags, editorConsistencyDiags, _ := ReconcileEditorInterfaceMutationResponse(
		t.Context(),
		cm.EditorInterface{Sys: cm.NewEditorInterfaceSys("space", "environment", "content_type", "default")},
		EditorInterfaceModel{EditorLayout: NewTypedListNull[TypedObject[EditorInterfaceEditorLayoutItemValue]]()},
	)
	assert.Empty(t, editorResponseDiags)
	assert.Empty(t, editorConsistencyDiags)
	assert.True(t, editorState.EditorLayout.IsNull())
}

func TestRoleMutationStateRejectsLossyPermissionsAndPoliciesProjection(t *testing.T) {
	t.Parallel()

	plannedPermissions := map[string][]types.String{
		"Entry": {types.StringValue("read")},
	}
	plannedPolicies := []*RolePolicyValue{
		rolePolicyValue("allow", []string{"read"}, jsontypes.NewNormalizedNull()),
	}
	response := cm.Role{
		Sys: cm.NewRoleSys("space", "role"),
		Permissions: cm.RolePermissions{
			"Entry": {Type: cm.RolePermissionsItemType("future-actions")},
		},
		Policies: []cm.RolePoliciesItem{{
			Effect:  cm.RolePoliciesItemEffect("future-effect"),
			Actions: cm.RolePoliciesItemActions{Type: cm.RolePoliciesItemActionsType("future-actions")},
		}},
	}

	mutationState, mutationStateDiags, consistencyDiags, _ := ReconcileRoleMutationResponse(t.Context(), response, RoleModel{RoleID: types.StringUnknown(), Name: types.StringUnknown(), Permissions: plannedPermissions, Policies: plannedPolicies}, types.StringNull())
	assert.False(t, mutationStateDiags.HasError())
	assert.Len(t, mutationStateDiags.Warnings(), 3)
	assert.True(t, consistencyDiags.HasError())
	assert.Len(t, consistencyDiags.Errors(), 2)
	assert.NotEqual(t, plannedPermissions, mutationState.Permissions)
	assert.NotEqual(t, plannedPolicies, mutationState.Policies)

	assert.Nil(t, mutationState.Permissions["Entry"])
	assert.Nil(t, mutationState.Policies[0].Actions)
	assert.True(t, mutationState.Policies[0].Effect.IsNull())
}

func TestRoleMutationStateRejectsRepresentablePermissionsContradiction(t *testing.T) {
	t.Parallel()

	plan := completeRoleMutationPlan()
	plan.ID = types.StringUnknown()
	plan.RoleID = types.StringUnknown()
	plan.Name = types.StringUnknown()
	response := completeRoleMutationResponse()
	response.Name = "Response role"
	response.Permissions["Entry"] = cm.NewStringArrayRolePermissionsItem([]string{"manage"})

	state, responseDiags, consistencyDiags, confirmed := ReconcileRoleMutationResponse(t.Context(), response, plan, types.StringNull())
	require.Empty(t, responseDiags)
	requireReconciliationPaths(t, consistencyDiags, "permissions")
	assert.True(t, confirmed)
	assert.Equal(t, "Contentful returned different role permissions", consistencyDiags.Errors()[0].Summary())
	assert.Equal(t, []types.String{types.StringValue("manage")}, state.Permissions["Entry"])
	assert.Equal(t, []types.String{types.StringValue("create"), types.StringValue("read")}, state.Policies[0].Actions)
	assert.Equal(t, "Response role", state.Name.ValueString())
}

func TestRoleMutationStateMatchesWholePoliciesAcrossReordering(t *testing.T) {
	t.Parallel()

	plan := completeRoleMutationPlan()
	plan.Policies = append(plan.Policies, rolePolicyValue("deny", []string{"delete"}, jsontypes.NewNormalizedNull()))
	response := completeRoleMutationResponse()
	response.Policies = append([]cm.RolePoliciesItem{{
		Actions: cm.NewStringArrayRolePoliciesItemActions([]string{"delete"}),
		Effect:  "deny",
	}}, response.Policies...)

	state, responseDiags, consistencyDiags, _ := ReconcileRoleMutationResponse(t.Context(), response, plan, plan.RoleID)
	require.Empty(t, responseDiags)
	requireReconciliationPaths(t, consistencyDiags)
	assert.Equal(t, plan.Policies, state.Policies)

	// Keep the response fixed. Swapping any one component between planned
	// policies preserves its multiset but changes which permissions it grants.
	want := []*RolePolicyValue{
		rolePolicyValue("deny", []string{"delete"}, jsontypes.NewNormalizedNull()),
		rolePolicyValue("allow", []string{"create", "read"}, jsontypes.NewNormalizedValue(`{"a":1,"b":2}`)),
	}
	check := func(first, second RolePolicyValue) {
		t.Helper()

		changed := plan
		changed.Policies = []*RolePolicyValue{&first, &second}
		state, responseDiags, consistencyDiags, _ := ReconcileRoleMutationResponse(t.Context(), response, changed, plan.RoleID)
		require.Empty(t, responseDiags)
		requireReconciliationPaths(t, consistencyDiags, "policies")
		assert.Equal(t, want, state.Policies)
	}

	first, second := *plan.Policies[0], *plan.Policies[1]
	first.Effect, second.Effect = second.Effect, first.Effect
	check(first, second)

	first, second = *plan.Policies[0], *plan.Policies[1]
	first.Actions, second.Actions = second.Actions, first.Actions
	check(first, second)

	first, second = *plan.Policies[0], *plan.Policies[1]
	first.Constraint, second.Constraint = second.Constraint, first.Constraint
	check(first, second)
}

func rolePolicyValue(effect string, actions []string, constraint jsontypes.Normalized) *RolePolicyValue {
	return &RolePolicyValue{
		Actions:    roleStringValues(actions),
		Constraint: constraint,
		Effect:     types.StringValue(effect),
	}
}

func rolePolicyResponse(effect string, actions []string, constraint string) cm.RolePoliciesItem {
	return cm.RolePoliciesItem{
		Actions:    cm.NewStringArrayRolePoliciesItemActions(actions),
		Constraint: []byte(constraint),
		Effect:     cm.RolePoliciesItemEffect(effect),
	}
}
