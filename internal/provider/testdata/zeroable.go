package testdata

import "pgregory.net/rapid"

func RandomZeroable[T any](elem *rapid.Generator[T]) *rapid.Generator[T] {
	present := rapid.Bool()

	return rapid.Custom(func(t *rapid.T) T {
		if !present.Draw(t, "present") {
			var zero T
			return zero
		}

		return elem.Draw(t, "value")
	})
}
