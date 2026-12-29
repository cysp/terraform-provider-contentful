package provider_test

import (
	"io"
	"net/http"
	"regexp"
	"testing"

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

func TestPersonalAccessTokenDeleteWarnsOnUnconfirmedRevocationConflict(t *testing.T) {
	t.Parallel()

	for _, code := range []string{"OtherConflict", "VersionMismatch"} {
		t.Run(code, func(t *testing.T) {
			t.Parallel()

			counter := &personalAccessTokenMutationCounter{handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPut, r.Method)
				assert.Empty(t, r.Header.Values("X-Contentful-Version"))
				assert.Equal(t, "/users/me/access_tokens/token-id/revoked", r.URL.RequestURI())
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusConflict)
				_, err := io.WriteString(w, `{"sys":{"type":"Error","id":"`+code+`"},"message":"synthetic conflict"}`)
				assert.NoError(t, err)
			})}
			server := configuredProtocolServer(t, counter)
			prior := tfprotov6.DynamicValue{JSON: []byte(`{"id":"token-id","name":"test","token":"SECRET_DO_NOT_ECHO","scopes":["content_management_read"]}`)}
			destroy := tfprotov6.DynamicValue{JSON: []byte("null")}
			result, err := server.ApplyResourceChange(t.Context(), &tfprotov6.ApplyResourceChangeRequest{
				TypeName: "contentful_personal_access_token", PriorState: &prior, PlannedState: &destroy, Config: &destroy,
			})
			require.NoError(t, err)
			assert.Equal(t, int64(1), counter.revocations.Load())
			require.Len(t, result.Diagnostics, 1)
			assert.Equal(t, tfprotov6.DiagnosticSeverityWarning, result.Diagnostics[0].Severity)
			assert.Equal(t, `Personal access token revocation unconfirmed (ID "token-id")`, result.Diagnostics[0].Summary)
			assert.Equal(t, "Contentful returned HTTP 409 (Conflict). Terraform can finish destroying this resource while the token is still active. Check the token in Contentful and revoke it if necessary.", result.Diagnostics[0].Detail)
			require.NotNil(t, result.NewState)
			isNull, err := result.NewState.IsNull()
			require.NoError(t, err)
			assert.True(t, isNull)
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
