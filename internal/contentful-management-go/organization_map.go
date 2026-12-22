package contentfulmanagement

type OrganizationMap[Value any] struct {
	scopedMap[string, Value]
}

func (sm *OrganizationMap[Value]) Values(organizationID string) []Value {
	return listValues(sm.m[organizationID])
}
