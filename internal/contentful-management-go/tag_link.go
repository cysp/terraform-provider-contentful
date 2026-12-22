package contentfulmanagement

func NewTagLink(id string) TagLink {
	return TagLink{
		Sys: TagLinkSys{
			Type:     TagLinkSysTypeLink,
			LinkType: TagLinkSysLinkTypeTag,
			ID:       id,
		},
	}
}
