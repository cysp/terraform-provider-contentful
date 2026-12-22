package contentfulmanagement

func NewOrganizationLink(id string) OrganizationLink {
	return OrganizationLink{
		Sys: OrganizationLinkSys{
			Type:     OrganizationLinkSysTypeLink,
			LinkType: OrganizationLinkSysLinkTypeOrganization,
			ID:       id,
		},
	}
}
