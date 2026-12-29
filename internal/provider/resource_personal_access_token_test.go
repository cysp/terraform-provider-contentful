package provider_test

import (
	"net/http"
	"regexp"
	"testing"

	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPersonalAccessTokenDeleteRevocationFailure(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		status int
		code   string
		detail string
	}{
		"conflict":         {status: http.StatusConflict, code: "PAT_SECRET_CODE", detail: "Contentful returned HTTP 409."},
		"version mismatch": {status: http.StatusConflict, code: "VersionMismatch", detail: "Contentful returned HTTP 409. VersionMismatch."},
		"forbidden":        {status: http.StatusForbidden, code: "AccessDenied", detail: "Contentful returned HTTP 403. AccessDenied."},
		"not found":        {status: http.StatusNotFound, code: "NotFound", detail: "Contentful returned HTTP 404. NotFound."},
		"invalid response": {status: http.StatusOK, detail: "Contentful did not return a usable personal access token response."},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			recorder := newCMARequestRecorder(t, personalAccessTokenFailureHandler(http.MethodPut, test.status, test.code))
			server := configuredProtocolServer(t, recorder)
			schema := PersonalAccessTokenResourceSchema(t.Context())
			prior := mutationEndpointDynamicValue(t, schema, map[string]any{
				"id":     "token-id",
				"name":   "test",
				"token":  "PAT_SECRET_VALUE",
				"scopes": []string{"content_management_read"},
			})
			destroy := nullResourceDynamicValue(t, schema)
			result, err := server.ApplyResourceChange(t.Context(), &tfprotov6.ApplyResourceChangeRequest{
				TypeName:     "contentful_personal_access_token",
				PriorState:   &prior,
				PlannedState: &destroy,
				Config:       &destroy,
			})
			require.NoError(t, err)

			requests := recorder.allRequests()
			require.Len(t, requests, 1)
			assert.Equal(t, http.MethodPut, requests[0].method)
			assert.Equal(t, "/users/me/access_tokens/token-id/revoked", requests[0].path)
			assert.Empty(t, requests[0].version)

			require.Len(t, result.Diagnostics, 1)
			diagnostic := result.Diagnostics[0]
			assert.Equal(t, test.detail, diagnostic.Detail)
			require.NotNil(t, result.NewState)

			typ := schema.Type().TerraformType(t.Context())
			after, err := result.NewState.Unmarshal(typ)
			require.NoError(t, err)

			if test.status == http.StatusNotFound {
				assert.Equal(t, tfprotov6.DiagnosticSeverityWarning, diagnostic.Severity)
				assert.Equal(t, `Personal access token not found (ID "token-id")`, diagnostic.Summary)
				assert.True(t, after.IsNull())

				return
			}

			assert.Equal(t, tfprotov6.DiagnosticSeverityError, diagnostic.Severity)
			assert.Equal(t, `Failed to revoke personal access token (ID "token-id")`, diagnostic.Summary)

			before, err := prior.Unmarshal(typ)
			require.NoError(t, err)
			assert.True(t, before.Equal(after), "unconfirmed revocation must retain prior state")
		})
	}
}

//nolint:paralleltest
func TestAccPersonalAccessTokenResourceLifecycle(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)

	personalAccessTokenID := acctest.RandStringFromCharSet(8, "abcdefghijklmnopqrstuvwxyz")

	configVariables := config.Variables{
		"personal_access_token_id": config.StringVariable(personalAccessTokenID),
	}

	var token string

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory:   config.TestNameDirectory(),
				ConfigVariables:   configVariables,
				ConfigStateChecks: []statecheck.StateCheck{statecheck.ExpectSensitiveValue("contentful_personal_access_token.test", tfjsonpath.New("token"))},
				Check: func(state *terraform.State) error {
					check := resource.TestCheckResourceAttrSet("contentful_personal_access_token.test", "token")

					err := check(state)
					if err != nil {
						return err
					}

					token = state.RootModule().Resources["contentful_personal_access_token.test"].Primary.Attributes["token"]

					return nil
				},
			},
			{
				ConfigDirectory:   config.TestNameDirectory(),
				ConfigVariables:   configVariables,
				ResourceName:      "contentful_personal_access_token.test",
				ImportState:       true,
				ImportStateVerify: true,
				// expires_in is a create-time duration; token is returned only on create.
				// Typed imported nulls are covered by MockImportedTimeoutUpdate.
				ImportStateVerifyIgnore: []string{"expires_in", "token"},
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					require.Len(t, states, 1)
					require.NotContains(t, states[0].Attributes, "token", "import must not manufacture a token")
					require.NotContains(t, states[0].Attributes, "expires_in", "import cannot recover the create-time duration")

					return nil
				},
			},
			{
				RefreshState: true,
				Check: func(state *terraform.State) error {
					return resource.TestCheckResourceAttr("contentful_personal_access_token.test", "token", token)(state)
				},
			},
		},
	})
}

//nolint:paralleltest
func TestAccPersonalAccessTokenResourceInvalidScopes(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)

	personalAccessTokenID := acctest.RandStringFromCharSet(8, "abcdefghijklmnopqrstuvwxyz")

	configVariables := config.Variables{
		"personal_access_token_id": config.StringVariable(personalAccessTokenID),
	}

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: configVariables,
				ExpectError:     regexp.MustCompile(`Failed to create personal access token`),
			},
		},
	})
}

//nolint:paralleltest
func TestAccPersonalAccessTokenResourceImportNotFound(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)

	personalAccessTokenID := acctest.RandStringFromCharSet(8, "abcdefghijklmnopqrstuvwxyz")

	configVariables := config.Variables{
		"personal_access_token_id": config.StringVariable(personalAccessTokenID),
	}

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: configVariables,
				ExpectError:     regexp.MustCompile(`Cannot import non-existent remote object`),
			},
		},
	})
}
