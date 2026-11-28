package contentfulmanagement

func NewEnvironmentAliasLink(id string) EnvironmentAliasLink {
	return EnvironmentAliasLink{
		Sys: EnvironmentAliasLinkSys{
			Type:     EnvironmentAliasLinkSysTypeLink,
			LinkType: EnvironmentAliasLinkSysLinkTypeEnvironmentAlias,
			ID:       id,
		},
	}
}
