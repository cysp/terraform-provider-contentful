package contentfulmanagement

type SpaceMap[Value any] struct {
	scopedMap[string, Value]
}

func (sm *SpaceMap[Value]) List(spaceID string) []Value {
	return listValues(sm.m[spaceID])
}
