package contentfulmanagement

func NewAppBundleLink(id string) AppBundleLink {
	return AppBundleLink{
		Sys: AppBundleLinkSys{
			Type:     AppBundleLinkSysTypeLink,
			LinkType: AppBundleLinkSysLinkTypeAppBundle,
			ID:       id,
		},
	}
}
