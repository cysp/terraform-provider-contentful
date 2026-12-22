package contentfulmanagement

type scopedMap[Scope comparable, Value any] struct {
	m map[Scope]map[string]Value
}

//nolint:ireturn
func (sm *scopedMap[Scope, Value]) Get(scope Scope, key string) Value {
	return sm.m[scope][key]
}

func (sm *scopedMap[Scope, Value]) Set(scope Scope, key string, value Value) {
	if sm.m == nil {
		sm.m = make(map[Scope]map[string]Value)
	}

	if sm.m[scope] == nil {
		sm.m[scope] = make(map[string]Value)
	}

	sm.m[scope][key] = value
}

func (sm *scopedMap[Scope, Value]) Delete(scope Scope, key string) {
	delete(sm.m[scope], key)
}

func listValues[Value any](bucket map[string]Value) []Value {
	values := make([]Value, 0, len(bucket))
	for _, value := range bucket {
		values = append(values, value)
	}

	return values
}
