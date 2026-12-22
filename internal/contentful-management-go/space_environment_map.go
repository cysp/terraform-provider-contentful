package contentfulmanagement

type environmentScope struct {
	spaceID, environmentID string
}

type SpaceEnvironmentMap[Value any] struct {
	scopedMap[environmentScope, Value]
}

func (sm *SpaceEnvironmentMap[Value]) List(spaceID, environmentID string) []Value {
	bucket := sm.m[environmentScope{spaceID, environmentID}]
	if bucket == nil {
		return nil
	}

	return listValues(bucket)
}

//nolint:ireturn
func (sm *SpaceEnvironmentMap[Value]) Get(spaceID, environmentID, key string) Value {
	return sm.scopedMap.Get(environmentScope{spaceID, environmentID}, key)
}

func (sm *SpaceEnvironmentMap[Value]) Set(spaceID, environmentID, key string, value Value) {
	sm.scopedMap.Set(environmentScope{spaceID, environmentID}, key, value)
}

func (sm *SpaceEnvironmentMap[Value]) Delete(spaceID, environmentID, key string) {
	sm.scopedMap.Delete(environmentScope{spaceID, environmentID}, key)
}

// DeleteEnvironment removes all values owned by this environment in the space.
func (sm *SpaceEnvironmentMap[Value]) DeleteEnvironment(spaceID, environmentID string) {
	delete(sm.m, environmentScope{spaceID, environmentID})
}
