package provider

import "github.com/hashicorp/terraform-plugin-framework/diag"

func setProviderData(data any, out *ContentfulProviderData) diag.Diagnostics {
	if data == nil {
		return nil
	}

	providerData, ok := data.(ContentfulProviderData)
	if !ok {
		return diag.Diagnostics{diag.NewErrorDiagnostic("Invalid provider data", "")}
	}

	*out = providerData

	return nil
}
