package contentfulmanagement

type SpaceMap[Value any] struct {
	m map[string]map[string]Value
}

//nolint:ireturn
func (sm *SpaceMap[Value]) Get(spaceID string, key string) Value {
	return sm.m[spaceID][key]
}

func (sm *SpaceMap[Value]) Set(spaceID string, key string, value Value) {
	if sm.m == nil {
		sm.m = make(map[string]map[string]Value)
	}

	if sm.m[spaceID] == nil {
		sm.m[spaceID] = make(map[string]Value)
	}

	sm.m[spaceID][key] = value
}

func (sm *SpaceMap[Value]) Delete(spaceID string, key string) {
	delete(sm.m[spaceID], key)
}

func (sm *SpaceMap[Value]) List(spaceID string) []Value {
	values := make([]Value, 0, len(sm.m[spaceID]))
	for _, value := range sm.m[spaceID] {
		values = append(values, value)
	}

	return values
}
