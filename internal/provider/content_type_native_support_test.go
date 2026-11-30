package provider_test

import (
	"context"

	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func nativeTestRules(ctx context.Context, t interface {
	Fatalf(format string, args ...any)
}, raws ...string,
) TypedList[ContentTypeValidation] {
	typ := ContentTypeValidation{}.Type(ctx)

	result := make([]ContentTypeValidation, len(raws))
	for i, raw := range raws {
		wire, err := tftypes.ValueFromJSONWithOpts([]byte(raw), typ.TerraformType(ctx), tftypes.ValueFromJSONOpts{})
		if err != nil {
			t.Fatalf("decode native fixture: %v", err)
		}

		val, err := typ.ValueFromTerraform(ctx, wire)
		if err != nil {
			t.Fatalf("decode native fixture: %v", err)
		}

		var ok bool

		result[i], ok = val.(ContentTypeValidation)
		if !ok {
			t.Fatalf("unexpected fixture type %T", val)
		}
	}

	return NewTypedList(result)
}
