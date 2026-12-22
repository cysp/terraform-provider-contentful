package contentfulmanagement

func NewContentTypeLink(id string) ContentTypeLink {
	return ContentTypeLink{
		Sys: ContentTypeLinkSys{
			Type:     ContentTypeLinkSysTypeLink,
			LinkType: ContentTypeLinkSysLinkTypeContentType,
			ID:       id,
		},
	}
}
