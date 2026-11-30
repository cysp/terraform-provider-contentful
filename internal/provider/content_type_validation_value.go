package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// ContentTypeValidation retains the native attributes, including partially
// known children, until the request or state projection boundary.
type (
	ContentTypeValidation     struct{ basetypes.ObjectValue }
	contentTypeValidationType struct{ basetypes.ObjectType }
)

//nolint:ireturn
func (v ContentTypeValidation) Type(context.Context) attr.Type {
	return contentTypeValidationType{ruleObjectType}
}

func (v ContentTypeValidation) Equal(other attr.Value) bool {
	o, ok := other.(ContentTypeValidation)

	return ok && v.ObjectValue.Equal(o.ObjectValue)
}

func (t contentTypeValidationType) Equal(other attr.Type) bool {
	_, ok := other.(contentTypeValidationType)

	return ok
}

//nolint:ireturn
func (t contentTypeValidationType) ValueType(context.Context) attr.Value {
	return ContentTypeValidation{}
}

//nolint:ireturn
func (t contentTypeValidationType) ValueFromObject(_ context.Context, v basetypes.ObjectValue) (basetypes.ObjectValuable, diag.Diagnostics) {
	return ContentTypeValidation{v}, nil
}

//nolint:ireturn
func (t contentTypeValidationType) ValueFromTerraform(ctx context.Context, v tftypes.Value) (attr.Value, error) {
	value, err := t.ObjectType.ValueFromTerraform(ctx, v)
	if err != nil {
		return nil, fmt.Errorf("decoding validation object: %w", err)
	}

	return ContentTypeValidation{value.(basetypes.ObjectValue)}, nil //nolint:forcetypeassert // ObjectType always returns ObjectValue.
}
