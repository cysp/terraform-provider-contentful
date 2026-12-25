package provider_test

import (
	"context"
	"maps"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
)

type InvalidAttrType struct {
	attr.Type
}

type InvalidAttrValue struct {
	attr.Value
}

//nolint:ireturn
func (v InvalidAttrValue) Type(_ context.Context) attr.Type {
	return InvalidAttrType{}
}

func GenerateInvalidValueFromAttributesTestcases(t *testing.T, attributes map[string]attr.Value) map[string]map[string]attr.Value {
	t.Helper()

	testcases := map[string]map[string]attr.Value{
		"empty": {},
	}

	for name := range attributes {
		absent := maps.Clone(attributes)
		delete(absent, name)
		testcases[name+"/absent"] = absent

		invalid := maps.Clone(attributes)
		invalid[name] = InvalidAttrValue{}
		testcases[name+"/invalid"] = invalid
	}

	return testcases
}
