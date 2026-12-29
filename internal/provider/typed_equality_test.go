package provider_test

import (
	"testing"

	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
)

func TestTypedTypeEquality(t *testing.T) {
	t.Parallel()

	type model struct {
		Name types.String `tfsdk:"name"`
	}

	type other model

	objectType := TypedObject[model]{}.CustomType(t.Context())
	attributes := map[string]attr.Type{"name": types.StringType}
	listType := TypedList[types.String]{}.CustomType(t.Context())
	mapType := TypedMap[types.String]{}.CustomType(t.Context())

	for name, test := range map[string]struct {
		left  attr.Type
		right attr.Type
		equal bool
	}{
		"same object type":                  {left: objectType, right: objectType.WithAttributeTypes(attributes), equal: true},
		"missing attribute":                 {left: objectType, right: objectType.WithAttributeTypes(map[string]attr.Type{})},
		"extra attribute":                   {left: objectType, right: objectType.WithAttributeTypes(map[string]attr.Type{"name": types.StringType, "enabled": types.BoolType})},
		"different attribute type":          {left: objectType, right: objectType.WithAttributeTypes(map[string]attr.Type{"name": types.BoolType})},
		"different model":                   {left: objectType, right: TypedObject[other]{}.CustomType(t.Context())},
		"different object Go type":          {left: objectType, right: types.ObjectType{AttrTypes: attributes}},
		"same list type":                    {left: listType, right: TypedList[types.String]{}.CustomType(t.Context()), equal: true},
		"same map type":                     {left: mapType, right: TypedMap[types.String]{}.CustomType(t.Context()), equal: true},
		"different collections":             {left: listType, right: mapType},
		"different list element":            {left: listType, right: TypedList[types.Bool]{}.CustomType(t.Context())},
		"different map element":             {left: mapType, right: TypedMap[types.Bool]{}.CustomType(t.Context())},
		"different list Go type":            {left: listType, right: types.ListType{ElemType: types.StringType}},
		"different map Go type":             {left: mapType, right: types.MapType{ElemType: types.StringType}},
		"different overridden list element": {left: listType.WithElementType(types.StringType), right: listType.WithElementType(types.BoolType)},
		"different overridden map element":  {left: mapType.WithElementType(types.StringType), right: mapType.WithElementType(types.BoolType)},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, test.equal, test.left.Equal(test.right))
			assert.Equal(t, test.equal, test.right.Equal(test.left))
		})
	}
}

func TestTypedValueEquality(t *testing.T) {
	t.Parallel()

	type model struct {
		Name    types.String `tfsdk:"name"`
		Enabled types.Bool   `tfsdk:"enabled"`
	}

	first, second := types.StringValue("first"), types.StringValue("second")
	list := NewTypedList([]types.String{first, second})
	lookup := NewTypedMap(map[string]types.String{"a": first, "b": second})
	object := NewTypedObject(model{Name: first, Enabled: types.BoolValue(true)})

	for name, values := range map[string]map[string]attr.Value{
		"list": {
			"known":   list,
			"empty":   NewTypedList([]types.String{}),
			"null":    NewTypedListNull[types.String](),
			"unknown": NewTypedListUnknown[types.String](),
		},
		"map": {
			"known":   lookup,
			"empty":   NewTypedMap(map[string]types.String{}),
			"null":    NewTypedMapNull[types.String](),
			"unknown": NewTypedMapUnknown[types.String](),
		},
		"object": {
			"known":           object,
			"null attributes": NewTypedObject(model{}),
			"null":            NewTypedObjectNull[model](),
			"unknown":         NewTypedObjectUnknown[model](),
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			for state, left := range values {
				assert.False(t, left.Equal(first), "%s compared to a string", state)

				for other, right := range values {
					assert.Equal(t, state == other, left.Equal(right), "%s compared to %s", state, other)
				}
			}
		})
	}

	for name, test := range map[string]struct {
		left, right attr.Value
		equal       bool
	}{
		"list with same order":            {left: list, right: NewTypedList([]types.String{first, second}), equal: true},
		"list nil and empty":              {left: NewTypedList[types.String](nil), right: NewTypedList([]types.String{}), equal: true},
		"list reordered":                  {left: list, right: NewTypedList([]types.String{second, first})},
		"list duplicate":                  {left: list, right: NewTypedList([]types.String{first, first})},
		"list prefix":                     {left: list, right: NewTypedList([]types.String{first})},
		"map with same entries":           {left: lookup, right: NewTypedMap(map[string]types.String{"b": second, "a": first}), equal: true},
		"map nil and empty":               {left: NewTypedMap[types.String](nil), right: NewTypedMap(map[string]types.String{}), equal: true},
		"map changed key with null value": {left: NewTypedMap(map[string]types.String{"a": types.StringNull()}), right: NewTypedMap(map[string]types.String{"b": types.StringNull()})},
		"map changed key":                 {left: lookup, right: NewTypedMap(map[string]types.String{"a": first, "c": second})},
		"map changed value":               {left: lookup, right: NewTypedMap(map[string]types.String{"a": first, "b": first})},
		"map subset":                      {left: lookup, right: NewTypedMap(map[string]types.String{"a": first})},
		"object with same fields":         {left: object, right: NewTypedObject(model{Name: first, Enabled: types.BoolValue(true)}), equal: true},
		"object changed name":             {left: object, right: NewTypedObject(model{Name: second, Enabled: types.BoolValue(true)})},
		"object changed enabled":          {left: object, right: NewTypedObject(model{Name: first, Enabled: types.BoolValue(false)})},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, test.equal, test.left.Equal(test.right))
			assert.Equal(t, test.equal, test.right.Equal(test.left))
		})
	}
}
