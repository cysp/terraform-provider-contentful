package cmtesting

func convertSlice[I any, O any](i []I, convert func(I) O) []O {
	if i == nil {
		return nil
	}

	out := make([]O, len(i))

	for index, item := range i {
		out[index] = convert(item)
	}

	return out
}

func convertMap[I any, O any](i map[string]I, convert func(I) O) map[string]O {
	if i == nil {
		return nil
	}

	out := make(map[string]O, len(i))

	for key, item := range i {
		out[key] = convert(item)
	}

	return out
}
