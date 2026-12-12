# Editor Interfaces

An Editor Interface configures the editing experience for a Content Type, including field controls, layout, sidebar widgets, and entry editor tabs.

## Scope and sources

The [Editor Interface CMA
reference](https://www.contentful.com/developers/docs/references/content-management-api/editor-interface/)
describes the environment-scoped configuration at
`/spaces/{space_id}/environments/{environment_id}/content_types/{content_type_id}/editor_interface`.
This study covers response identity, sidebar members, entry editor tabs, and
selected settings and layout constraints.

## Collection and detail representations

The [collection reference][collection] addresses
`/spaces/{space_id}/environments/{environment_id}/editor_interfaces` and illustrates a
`sys`, `total`, and `items` envelope without `skip` or `limit`. The [detail
example][detail] returns `sys.id: "default"`. The pinned [SDK adapter][adapter] uses
ordinary `CollectionProp<EditorInterfaceProps>` for the collection and the same entity
type for detail; those annotations do not establish identical wire representations.

Observed: 2026-09-09 (UTC), a passive collection read and two detail comparisons, one
with an explicit sidebar and one without. The collection returned the documented
three-member envelope. Its items omitted `sys.id` and linked their Content Types through
`sys.contentType`. Each sampled detail added only `sys.id: "default"` to its list item;
all other JSON, including versions, was equal.

The space, environment, and Content Type determine the addressed Editor Interface.
Neither a missing list-item ID nor the shared detail ID supplies a separate global
identity. Query-parameter pagination behavior was not tested.

Some returned interfaces omitted `sidebar`; none in the sample contained `groupControls`
or `editorLayout`. Each linked a sampled Content Type, and every returned control's
field ID existed in that model. These static matches do not establish cleanup after
model edits or app removal, or behavior for custom layouts.

## Sidebar update observations

Experiment date unrecorded; results retained by 2026-09-03.

A disposable Content Type was created and activated to make its Editor Interface
available. Two separate Editor Interface updates compared an omitted sidebar `disabled`
member with explicit `false`.

| Request | Status | Structural observation |
| --- | ---: | --- |
| Editor Interface update with `sidebar[].disabled` omitted | 200 | Response omitted `disabled` |
| Editor Interface update with `sidebar[].disabled: false` | 200 | Response contained Boolean `disabled: false` |

## Interpretation and limits

A client must distinguish absent `disabled` from returned `false` when retaining the
response representation. The observations do not establish a difference in rendered
sidebar behavior, or the default a future response might supply. Empty sidebars,
explicit null, other widget properties, and concurrency were not part of these probes.

[collection]: https://www.contentful.com/developers/docs/references/content-management-api/editor-interface/get-all-editor-interfaces-of-a-space/
[detail]: https://www.contentful.com/developers/docs/references/content-management-api/editor-interface/get-the-editor-interface/
[adapter]: https://github.com/contentful/contentful-management.js/blob/883e2b9dc1c76413d5c24e45f74243da699071e4/lib/adapters/REST/endpoints/editor-interface.ts

## Published settings and layout constraints

The [Editor Interfaces guide](https://www.contentful.com/developers/docs/extensibility/app-framework/editor-interfaces/)
describes settings as objects, group IDs as unique identifiers, and built-in
`topLevelTab` controls for top-level groups rather than nested groups. The guide identifies `fieldset` as the other built-in group widget.

These checks do not establish remote field existence, widget-specific settings,
missing control defaults, or the complete accepted namespace/widget vocabulary.
The layout constraints above are published
evidence; the response and sidebar observations elsewhere in this note did not
probe these constraints.

## Entry editor tabs

The [management SDK's Editor type][sdk-editor] defines `editors` as an ordered
array. Each item identifies a tab with `widgetNamespace` and `widgetId` and can
include `disabled` and [settings][sdk-parameters]. The SDK's [built-in editor
list][sdk-tabs] uses `editor-builtin` for `default-editor`, `reference-tree`,
and `tags-editor`. The [web app guide][custom-editor] also shows custom editors
in the `app` and `extension` namespaces. Order affects which tab is visible
in [live preview][live-preview]. The SDK list is an example of a client
default. A freshly activated content type in the experiment below returned
only `controls` in addition to `sys`.

The following results come from versioned CMA PUTs on a disposable, activated
content type on 2026-12-10 (Sydney). Each successful write was followed by a
detail GET. Validation failures returned HTTP 422.

| Input | CMA result |
| --- | --- |
| Custom tab order, then a PUT with only `controls` | Returned the supplied order, then removed the entire `editors` member. |
| Explicit empty list, 1, 10, or 11 items | Accepted 1 and 10. Rejected 0 and 11 with the inclusive bounds 1–10. Explicit JSON null was also rejected. |
| Missing, empty, overlength or space-containing identity | Required both members. Reported the same syntax for each: 1–64 ASCII letters, digits, hyphens, underscores or periods. |
| SDK built-ins, unfamiliar namespace/ID, uninstalled app ID, duplicate editor | Stored and returned each. A successful write establishes storage only. Rendering and app availability were not verified. |
| Omitted, true, false or null `disabled` | Preserved omission and both Boolean values. Accepted a list whose only editor was disabled. Rejected null. |
| `settings` | Accepted an empty object and string, Boolean or number values. Rejected a scalar or null root, and object, array or null property values. Accepted an empty key, a key containing a space, and an empty string value. |
| Extra item property | Rejected the unknown property. |
| Legacy singular `editor` | Accepted a singular extension override alone. Rejected a PUT containing both singular and plural properties. Omitting both removed the override. |

On 13 December 2026 (Sydney), a versioned PUT on a disposable Editor Interface
stored both `"\u00e9"` and `"e\u0301"` as distinct keys in an app tab's
`settings`. The response and a separate GET preserved both values, decomposed
text, Hangul Jamo and U+1D15E. These observations concern storage only.

The [management SDK][sdk-editor] types the singular override and the plural
items as the same widget. The [migration SDK][migration-serialization] prefers
a plural list and otherwise emits the singular override unchanged. The
[custom editor guide][custom-editor] shows a disabled default tab for a
replacement.

### Legacy editor rendering

On 2026-12-13 (Sydney), we reloaded the same draft entry in Safari after
changing its Editor Interface. A CMA GET confirmed each stored representation.
For each override below, the web app opened that editor first. The table
compares each override with a plural `editors` list containing the same widget.

| Singular override | Widget alone in the list | Widget followed by a disabled `editor-builtin/default-editor` |
| --- | --- | --- |
| Inline UI extension | Added a working Editor tab beside the extension. | Matched the original tabs, selection and extension content. |
| `editor-builtin/reference-tree` or `editor-builtin/tags-editor` | Added a working Editor tab beside References or Tags. | Matched the original tabs and selection in both cases. |
| `editor-builtin/default-editor` | Matched the original tabs, selection and entry form. | Not tested. |

The web app also displayed built-in tabs absent from the stored list.
Putting Tags first opened Tags. Putting References first and disabling Tags
opened References and hid Tags. Omitting both properties on a subsequent
write removed the extension tab and restored the standard entry form.

In a separate Safari experiment the same day, we installed a private app at
the `entry-editor` location. Its Contentful-hosted page displayed a static
marker. We compared the same draft before and after applying a saved plan
that changed a field control with `ignore_changes = [editors]`. A CMA GET
confirmed that `editors` contained the app with its original settings,
followed by a disabled default editor.

- The installed app kept the same marker, selection and tab order. With
  the app explicitly disabled, both representations opened References
  and showed neither the app nor the default editor. An unavailable app ID
  and an unfamiliar namespace gave the same fallback in this experiment.
- When the default editor came first and the app second, selecting the app
  displayed its marker. With two tabs for the same app, selecting one
  selected both and loaded two panes, even with different settings.
- Uninstalling the app left its tab and the disabled default in the next
  two CMA reads. The Editor Interface version did not change.

These checks established rendering and selection only. The static page
did not exercise the App SDK or consume the settings.

[sdk-editor]: https://github.com/contentful/contentful-management.js/blob/1b7c252c8703c7a7249154394b70a5ed5818a88f/lib/entities/editor-interface.ts#L49-L108
[sdk-parameters]: https://github.com/contentful/contentful-management.js/blob/1b7c252c8703c7a7249154394b70a5ed5818a88f/lib/entities/widget-parameters.ts#L20-L21
[sdk-tabs]: https://github.com/contentful/contentful-management.js/blob/1b7c252c8703c7a7249154394b70a5ed5818a88f/lib/constants/editor-interface-defaults/editors-defaults.ts#L3-L39
[custom-editor]: https://www.contentful.com/developers/docs/extensibility/app-framework/editor-interfaces/#custom-editor
[live-preview]: https://www.contentful.com/developers/docs/tutorials/preview/live-preview/#live-preview-and-custom-editor
[migration-serialization]: https://github.com/contentful/contentful-migration/blob/e0f2f80a1d8b0dcc6ce0730a230a096693ddf27a/src/lib/entities/content-type.ts#L678-L687
