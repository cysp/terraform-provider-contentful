package contentfulmanagement

type SpaceEnvironmentMap[Value any] struct {
	m map[string]map[string]map[string]Value
}

func (sm *SpaceEnvironmentMap[Value]) List(spaceID string, environmentID string) []Value {
	environmentValues := sm.m[spaceID][environmentID]
	if environmentValues == nil {
		return nil
	}

	value := make([]Value, 0, len(environmentValues))
	for _, v := range environmentValues {
		value = append(value, v)
	}

	return value
}

//nolint:ireturn
func (sm *SpaceEnvironmentMap[Value]) Get(spaceID string, environmentID string, key string) Value {
	return sm.m[spaceID][environmentID][key]
}

func (sm *SpaceEnvironmentMap[Value]) Set(spaceID string, environmentID string, key string, value Value) {
	if sm.m == nil {
		sm.m = make(map[string]map[string]map[string]Value)
	}

	if sm.m[spaceID] == nil {
		sm.m[spaceID] = make(map[string]map[string]Value)
	}

	if sm.m[spaceID][environmentID] == nil {
		sm.m[spaceID][environmentID] = make(map[string]Value)
	}

	sm.m[spaceID][environmentID][key] = value
}

func (sm *SpaceEnvironmentMap[Value]) Delete(spaceID string, environmentID string, key string) {
	delete(sm.m[spaceID][environmentID], key)
}

// DeleteEnvironment removes all values owned by this environment in the space.
func (sm *SpaceEnvironmentMap[Value]) DeleteEnvironment(spaceID, environmentID string) {
	delete(sm.m[spaceID], environmentID)
}
