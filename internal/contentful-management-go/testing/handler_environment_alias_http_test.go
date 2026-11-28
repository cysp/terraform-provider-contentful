package cmtesting_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	cmt "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go/testing"
	"github.com/stretchr/testify/require"
)

type aliasTestResponse struct {
	Sys struct {
		ID                 string              `json:"id"`
		Environment        cm.EnvironmentLink  `json:"environment"`
		Aliases            json.RawMessage     `json:"aliases"`
		AliasedEnvironment *cm.EnvironmentLink `json:"aliasedEnvironment"`
		Version            int                 `json:"version"`
	} `json:"sys"`
	Environment cm.EnvironmentLink  `json:"environment"`
	Parameters  json.RawMessage     `json:"parameters"`
	Name        string              `json:"name"`
	Message     string              `json:"message"`
	Items       []aliasTestResponse `json:"items"`
}

func aliasRequest(t *testing.T, server *cmt.Server, method, path, version, body string, status int) aliasTestResponse {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), method, "/spaces/"+path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+cmt.ValidAccessToken)

	if body != "" {
		req.Header.Set("Content-Type", "application/vnd.contentful.management.v1+json")
	}

	if version != "" {
		req.Header.Set("X-Contentful-Version", version)
	}

	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)
	require.Equal(t, status, rec.Code, "%s %s: %s", method, path, rec.Body.String())

	var result aliasTestResponse
	if rec.Code != http.StatusNoContent {
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &result))
	}

	return result
}

func TestEnvironmentAliasChildResponses(t *testing.T) {
	t.Parallel()

	server, err := cmt.NewContentfulManagementServer(cmt.WithRateLimitPerSecond(1000))
	require.NoError(t, err)
	server.RegisterMasterEnvironmentAlias("space")
	server.RegisterSpaceEnvironment("space", "target")
	server.SetEnvironmentAlias(cmt.NewEnvironmentAliasFromEnvironmentAliasData("space", "alias", cm.EnvironmentAliasData{Environment: cm.NewEnvironmentLink("target")}))
	server.SetEntry("space", "target", "article", "entry", cm.EntryRequest{})
	server.SetLocale(cmt.NewLocaleFromData("space", "target", "default", cm.LocaleData{Name: "English", Code: "en-US"}, true))
	server.SetAppDefinition("organization", "app", cm.AppDefinitionData{Name: "Test"})

	const (
		alias  = "space/environments/alias/"
		target = "space/environments/target/"
	)

	put := func(path, version, body string, status int) {
		t.Helper()

		r := aliasRequest(t, server, http.MethodPut, alias+path, version, body, status)
		require.Equal(t, cm.NewEnvironmentLink("alias"), r.Sys.Environment, path)
	}

	put("content_types/article", "", testJSON(map[string]any{
		"name": "Article", "displayField": "title",
		"fields": []any{map[string]any{"id": "title", "name": "Title", "type": "Symbol"}},
	}), http.StatusCreated)
	put("content_types/article/published", "1", "", http.StatusOK)
	put("content_types/article/editor_interface", "1", testJSON(map[string]any{"controls": []any{}}), http.StatusOK)
	put("entries/entry/published", "1", "", http.StatusOK)
	put("extensions/extension", "0", testJSON(map[string]any{"extension": map[string]any{
		"name": "Example", "srcdoc": "sample", "fieldTypes": []any{}, "sidebar": false,
	}}), http.StatusCreated)
	put("tags/tag", "", testJSON(map[string]any{"name": "Tag", "sys": map[string]any{"type": "Tag"}}), http.StatusCreated)

	parameters := map[string]string{"environment": "target"}
	put("app_installations/app", "", testJSON(map[string]any{"parameters": parameters}), http.StatusOK)
	put("live_preview/variables", "0", testJSON(map[string]any{"variables": map[string]any{}}), http.StatusOK)

	installation, ok := server.StoredAppInstallation("space", "target", "app")
	require.True(t, ok)
	require.Equal(t, cm.NewEnvironmentLink("target"), installation.Sys.Environment)
	require.JSONEq(t, testJSON(parameters), string(installation.Parameters))

	viaAlias := aliasRequest(t, server, http.MethodGet, alias+"app_installations/app", "", "", http.StatusOK)
	require.JSONEq(t, testJSON(parameters), string(viaAlias.Parameters))

	paths := []string{
		"entries/entry", "content_types/article", "content_types/article/editor_interface",
		"extensions/extension", "tags/tag", "app_installations/app", "live_preview/variables", "locales/default",
	}
	failure := aliasRequest(t, server, http.MethodDelete, "space/environments/target", "", "", http.StatusUnprocessableEntity)
	require.Equal(t, "ValidationFailed", failure.Sys.ID)

	for _, path := range paths {
		viaAlias := aliasRequest(t, server, http.MethodGet, alias+path, "", "", http.StatusOK)
		direct := aliasRequest(t, server, http.MethodGet, target+path, "", "", http.StatusOK)
		require.Equal(t, cm.NewEnvironmentLink("alias"), viaAlias.Sys.Environment, path)
		require.Equal(t, cm.NewEnvironmentLink("target"), direct.Sys.Environment, path)
		require.Equal(t, direct.Sys.ID, viaAlias.Sys.ID, path)
		require.Equal(t, direct.Sys.Version, viaAlias.Sys.Version, path)
	}

	for _, collection := range []string{"entries", "content_types", "locales"} {
		r := aliasRequest(t, server, http.MethodGet, alias+collection, "", "", http.StatusOK)
		require.Len(t, r.Items, 1, collection)
		require.Equal(t, cm.NewEnvironmentLink("alias"), r.Items[0].Sys.Environment, collection)
	}

	aliasRequest(t, server, http.MethodDelete, "space/environment_aliases/alias", "", "", http.StatusNoContent)
	aliasRequest(t, server, http.MethodDelete, "space/environments/target", "", "", http.StatusNoContent)
	server.RegisterSpaceEnvironment("space", "target")

	for _, path := range paths {
		aliasRequest(t, server, http.MethodGet, target+path, "", "", http.StatusNotFound)
	}
}

func TestEnvironmentAliasRetargetUsesCurrentTargetVersion(t *testing.T) {
	t.Parallel()

	server, err := cmt.NewContentfulManagementServer(cmt.WithRateLimitPerSecond(1000))
	require.NoError(t, err)
	server.RegisterMasterEnvironmentAlias("space")
	server.RegisterMasterEnvironmentAlias("other")
	server.SetTag("space", "blue", "tag", cm.TagRequest{Name: "Blue"})
	server.SetTag("space", "green", "tag", cm.TagRequest{Name: "Green"})
	server.SetTag("other", "blue", "tag", cm.TagRequest{Name: "Other space"})

	for _, id := range []string{"alias", "second"} {
		server.SetEnvironmentAlias(cmt.NewEnvironmentAliasFromEnvironmentAliasData("space", id, cm.EnvironmentAliasData{Environment: cm.NewEnvironmentLink("blue")}))
	}

	server.SetEnvironmentAlias(cmt.NewEnvironmentAliasFromEnvironmentAliasData("other", "alias", cm.EnvironmentAliasData{Environment: cm.NewEnvironmentLink("blue")}))

	const tag = "space/environments/alias/tags/tag"

	update := testJSON(map[string]any{"name": "Updated", "sys": map[string]any{"type": "Tag"}})

	before := aliasRequest(t, server, http.MethodPut, tag, "1", update, http.StatusOK)
	require.Equal(t, 2, before.Sys.Version)
	aliasRequest(t, server, http.MethodPut, "space/environment_aliases/alias", "1", testJSON(map[string]any{"environment": map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Environment", "id": "green"}}}), http.StatusOK)
	aliasRequest(t, server, http.MethodPut, tag, "2", update, http.StatusConflict)
	after := aliasRequest(t, server, http.MethodGet, tag, "", "", http.StatusOK)
	require.Equal(t, "Green", after.Name)
	require.Equal(t, 1, after.Sys.Version)
	require.Equal(t, cm.NewEnvironmentLink("alias"), after.Sys.Environment)
	require.Equal(t, "Updated", aliasRequest(t, server, http.MethodGet, "space/environments/blue/tags/tag", "", "", http.StatusOK).Name)

	aliasRequest(t, server, http.MethodDelete, "space/environments/blue", "", "", http.StatusUnprocessableEntity)
	aliasRequest(t, server, http.MethodDelete, "space/environment_aliases/second", "", "", http.StatusNoContent)
	aliasRequest(t, server, http.MethodDelete, "space/environments/blue", "", "", http.StatusNoContent)
	require.Equal(t, "Green", aliasRequest(t, server, http.MethodGet, tag, "", "", http.StatusOK).Name)
	require.Equal(t, "Other space", aliasRequest(t, server, http.MethodGet, "other/environments/alias/tags/tag", "", "", http.StatusOK).Name)
	aliasRequest(t, server, http.MethodDelete, tag, "", "", http.StatusNoContent)
	aliasRequest(t, server, http.MethodGet, "space/environments/green/tags/tag", "", "", http.StatusNotFound)
}

func TestMasterEnvironmentDeletion(t *testing.T) {
	t.Parallel()

	server, err := cmt.NewContentfulManagementServer(cmt.WithRateLimitPerSecond(1000))
	require.NoError(t, err)

	const (
		environment = "space/environments/master"
		alias       = "space/environment_aliases/master"
	)

	aliasRequest(t, server, http.MethodDelete, environment, "", "", http.StatusNotFound)
	aliasRequest(t, server, http.MethodDelete, alias, "", "", http.StatusNotFound)
	server.RegisterSpaceEnvironment("space", "master")
	aliasRequest(t, server, http.MethodDelete, environment, "", "", http.StatusUnprocessableEntity)
	aliasRequest(t, server, http.MethodGet, environment, "", "", http.StatusOK)
	aliasRequest(t, server, http.MethodDelete, alias, "", "", http.StatusNotFound)
}

func TestMasterEnvironmentAliasDeletion(t *testing.T) {
	t.Parallel()

	server, err := cmt.NewContentfulManagementServer(cmt.WithRateLimitPerSecond(1000))
	require.NoError(t, err)
	server.RegisterMasterEnvironmentAlias("space")

	aliasRequest(t, server, http.MethodDelete, "space/environment_aliases/master", "", "", http.StatusUnprocessableEntity)
	aliasRequest(t, server, http.MethodDelete, "space/environments/master", "", "", http.StatusUnprocessableEntity)
	aliasRequest(t, server, http.MethodDelete, "space/environments/master-1970-01-01", "", "", http.StatusUnprocessableEntity)
	aliasRequest(t, server, http.MethodGet, "space/environment_aliases/master", "", "", http.StatusOK)
	listed := aliasRequest(t, server, http.MethodGet, "space/environments", "", "", http.StatusOK)
	require.Len(t, listed.Items, 1)
	require.Equal(t, "master-1970-01-01", listed.Items[0].Sys.ID)
}

func TestEnvironmentAliasCreationRequiresOptIn(t *testing.T) {
	t.Parallel()

	server, err := cmt.NewContentfulManagementServer(cmt.WithRateLimitPerSecond(1000))
	require.NoError(t, err)
	server.RegisterSpaceEnvironment("space", "master")

	const aliases = "space/environment_aliases"

	for _, version := range []string{"", "1"} {
		for _, target := range []string{"master", "missing"} {
			body := testJSON(cm.EnvironmentAliasData{Environment: cm.NewEnvironmentLink(target)})
			rejected := aliasRequest(t, server, http.MethodPut, aliases+"/editorial", version, body, http.StatusForbidden)
			require.Equal(t, "EnvironmentAliasNotOptedIn", rejected.Sys.ID)
			require.Equal(t, "This space has not opted into the environment aliases feature", rejected.Message)
		}
	}

	aliasRequest(t, server, http.MethodGet, aliases+"/editorial", "", "", http.StatusNotFound)
	require.Empty(t, aliasRequest(t, server, http.MethodGet, aliases, "", "", http.StatusOK).Items)
}

func TestEnvironmentAliasVersionHeader(t *testing.T) {
	t.Parallel()

	server, err := cmt.NewContentfulManagementServer(cmt.WithRateLimitPerSecond(1000))
	require.NoError(t, err)

	targetID := server.RegisterMasterEnvironmentAlias("space")
	server.RegisterSpaceEnvironment("space", "staging")

	const path = "space/environment_aliases/editorial"

	initial := testJSON(cm.EnvironmentAliasData{Environment: cm.NewEnvironmentLink(targetID)})
	staging := testJSON(cm.EnvironmentAliasData{Environment: cm.NewEnvironmentLink("staging")})
	created := aliasRequest(t, server, http.MethodPut, path, "", initial, http.StatusCreated)
	require.Equal(t, 1, created.Sys.Version)
	require.Equal(t, cm.NewEnvironmentLink(targetID), created.Environment)

	rejected := aliasRequest(t, server, http.MethodPut, path, "", staging, http.StatusConflict)
	require.Equal(t, "VersionMismatch", rejected.Sys.ID)
	require.Equal(t, created, aliasRequest(t, server, http.MethodGet, path, "", "", http.StatusOK))

	updated := aliasRequest(t, server, http.MethodPut, path, "1", staging, http.StatusOK)
	require.Equal(t, 2, updated.Sys.Version)
	require.Equal(t, cm.NewEnvironmentLink("staging"), updated.Environment)

	rejected = aliasRequest(t, server, http.MethodPut, path, "1", initial, http.StatusConflict)
	require.Equal(t, "VersionMismatch", rejected.Sys.ID)
	require.Equal(t, updated, aliasRequest(t, server, http.MethodGet, path, "", "", http.StatusOK))
}

func TestSpaceParentRequiresConcreteMasterOrLocalAliasTarget(t *testing.T) {
	t.Parallel()

	server, err := cmt.NewContentfulManagementServer(cmt.WithRateLimitPerSecond(1000))
	require.NoError(t, err)
	server.SetSpace(cm.Space{Sys: cm.SpaceSys{ID: "space"}})
	server.RegisterSpaceEnvironment("space", "unrelated")
	server.SetSpaceEnablements("space", cm.SpaceEnablementData{})

	const aliasPath = "space/environment_aliases/editorial"

	body := testJSON(cm.EnvironmentAliasData{Environment: cm.NewEnvironmentLink("unrelated")})
	aliasRequest(t, server, http.MethodPut, aliasPath, "1", body, http.StatusNotFound)
	aliasRequest(t, server, http.MethodGet, "space/roles", "", "", http.StatusNotFound)

	server.SetEnvironmentAlias(cmt.NewEnvironmentAliasFromEnvironmentAliasData("space", "master", cm.EnvironmentAliasData{Environment: cm.NewEnvironmentLink("blue")}))
	server.RegisterSpaceEnvironment("other", "blue")
	aliasRequest(t, server, http.MethodPut, aliasPath, "1", body, http.StatusNotFound)
	aliasRequest(t, server, http.MethodGet, "space/roles", "", "", http.StatusNotFound)
	aliasRequest(t, server, http.MethodGet, "space/environments", "", "", http.StatusNotFound)

	server.RegisterSpaceEnvironment("space", "blue")
	aliasRequest(t, server, http.MethodGet, "space/roles", "", "", http.StatusOK)
	alias := aliasRequest(t, server, http.MethodPut, aliasPath, "1", body, http.StatusCreated)
	require.Equal(t, cm.NewEnvironmentLink("unrelated"), alias.Environment)

	created := aliasRequest(t, server, http.MethodPut, "space/environments/sandbox", "", testJSON(map[string]string{"name": "Sandbox"}), http.StatusCreated)
	require.Equal(t, "sandbox", created.Sys.ID)
}

func TestEnvironmentAndAliasIDsCannotCollide(t *testing.T) {
	t.Parallel()

	aliasBody := testJSON(cm.EnvironmentAliasData{Environment: cm.NewEnvironmentLink("master-1970-01-01")})

	for _, test := range []struct {
		name, path, version, body string
	}{
		{name: "create environment at alias ID", path: "space/environments/master", body: testJSON(map[string]string{"name": "New"})},
		{name: "update environment at alias ID", path: "space/environments/active", version: "1", body: testJSON(map[string]string{"name": "Renamed"})},
		{name: "create alias at environment ID", path: "space/environment_aliases/staging", version: "0", body: aliasBody},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			server, err := cmt.NewContentfulManagementServer(cmt.WithRateLimitPerSecond(1000))
			require.NoError(t, err)
			server.RegisterMasterEnvironmentAlias("space")
			server.RegisterSpaceEnvironment("space", "staging")
			server.RegisterSpaceEnvironment("other", "active")
			aliasRequest(t, server, http.MethodPut, "space/environment_aliases/active", "0", aliasBody, http.StatusCreated)

			environments := aliasRequest(t, server, http.MethodGet, "space/environments", "", "", http.StatusOK)
			aliases := aliasRequest(t, server, http.MethodGet, "space/environment_aliases", "", "", http.StatusOK)
			conflict := aliasRequest(t, server, http.MethodPut, test.path, test.version, test.body, http.StatusConflict)
			require.Equal(t, "Conflict", conflict.Sys.ID)
			require.Equal(t, environments.Items, aliasRequest(t, server, http.MethodGet, "space/environments", "", "", http.StatusOK).Items)
			require.Equal(t, aliases.Items, aliasRequest(t, server, http.MethodGet, "space/environment_aliases", "", "", http.StatusOK).Items)
		})
	}
}

func TestEnvironmentResponseAliasLinks(t *testing.T) {
	t.Parallel()

	server, err := cmt.NewContentfulManagementServer(cmt.WithRateLimitPerSecond(1000))
	require.NoError(t, err)

	get := func(path string) aliasTestResponse {
		t.Helper()

		return aliasRequest(t, server, http.MethodGet, path, "", "", http.StatusOK)
	}
	checkLinks := func(row aliasTestResponse, ids ...string) {
		t.Helper()

		want := make([]map[string]any, 0, len(ids))
		for _, id := range ids {
			want = append(want, map[string]any{"sys": map[string]string{"type": "Link", "linkType": "EnvironmentAlias", "id": id}})
		}

		require.NotNil(t, row.Sys.Aliases, "expected sys.aliases on %s", row.Sys.ID)
		require.JSONEq(t, testJSON(want), string(row.Sys.Aliases), row.Sys.ID)
	}

	server.RegisterSpaceEnvironment("legacy", "master")
	require.Nil(t, get("legacy/environments/master").Sys.Aliases)
	legacy := get("legacy/environments").Items
	require.Len(t, legacy, 1)
	require.Nil(t, legacy[0].Sys.Aliases)

	const (
		environments = "space/environments/"
		editorial    = "space/environment_aliases/editorial"
	)

	target := server.RegisterMasterEnvironmentAlias("space")
	otherTarget := server.RegisterMasterEnvironmentAlias("other")
	aliasData := func(id string) string {
		return testJSON(cm.EnvironmentAliasData{Environment: cm.NewEnvironmentLink(id)})
	}
	aliasRequest(t, server, http.MethodPut, "other/environment_aliases/foreign", "", aliasData(otherTarget), http.StatusCreated)
	created := aliasRequest(t, server, http.MethodPut, environments+"staging", "", testJSON(map[string]string{"name": "Staging"}), http.StatusCreated)
	checkLinks(created)
	aliasRequest(t, server, http.MethodPut, editorial, "", aliasData(target), http.StatusCreated)

	direct := get(environments + target)
	require.Equal(t, target, direct.Sys.ID)
	require.Nil(t, direct.Sys.AliasedEnvironment)
	checkLinks(direct, "editorial", "master")

	alias := get(environments + "editorial")
	require.Equal(t, "editorial", alias.Sys.ID)
	require.NotNil(t, alias.Sys.AliasedEnvironment)
	require.Equal(t, cm.NewEnvironmentLink(target), *alias.Sys.AliasedEnvironment)
	checkLinks(alias, "editorial", "master")

	listed := get("space/environments").Items
	require.Len(t, listed, 2)
	require.Equal(t, target, listed[0].Sys.ID)
	checkLinks(listed[0], "editorial", "master")
	require.Equal(t, "staging", listed[1].Sys.ID)
	checkLinks(listed[1])

	aliasRequest(t, server, http.MethodPut, editorial, "1", aliasData("staging"), http.StatusOK)
	checkLinks(get(environments+"master"), "master")
	updated := aliasRequest(t, server, http.MethodPut, environments+"staging", "1", testJSON(map[string]string{"name": "Renamed"}), http.StatusOK)
	checkLinks(updated, "editorial")
	checkLinks(get(environments+"editorial"), "editorial")

	aliasRequest(t, server, http.MethodDelete, editorial, "", "", http.StatusNoContent)
	checkLinks(get(environments + "staging"))
}
