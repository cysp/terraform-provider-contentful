package provider

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
)

func newRoleDataSourceItem(ctx context.Context, entity cm.Role, root path.Path) (RoleDataSourceItemModel, diag.Diagnostics) {
	model, diagnostics, _, _ := newRoleResourceModelFromResponseAtPath(ctx, entity, root)

	return RoleDataSourceItemModel{
		RoleID:      model.RoleID,
		Name:        model.Name,
		Description: model.Description,
		Permissions: model.Permissions,
		Policies:    model.Policies,
	}, diagnostics
}

func readRoles(ctx context.Context, client *cm.Client, spaceID string) ([]RoleDataSourceItemModel, diag.Diagnostics) {
	const errorTitle = "Failed to read roles"

	pagination := rolePagination{
		params: cm.GetRolesParams{SpaceID: spaceID, Limit: cm.NewOptInt64(defaultPageLimit)},
		seen:   make(map[string]struct{}),
	}

	items := make([]RoleDataSourceItemModel, 0)

	var diagnostics diag.Diagnostics

	for {
		err := ctx.Err()
		if err != nil {
			diagnostics.AddError(errorTitle, err.Error())

			return nil, diagnostics
		}

		response, err := client.GetRoles(ctx, pagination.params)

		page, ok := response.(*cm.RoleCollection)
		if err != nil || !ok {
			diagnostics.Append(collectionFetchErrorDiagnostics(response, err, errorTitle)...)

			return nil, diagnostics
		}

		var pageDiagnostics diag.Diagnostics

		items, pageDiagnostics = appendRolePage(ctx, items, spaceID, page.Items)
		diagnostics.Append(pageDiagnostics...)

		if diagnostics.HasError() {
			return nil, diagnostics
		}

		more, err := pagination.advance(page, int64(len(items)))
		if err != nil {
			diagnostics.AddError(errorTitle, err.Error())

			return nil, diagnostics
		}

		if !more {
			return items, diagnostics
		}
	}
}

func appendRolePage(ctx context.Context, items []RoleDataSourceItemModel, spaceID string, roles []cm.Role) ([]RoleDataSourceItemModel, diag.Diagnostics) {
	var diagnostics diag.Diagnostics

	for _, entity := range roles {
		if entity.Sys.Space.Sys.ID != spaceID {
			diagnostics.Append(discoveryResponseIdentityError(fmt.Sprintf("Role %q has a Space link that differs from the requested space %q.", entity.Sys.ID, spaceID))...)

			return nil, diagnostics
		}

		item, itemDiagnostics := newRoleDataSourceItem(ctx, entity, path.Root("roles").AtListIndex(len(items)))
		diagnostics.Append(itemDiagnostics...)

		if diagnostics.HasError() {
			return nil, diagnostics
		}

		items = append(items, item)
	}

	return items, diagnostics
}

type rolePagination struct {
	params cm.GetRolesParams
	seen   map[string]struct{}
}

var (
	errRolePaginationMixed = errors.New("response mixes offset and cursor pagination")
	errRoleCursorRepeated  = errors.New("response repeats a pageNext cursor")
)

func (p *rolePagination) advance(page *cm.RoleCollection, count int64) (bool, error) {
	if !page.Pages.IsSet() && !p.params.PageNext.IsSet() {
		// An unmarked first page can still have more offset pages.
		p.params.Skip = cm.NewOptInt64(count)

		total, set := page.Total.Get()

		return len(page.Items) > 0 && (!set || count < int64(total)), nil
	}

	if p.params.Skip.IsSet() || page.Total.IsSet() || page.Skip.IsSet() {
		return false, errRolePaginationMixed
	}

	link, ok := page.Pages.Value.Next.Get()
	if !ok {
		return false, nil
	}

	cursor, err := rolePageNext(link, p.params.SpaceID)
	if err != nil {
		return false, err
	}

	if _, exists := p.seen[cursor]; exists {
		return false, errRoleCursorRepeated
	}

	p.seen[cursor] = struct{}{}
	p.params.PageNext = cm.NewOptString(cursor)

	return true, nil
}

var errRolePageNext = errors.New("invalid Role pages.next")

// Extract only the cursor. Never request a response-provided URL or copy its
// authority, credentials, or other query parameters into the configured client.
func rolePageNext(link, spaceID string) (string, error) {
	// contentful-export also accepts a bare token. Preserve its bytes.
	if link != "" && !strings.HasPrefix(link, "/") && !strings.ContainsAny(link, "?:#") {
		return link, nil
	}

	navigation, err := url.Parse(link)
	if err != nil {
		return "", fmt.Errorf("%w URL", errRolePageNext)
	}

	relative := navigation.Scheme == "" && navigation.Host == ""
	absolute := (navigation.Scheme == "https" || navigation.Scheme == "http") && navigation.Host != ""

	if (!relative && !absolute) || navigation.User != nil || navigation.Fragment != "" ||
		navigation.Path != "/spaces/"+spaceID+"/roles" {
		return "", fmt.Errorf("%w endpoint", errRolePageNext)
	}

	query, err := url.ParseQuery(navigation.RawQuery)
	if err != nil {
		return "", fmt.Errorf("%w query", errRolePageNext)
	}

	cursors := query["pageNext"]
	if len(cursors) != 1 || cursors[0] == "" || query.Has("pagePrev") || query.Has("skip") {
		return "", fmt.Errorf("%w: expected one nonempty pageNext cursor and no pagePrev or skip", errRolePageNext)
	}

	return cursors[0], nil
}
