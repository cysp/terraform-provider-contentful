package provider_test

import (
	"fmt"
	"net/http"
	"sync/atomic"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/stretchr/testify/require"
)

//nolint:tparallel // The parent sets the provider namespace for both fixture runs.
func TestAccExtensionResourceLegacyStatePreservesSources(t *testing.T) {
	t.Setenv(resource.EnvTfAccProviderNamespace, "cysp")
	testAccLegacyStateRefreshModes(t, func(t *testing.T, noRefresh bool) {
		t.Helper()

		server := newTestCMAServer(t)
		server.RegisterSpaceEnvironment("space", "environment")

		const (
			url  = "https://example.com/extension.js"
			html = "<!doctype html><title>Extension</title>"
		)

		sources := []struct {
			id                  string
			src, srcdoc         cm.OptString
			wantSrc, wantSrcdoc knownvalue.Check
		}{
			{id: "src", src: cm.NewOptString(url), wantSrc: knownvalue.StringExact(url), wantSrcdoc: knownvalue.Null()},
			{id: "srcdoc", srcdoc: cm.NewOptString(html), wantSrc: knownvalue.Null(), wantSrcdoc: knownvalue.StringExact(html)},
			{id: "empty-srcdoc", srcdoc: cm.NewOptString(""), wantSrc: knownvalue.Null(), wantSrcdoc: knownvalue.StringExact("")},
		}
		plans := make([]plancheck.PlanCheck, 0, len(sources))
		states := make([]statecheck.StateCheck, 0, 2*len(sources))

		for i, source := range sources {
			_, err := server.Handler().PutExtension(t.Context(), &cm.ExtensionData{Extension: cm.ExtensionExtension{
				Name: source.id, Src: source.src, Srcdoc: source.srcdoc, FieldTypes: []cm.ExtensionExtensionFieldTypesItem{}, Sidebar: cm.NewOptBool(false),
			}}, cm.PutExtensionParams{SpaceID: "space", EnvironmentID: "environment", ExtensionID: source.id})
			require.NoError(t, err)

			address := fmt.Sprintf("contentful_extension.test[%d]", i)
			plans = append(plans, plancheck.ExpectResourceAction(address, plancheck.ResourceActionNoop))
			states = append(states,
				statecheck.ExpectKnownValue(address, tfjsonpath.New("extension").AtMapKey("src"), source.wantSrc),
				statecheck.ExpectKnownValue(address, tfjsonpath.New("extension").AtMapKey("srcdoc"), source.wantSrcdoc),
			)
		}

		var writes atomic.Int64

		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				writes.Add(1)
			}

			server.ServeHTTP(w, r)
		})
		testAccMockedResource(t, handler, resource.TestCase{
			AdditionalCLIOptions: &resource.AdditionalCLIOptions{Plan: resource.PlanOptions{NoRefresh: noRefresh}},
			Steps: []resource.TestStep{{
				ConfigDirectory:   config.StaticDirectory("testdata/extension-state-upgrade"),
				ConfigPlanChecks:  resource.ConfigPlanChecks{PreApply: plans},
				ConfigStateChecks: states,
				PostApplyFunc:     func() { require.Zero(t, writes.Load(), "unexpected Extension mutation during upgrade") },
			}},
		})
	})
}
