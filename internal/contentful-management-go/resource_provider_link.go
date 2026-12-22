package contentfulmanagement

func NewResourceProviderLink(id string) ResourceProviderLink {
	return ResourceProviderLink{
		Sys: ResourceProviderLinkSys{
			Type:     ResourceProviderLinkSysTypeLink,
			LinkType: ResourceProviderLinkSysLinkTypeResourceProvider,
			ID:       id,
		},
	}
}
