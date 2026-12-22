package contentfulmanagement

func NewPreviewAPIKeyLink(id string) PreviewAPIKeyLink {
	return PreviewAPIKeyLink{
		Sys: PreviewAPIKeyLinkSys{
			Type:     PreviewAPIKeyLinkSysTypeLink,
			LinkType: PreviewAPIKeyLinkSysLinkTypePreviewApiKey,
			ID:       id,
		},
	}
}
