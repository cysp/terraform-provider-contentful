package provider_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

type testAccAppKeyGetter func(context.Context, cm.GetAppKeyParams) (cm.GetAppKeyRes, error)

var (
	errAppKeyStillExists        = errors.New("app key still exists after destroy")
	errUnexpectedAppKeyResponse = errors.New("unexpected App Key response after destroy")
)

func testAccAppKeyDestroyCheck(getAppKey testAccAppKeyGetter, keyIDs ...string) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()

		for _, keyID := range keyIDs {
			response, err := getAppKey(ctx, cm.GetAppKeyParams{
				OrganizationID:  testAccAppKeyOrganizationID,
				AppDefinitionID: testAccAppKeyAppDefinitionID,
				KeyKid:          keyID,
			})
			if err != nil {
				return fmt.Errorf("read App Key %q after destroy: %w", keyID, err)
			}

			if status, ok := response.(cm.StatusCodeResponse); ok && status.GetStatusCode() == http.StatusNotFound {
				continue
			}

			if _, ok := response.(*cm.AppKey); ok {
				return fmt.Errorf("%w: %q", errAppKeyStillExists, keyID)
			}

			return fmt.Errorf("%w: %q returned %T", errUnexpectedAppKeyResponse, keyID, response)
		}

		return nil
	}
}
