package provider

import (
	"context"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const maxTaxonomyIDLength = 64

func taxonomyIDValidators() []validator.String {
	return []validator.String{
		stringvalidator.LengthBetween(1, maxTaxonomyIDLength),
		stringvalidator.RegexMatches(regexp.MustCompile(`^[A-Za-z0-9._-]+$`), "must contain only letters, digits, dots, hyphens, or underscores"),
	}
}

func taxonomyIdentityAttributes(entityName, resourceIDDescription string) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"id": schema.StringAttribute{Description: resourceIDDescription, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"organization_id": schema.StringAttribute{
			Description:   "ID of the organization that owns the " + entityName + ". Changing this value replaces the resource.",
			Required:      true,
			PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
		},
	}
}

func localizedStringAttribute(description string, required bool) schema.MapAttribute {
	return schema.MapAttribute{
		Description: description,
		Required:    required,
		Optional:    !required,
		ElementType: types.StringType,
		Validators: []validator.Map{
			mapvalidator.NoNullValues(),
		},
	}
}

const taxonomyLabelMapDescription = "Omit this argument to use the labels from Contentful. An update replaces the whole map when its labels, their order, or the required locale entries change. Use `{}` to clear the labels."

const taxonomyRelationshipDescription = "Omit this argument to use the IDs from Contentful. An update replaces the entire list only when the planned IDs or their order differ from prior state. Use `[]` to clear it."

const taxonomyRelationshipRecovery = "If a linked concept is deleted after planning, an update can succeed in Contentful while Terraform reports a relationship mismatch. Review a fresh plan before applying again."

func optionalComputedStringList(description string) schema.ListAttribute {
	return schema.ListAttribute{
		Description: description,
		Optional:    true,
		Computed:    true,
		ElementType: types.StringType,
		Validators: []validator.List{
			listvalidator.NoNullValues(),
		},
	}
}

func TaxonomyConceptResourceSchema(ctx context.Context) schema.Schema {
	attributes := taxonomyIdentityAttributes("taxonomy concept", "Composite Terraform resource identifier in organization_id/concept_id form.")
	attributes["concept_id"] = schema.StringAttribute{Description: "ID to assign to the taxonomy concept. Must contain 1–64 ASCII letters, digits, dots, hyphens, or underscores. Changing this value replaces the resource.", Required: true, Validators: taxonomyIDValidators(), PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}}
	attributes["uri"] = schema.StringAttribute{Description: "Nonempty URI identifying the concept.", Optional: true, Validators: []validator.String{stringvalidator.LengthAtLeast(1)}}
	attributes["pref_label"] = localizedStringAttribute("Preferred labels keyed by locale code, for example `{ \"en-US\" = \"Furniture\" }`.", true)
	attributes["alt_labels"] = schema.MapAttribute{
		Description: "Alternative labels keyed by locale code, with a list of labels for each locale. " + taxonomyLabelMapDescription,
		Optional:    true,
		Computed:    true,
		ElementType: types.ListType{ElemType: types.StringType},
		Validators: []validator.Map{
			mapvalidator.NoNullValues(),
			mapvalidator.ValueListsAre(listvalidator.NoNullValues()),
		},
	}
	attributes["hidden_labels"] = schema.MapAttribute{
		Description: "Hidden labels keyed by locale code, with a list of labels for each locale. " + taxonomyLabelMapDescription,
		Optional:    true,
		Computed:    true,
		ElementType: types.ListType{ElemType: types.StringType},
		Validators: []validator.Map{
			mapvalidator.NoNullValues(),
			mapvalidator.ValueListsAre(listvalidator.NoNullValues()),
		},
	}

	attributes["notations"] = optionalComputedStringList("Ordered notation values. Omit this argument to use the notations from Contentful. An update replaces the entire list only when the planned values or their order differ from prior state. Use `[]` to clear it.")
	for name, description := range map[string]string{
		"note": "Notes keyed by locale code.", "change_note": "Change notes keyed by locale code.", "definition": "Definitions keyed by locale code.",
		"editorial_note": "Editorial notes keyed by locale code.", "example": "Examples keyed by locale code.", "history_note": "History notes keyed by locale code.", "scope_note": "Scope notes keyed by locale code.",
	} {
		attributes[name] = localizedStringAttribute(description, false)
	}

	attributes["broader_concept_ids"] = optionalComputedStringList("Ordered IDs of broader concepts. " + taxonomyRelationshipDescription)
	attributes["related_concept_ids"] = optionalComputedStringList("Ordered IDs of related concepts. " + taxonomyRelationshipDescription)
	attributes["concept_scheme_ids"] = schema.SetAttribute{Description: "IDs of schemes containing the concept.", Computed: true, ElementType: types.StringType}
	attributes["timeouts"] = timeouts.Attributes(ctx, crudTimeoutOptions())

	return schema.Schema{Description: "Manages a Contentful taxonomy concept in an organization, including its labels, notes, and relationships to other concepts. Assign concepts to Entries through their `metadata.concepts` attribute. " + taxonomyRelationshipRecovery, Attributes: attributes}
}

func TaxonomyConceptSchemeResourceSchema(ctx context.Context) schema.Schema {
	attributes := taxonomyIdentityAttributes("taxonomy concept scheme", "Composite Terraform resource identifier in organization_id/concept_scheme_id form.")
	attributes["concept_scheme_id"] = schema.StringAttribute{Description: "ID to assign to the taxonomy concept scheme. Must contain 1–64 ASCII letters, digits, dots, hyphens, or underscores. Changing this value replaces the resource.", Required: true, Validators: taxonomyIDValidators(), PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}}
	attributes["uri"] = schema.StringAttribute{Description: "Nonempty URI identifying the concept scheme.", Optional: true, Validators: []validator.String{stringvalidator.LengthAtLeast(1)}}
	attributes["pref_label"] = localizedStringAttribute("Preferred labels keyed by locale code, for example `{ \"en-US\" = \"Furniture\" }`.", true)
	attributes["definition"] = localizedStringAttribute("Definitions keyed by locale code.", false)
	attributes["top_concept_ids"] = optionalComputedStringList("Ordered IDs of top concepts. Every top concept must also occur in `concept_ids`. " + taxonomyRelationshipDescription)
	attributes["concept_ids"] = optionalComputedStringList("Ordered IDs of concepts in the scheme. " + taxonomyRelationshipDescription)
	attributes["total_concepts"] = schema.Int64Attribute{Description: "Number of concepts in the scheme.", Computed: true}
	attributes["timeouts"] = timeouts.Attributes(ctx, crudTimeoutOptions())

	return schema.Schema{Description: "Manages a Contentful taxonomy concept scheme in an organization. A scheme groups existing concepts and identifies its top concepts. " + taxonomyRelationshipRecovery, Attributes: attributes}
}
