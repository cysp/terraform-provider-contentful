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
