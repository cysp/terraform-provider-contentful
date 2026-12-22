package contentfulmanagement

func NewSpaceLink(id string) SpaceLink {
	return SpaceLink{
		Sys: SpaceLinkSys{
			Type:     SpaceLinkSysTypeLink,
			LinkType: SpaceLinkSysLinkTypeSpace,
			ID:       id,
		},
	}
}
