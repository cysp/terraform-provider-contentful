package cmtesting

type OrganizationMap[Value any] struct {
	m map[string]map[string]Value
}

//nolint:ireturn
func (sm *OrganizationMap[Value]) Get(organizationID string, key string) Value {
	return sm.m[organizationID][key]
}

func (sm *OrganizationMap[Value]) Set(organizationID string, key string, value Value) {
	if sm.m == nil {
		sm.m = make(map[string]map[string]Value)
	}

	if sm.m[organizationID] == nil {
		sm.m[organizationID] = make(map[string]Value)
	}

	sm.m[organizationID][key] = value
}

func (sm *OrganizationMap[Value]) Delete(organizationID string, key string) {
	delete(sm.m[organizationID], key)
}

func (sm *OrganizationMap[Value]) Values(organizationID string) []Value {
	organizationValues := sm.m[organizationID]
	values := make([]Value, 0, len(organizationValues))

	for _, value := range organizationValues {
		values = append(values, value)
	}

	return values
}
