package contentfulmanagement_test

import (
	"sync"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/stretchr/testify/assert"
)

// Mock handlers can read an unseeded store concurrently. Lazy initialization
// during a lookup would race even when there are no writers.
func TestScopedMapsConcurrentZeroValueReads(t *testing.T) {
	t.Parallel()

	t.Run("organization", func(t *testing.T) {
		t.Parallel()

		var store cm.OrganizationMap[int]

		checkConcurrentZeroValueReads(t, []int{}, func() (int, []int) {
			return store.Get("org", "key"), store.Values("org")
		})
	})

	t.Run("space", func(t *testing.T) {
		t.Parallel()

		var store cm.SpaceMap[int]

		checkConcurrentZeroValueReads(t, []int{}, func() (int, []int) {
			return store.Get("space", "key"), store.List("space")
		})
	})

	t.Run("space environment", func(t *testing.T) {
		t.Parallel()

		var store cm.SpaceEnvironmentMap[int]

		checkConcurrentZeroValueReads(t, nil, func() (int, []int) {
			return store.Get("space", "env", "key"), store.List("space", "env")
		})
	})
}

func checkConcurrentZeroValueReads(t *testing.T, wantValues []int, read func() (int, []int)) {
	t.Helper()

	var results [2]struct {
		value  int
		values []int
	}

	var readers sync.WaitGroup

	for i := range results {
		readers.Go(func() {
			results[i].value, results[i].values = read()
		})
	}

	readers.Wait()

	for _, result := range results {
		assert.Zero(t, result.value)
		assert.Equal(t, wantValues, result.values)
	}
}

func TestScopedMapIsolation(t *testing.T) {
	t.Parallel()

	var (
		organizations cm.OrganizationMap[string]
		spaces        cm.SpaceMap[string]
	)

	for name, store := range map[string]struct {
		set    func(scope, key, value string)
		get    func(scope, key string) string
		list   func(scope string) []string
		remove func(scope, key string)
	}{
		"organization": {set: organizations.Set, get: organizations.Get, list: organizations.Values, remove: organizations.Delete},
		"space":        {set: spaces.Set, get: spaces.Get, list: spaces.List, remove: spaces.Delete},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			store.remove("scope", "shared")
			assert.Equal(t, []string{}, store.list("scope"))

			store.set("scope", "shared", "one")
			store.set("scope", "other", "two")
			store.set("another", "shared", "three")
			assert.ElementsMatch(t, []string{"one", "two"}, store.list("scope"))
			assert.Equal(t, "one", store.get("scope", "shared"))
			assert.Empty(t, store.get("missing", "shared"))

			store.remove("scope", "shared")
			assert.Empty(t, store.get("scope", "shared"))
			assert.Equal(t, []string{"two"}, store.list("scope"))
			assert.Equal(t, "three", store.get("another", "shared"))
		})
	}
}

func TestSpaceEnvironmentMapIsolation(t *testing.T) {
	t.Parallel()

	var store cm.SpaceEnvironmentMap[string]
	store.Delete("space", "env", "shared")
	assert.Nil(t, store.List("space", "env"))

	store.Set("space", "env", "shared", "one")
	store.Set("space", "env", "other", "two")
	store.Set("space", "master", "shared", "three")
	store.Set("another", "env", "shared", "four")
	assert.ElementsMatch(t, []string{"one", "two"}, store.List("space", "env"))
	assert.Equal(t, "one", store.Get("space", "env", "shared"))
	assert.Empty(t, store.Get("missing", "env", "shared"))
	assert.Empty(t, store.Get("space", "missing", "shared"))
	assert.Nil(t, store.List("missing", "env"))
	assert.Nil(t, store.List("space", "missing"))

	store.Delete("space", "env", "shared")
	assert.Empty(t, store.Get("space", "env", "shared"))
	assert.Equal(t, []string{"two"}, store.List("space", "env"))
	assert.Equal(t, "three", store.Get("space", "master", "shared"))
	assert.Equal(t, "four", store.Get("another", "env", "shared"))

	store.Delete("space", "env", "other")
	assert.Equal(t, []string{}, store.List("space", "env"))

	store.Set("space", "env", "shared", "replacement")
	store.DeleteEnvironment("space", "env")
	assert.Nil(t, store.List("space", "env"))
	assert.Equal(t, "three", store.Get("space", "master", "shared"))
	assert.Equal(t, "four", store.Get("another", "env", "shared"))
}
