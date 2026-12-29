package provider_test

import (
	"sync"
	"sync/atomic"
	"testing"

	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/stretchr/testify/assert"
)

func TestEditorInterfaceVersionOffsetsReturnZeroForUnseenContentType(t *testing.T) {
	t.Parallel()

	counter := EditorInterfaceVersionOffsets{}

	assert.Equal(t, 0, counter.Get("non-existent", "non-existent", "non-existent"))
}

func TestEditorInterfaceVersionOffsetsIsolatesActivations(t *testing.T) {
	t.Parallel()

	counter := EditorInterfaceVersionOffsets{}
	counter.Increment("space-a", "environment-a", "article")
	assert.Equal(t, 1, counter.Get("space-a", "environment-a", "article"))

	counter.Increment("space-a", "environment-b", "article")
	counter.Increment("space-a", "environment-a", "article")

	assert.Equal(t, 2, counter.Get("space-a", "environment-a", "article"))
	assert.Equal(t, 1, counter.Get("space-a", "environment-b", "article"))
	assert.Zero(t, counter.Get("space-b", "environment-a", "article"))
	assert.Zero(t, counter.Get("space-a", "environment-a", "author"))

	counter.Increment("space-b", "environment-a", "article")
	counter.Increment("space-a", "environment-a", "author")
	counter.Reset("space-a", "environment-a", "article")

	assert.Zero(t, counter.Get("space-a", "environment-a", "article"))
	assert.Equal(t, 1, counter.Get("space-a", "environment-b", "article"))
	assert.Equal(t, 1, counter.Get("space-b", "environment-a", "article"))
	assert.Equal(t, 1, counter.Get("space-a", "environment-a", "author"))
}

func TestEditorInterfaceVersionOffsetsConcurrent(t *testing.T) {
	t.Parallel()

	counter := EditorInterfaceVersionOffsets{}
	contentTypeID := "test-id"

	var waitGroup sync.WaitGroup

	numGoroutines := 100
	incrementsPerGoroutine := 1000

	for range numGoroutines {
		waitGroup.Go(func() {
			for range incrementsPerGoroutine {
				counter.Increment("spaceID", "environmentID", contentTypeID)
			}
		})
	}

	waitGroup.Wait()

	expected := numGoroutines * incrementsPerGoroutine

	assert.Equal(t, expected, counter.Get("spaceID", "environmentID", contentTypeID))

	counter.Reset("spaceID", "environmentID", contentTypeID)

	assert.Equal(t, 0, counter.Get("spaceID", "environmentID", contentTypeID))
}

func TestEditorInterfaceVersionOffsetsConcurrentReadsOfUnseenContentTypes(t *testing.T) {
	t.Parallel()

	var (
		waitGroup  sync.WaitGroup
		unexpected atomic.Int64
	)

	counter := EditorInterfaceVersionOffsets{}
	start := make(chan struct{})

	for range 100 {
		waitGroup.Go(func() {
			<-start

			for range 1000 {
				if counter.Get("spaceID", "environmentID", "contentTypeID") != 0 {
					unexpected.Add(1)
				}
			}
		})
	}

	close(start)
	waitGroup.Wait()

	assert.Zero(t, unexpected.Load())
}
