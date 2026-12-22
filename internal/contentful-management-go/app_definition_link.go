package contentfulmanagement

func NewAppDefinitionLink(id string) AppDefinitionLink {
	return AppDefinitionLink{
		Sys: AppDefinitionLinkSys{
			Type:     AppDefinitionLinkSysTypeLink,
			LinkType: AppDefinitionLinkSysLinkTypeAppDefinition,
			ID:       id,
		},
	}
}
