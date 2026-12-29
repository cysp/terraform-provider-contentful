package provider

import (
	"sync"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
)

// EditorInterfaceVersionOffsets tracks version increments caused by
// reactivating Content Types with existing Editor Interfaces.
type EditorInterfaceVersionOffsets struct {
	mu sync.RWMutex

	countByContentType cm.SpaceEnvironmentMap[int]
}

func (c *EditorInterfaceVersionOffsets) Get(spaceID, environmentID, contentTypeID string) int {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.countByContentType.Get(spaceID, environmentID, contentTypeID)
}

func (c *EditorInterfaceVersionOffsets) Reset(spaceID, environmentID, contentTypeID string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.countByContentType.Delete(spaceID, environmentID, contentTypeID)
}

func (c *EditorInterfaceVersionOffsets) Increment(spaceID, environmentID, contentTypeID string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	count := c.countByContentType.Get(spaceID, environmentID, contentTypeID)
	c.countByContentType.Set(spaceID, environmentID, contentTypeID, count+1)
}
