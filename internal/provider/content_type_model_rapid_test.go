package provider_test

import (
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	cmt "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go/testing"
	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/cysp/terraform-provider-contentful/internal/provider/testdata"
	"github.com/go-faster/jx"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"
)

func TestContentTypeModelRoundTrip(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	rapid.Check(t, func(t *rapid.T) {
		spaceID := testdata.AlphanumericStringOfN(1, 10).Draw(t, "spaceID")
		environmentID := testdata.AlphanumericStringOfN(1, 10).Draw(t, "environmentID")
		contentTypeID := testdata.AlphanumericStringOfN(1, 10).Draw(t, "contentTypeID")

		model := testdata.ContentTypeModel(spaceID, environmentID, contentTypeID).Draw(t, "model")

		request, diags := model.ToContentTypeRequestData(ctx, ContentTypeModel{})
		require.Empty(t, diags)

		// Check the outbound values before a matching response conversion
		// could hide a field swap or restore a dropped value.
		require.Equal(t, model.Name.ValueString(), request.Name)
		require.Equal(t, cm.NewOptNilString(model.Description.ValueString()), request.Description)
		require.Equal(t, model.DisplayField.ValueString(), request.DisplayField)
		require.Len(t, request.Fields, len(model.Fields.Elements()))

		for i, field := range model.Fields.Elements() {
			require.Equal(t, expectedContentTypeField(field.Value()), request.Fields[i], "fields[%d]", i)
		}

		require.Equal(t, !model.Metadata.IsNull(), request.Metadata.IsSet())

		if metadata, ok := model.Metadata.GetValue(); ok {
			var annotations jx.Raw
			if !metadata.Annotations.IsNull() {
				annotations = jx.Raw(metadata.Annotations.ValueString())
			}

			require.Equal(t, annotations, request.Metadata.Value.Annotations)
		}

		contentType := cmt.NewContentTypeFromRequestFields(spaceID, environmentID, contentTypeID, request)

		result, diags := NewContentTypeResourceModelFromResponse(contentType)
		require.Empty(t, diags)

		canonicalizeValidations := func(validations []jsontypes.Normalized) {
			for i, value := range validations {
				validations[i] = canonicalModelJSONValue(t, value)
			}
		}

		for i, object := range result.Fields.Elements() {
			field, ok := object.GetValue()
			if !ok {
				continue
			}

			field.DefaultValue = canonicalModelJSONValue(t, field.DefaultValue)
			canonicalizeValidations(field.Validations.Elements())
			canonicalizeValidations(field.Items.Value().Validations.Elements())
			result.Fields.Elements()[i] = NewTypedObject(field)
		}

		if metadata, ok := result.Metadata.GetValue(); ok {
			metadata.Annotations = canonicalModelJSONValue(t, metadata.Annotations)
			result.Metadata = NewTypedObject(metadata)
		}

		assert.Equal(t, model, result)
	})
}

func expectedContentTypeField(field ContentTypeFieldValue) cm.ContentTypeField {
	validations := func(values []jsontypes.Normalized) []jx.Raw {
		raw := make([]jx.Raw, len(values))
		for i, v := range values {
			raw[i] = jx.Raw(v.ValueString())
		}

		return raw
	}

	want := cm.ContentTypeField{
		ID: field.ID.ValueString(), Name: field.Name.ValueString(), Type: field.FieldType.ValueString(),
		Localized: cm.NewOptBool(field.Localized.ValueBool()), Required: cm.NewOptBool(field.Required.ValueBool()),
		Disabled:    cm.NewOptPointerBool(field.Disabled.ValueBoolPointer()),
		Omitted:     cm.NewOptPointerBool(field.Omitted.ValueBoolPointer()),
		LinkType:    cm.NewOptPointerString(field.LinkType.ValueStringPointer()),
		Validations: validations(field.Validations.Elements()),
	}
	if !field.DefaultValue.IsNull() {
		want.DefaultValue = jx.Raw(field.DefaultValue.ValueString())
	}

	if items, ok := field.Items.GetValue(); ok {
		want.Items.SetTo(cm.ContentTypeFieldItems{
			Type:        cm.NewOptString(items.ItemsType.ValueString()),
			LinkType:    cm.NewOptPointerString(items.LinkType.ValueStringPointer()),
			Validations: validations(items.Validations.Elements()),
		})
	}

	if !field.AllowedResources.IsNull() {
		expectedResources := make([]cm.ContentTypeFieldAllowedResource, len(field.AllowedResources.Elements()))
		for index, resource := range field.AllowedResources.Elements() {
			if entry, present := resource.Value().ContentfulEntry.GetValue(); present {
				contentTypes := make([]string, len(entry.ContentTypes.Elements()))
				for contentTypeIndex, contentType := range entry.ContentTypes.Elements() {
					contentTypes[contentTypeIndex] = contentType.ValueString()
				}

				expectedResources[index] = cm.ContentTypeFieldAllowedResource{
					Type: "Contentful:Entry", Source: cm.NewOptString(entry.Source.ValueString()), ContentTypes: contentTypes,
				}
			} else {
				expectedResources[index] = cm.ContentTypeFieldAllowedResource{Type: resource.Value().External.Value().TypeID.ValueString()}
			}
		}

		want.AllowedResources.SetTo(expectedResources)
	}

	return want
}
