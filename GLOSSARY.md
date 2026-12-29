# Contentful Terraform provider glossary

The same word can name a Contentful object, a Terraform concept or part of an HTTP message. Use the name from the system whose behavior you are describing. For example, an App Definition appears as `AppDefinition` in Contentful JSON and `contentful_app_definition` in Terraform.

## Language

[APIs and access](#apis-and-access) · [Scope and identity](#scope-and-identity) · [Content model and preview](#content-model-and-preview) · [Drafts and versions](#drafts-and-versions) · [Apps and webhooks](#apps-and-webhooks) · [Terraform and Contentful operations](#terraform-and-contentful-operations) · [Requests and responses](#requests-and-responses)

### APIs and access

The **Content Management API (CMA)** is Contentful's read/write API for content, content models and settings. Reads can include unpublished changes.
_Avoid_ expanding CMA as “Contentful Management API”.

The **User Management API (UMA)** covers users, teams and memberships. Contentful documents organization teams and **Team Space Memberships** here.

The **Content Delivery API (CDA)** serves published content. A **Delivery API key** supplies an access token for the permitted environments in a space.

The **Content Preview API (CPA)** serves content including drafts. The **Preview API key** paired with a **Delivery API key** has its own access token for the permitted environments.

A **Personal Access Token** is a user's credential for the **CMA**. Its ID identifies the token for management, while the token value authenticates requests.

A **Team** groups users in an **Organization**. A **Team Space Membership** grants a team access to a **Space** through roles or administrator access, while a **Space Membership** grants access to an individual user.

A **Role** describes permissions and policies in a space. A policy allows or denies actions, optionally subject to a constraint.

### Scope and identity

An **Organization** is the scope for **Teams**, **App Definitions** and taxonomy. A **Space** within an organization contains environments and space-wide settings such as roles and webhooks.

**Space Enablements** are the feature settings for a **Space**, including cross-space links and space templates.

An **Environment** holds an isolated copy of content and configuration within a **Space**. The source environment supplies the initial copy when cloning, and the new environment has its own ID and readiness status.

**Environment readiness** means that Contentful reports the status `ready`. An **Environment** can already have an ID while creation is still in progress.

An **Environment Alias** is a named reference to a target **Environment**. On endpoints that accept an alias in place of an environment ID, the requested ID can stay the same while the target changes.

A **system ID** identifies a Contentful object within its scope. The meaning of `sys.id` depends on the enclosing object, from a target ID in a **Link** to an error code in a Contentful error.

**Endpoint identity** consists of the values that identify the addressed Contentful object. An **Editor Interface** is addressed by space, environment and Content Type, while a Webhook Signing Secret is addressed by space alone.
_Avoid_ assuming that every `sys.id` in a response forms part of the address.

**Resource identity** is Terraform's structured set of identifying attributes for a **managed resource**, also used for import by identity. A Terraform **resource address** such as `contentful_entry.article` identifies a resource in configuration or state.

An **import ID** is the string used with `terraform import` or the `id` argument of an `import` block. It can combine several IDs, as in `space_id/environment_id/entry_id`, or consist of one **system ID**, as for a Personal Access Token.

The **`id` attribute** can hold a single ID, a composite ID or a lookup identifier such as `organizations/{organization_id}/spaces`. Nested `id` attributes can name a field or parameter within its definition.
_Avoid_ “legacy ID” for the current `id` attribute.

### Content model and preview

A **Content Type** defines the fields and validations for **Entries** of that type. The content model can contain many Content Types.

An **HTTP media type** describes the format of a message body. A webhook's `transformation.content_type` selects a media type, while the `content_type` filter for **Entries** selects a **Content Type** by ID.

An **Entry** is an instance of a **Content Type**. Its fields hold content keyed by field ID and locale code.

An **Editor Interface** configures how editors work with a **Content Type**, including field controls, layout, sidebar and editors.

On an active **Content Type**, a **disabled field** (`disabled`) is [hidden by default in the entry editor](https://www.contentful.com/help/fields/hide-field-when-editing/). An **omitted field** (`omitted`) remains in the model and the **CMA**, but [activation](https://www.contentful.com/developers/docs/references/content-management-api/content-types/#omitting-fields) excludes it from **CDA** and **CPA** responses.

A **Locale** is a localization configuration in an **Environment**. Its **system ID** identifies the Locale, its code identifies localized values and its fallback code refers to another Locale by code.

A **Link** is a Contentful reference with `sys.type` equal to `Link`, the target type in `sys.linkType` and its ID in `sys.id`.

**ResourceLink** is a field type for references to external resources or **Entries** in other spaces. The **Content Type** lists permitted targets in `allowedResources`, while an **Entry** field value identifies a specific target.

A **Contentful Resource Name (CRN)** identifies a space, environment or other resource in Contentful. For [cross-space references](https://www.contentful.com/developers/docs/references/content-management-api/cross-space-references/), `source` identifies the allowed source environment and `sys.urn` on the reference identifies the target **Entry**.

A **Tag** is an environment-scoped label. An Entry can carry both tags and organization-scoped **Taxonomy Concepts** in its metadata.

A **Taxonomy Concept** is a classification with a preferred label and optional relationships to other concepts. A **Concept Scheme** groups concepts and identifies its top concepts.

A **Preview Environment** is the space-level content preview platform that associates Content Types with preview URLs. The `preview_environment_id` identifies that platform independently of the **Environment** that holds the content.

**Live preview variables** are the values of custom preview tokens in an environment. These tokens are placeholders in preview URLs, distinct from **CPA** access tokens.

### Drafts and versions

A **draft** is a saved version of an **Entry** or **Content Type** before **publication** or **activation**. An **Entry** with draft changes can still have a published version, and a **Content Type** with draft changes can still have an active version.

In a Contentful response, **version** refers to `sys.version`. When an operation checks this version, the `X-Contentful-Version` request header supplies the expected value.

When present, **published version** (`sys.publishedVersion`, or `publishedVersion` in context) identifies the draft published for an **Entry** or activated for a **Content Type**. Terraform's `published_version` can differ from Contentful's **version** immediately after publication or activation.

**Publication** makes a draft available as published content. The provider publishes and unpublishes whole **Entries**, while Contentful also supports locale-based publishing.

**Activation** makes a Content Type draft effective in an environment. Activation and deactivation use the same `/published` path suffix as Entry **publication** and unpublishing.
_Avoid_ “publish” for activating a **Content Type**.

A **pending draft version** identifies a draft the provider wrote and may still need to publish or activate. Reading a draft alone cannot establish who wrote it.

### Apps and webhooks

An **App Definition** describes an app in an organization, including its locations and parameter definitions. An **App Installation** associates that app with an environment and supplies installation parameter values.

A **Marketplace App Definition** describes an app offered through the Contentful Marketplace. The app definition ID identifies the app to install.

An **installation parameter** applies to the **App Installation** as a whole. An **instance parameter** applies to a particular use of the app, such as a field editor.

A **Secret parameter** has the type `Secret` in the **App Definition**. A string of asterisks in an **App Installation** response can represent a masked secret or a literal value.

An **App Bundle** is a deployable set of app files associated with an **App Definition**. A **Function** runs app code in Contentful, for example to handle an event.

A **UI Extension** is an environment-scoped editor integration. Its configuration describes the extension and its parameter definitions, separately from the installed parameter values.

A **supported field type** describes a kind of field an app or **UI Extension** can edit, such as an array of Entry links. The **Editor Interface** selects the editor for a particular field.

An **App Action** is an operation an app exposes for invocation through an endpoint or Function. An **App Event Subscription** selects events for delivery to an endpoint or Function across installations of the app.

A **Resource Provider** represents an external source of resources connected through an app. A **Resource Type** describes a kind of external resource such as `Catalog:Product`.

An **App Key** is a public key registered on an **App Definition**. In [Contentful's App Key representation](https://www.contentful.com/developers/docs/references/content-management-api/app-keys/), the public-key fingerprint is the value of `jwk.kid`, `jwk.x5t` and the App Key ID.
_Avoid_ “JWK thumbprint” for this Contentful fingerprint.

An **App JWT** is a JSON Web Token signed with the private key corresponding to an **App Key**. Exchanging it for an **App Access Token** gives the app a credential scoped to one **App Installation** in a concrete **Environment**.

A **Webhook Definition** is the space-level configuration of a webhook, including its topics, filters and destination. A delivery is an HTTP request sent to the destination.

A **signing secret** is a symmetric key shared with a request recipient. An **App Signing Secret** authenticates requests to the app backend for one **App Definition**, while a **Webhook Signing Secret** is shared across the webhooks in a **Space**.

### Terraform and Contentful operations

The **Terraform provider** `cysp/contentful` exposes the resources and data sources used to work with Contentful. A provider alias selects a particular configuration of this plugin.

A **managed resource** describes a remote object or configuration whose lifecycle Terraform manages. For example, `contentful_resource_type` is the Terraform resource type for managing a Contentful **Resource Type**.

A **data source** reads information into Terraform. The `contentful_locales` data source combines pages of **Locales** into one result, while the `contentful_locale` **list resource** discovers resource identities for a Terraform `list` block.

A **collection response** from Contentful represents one page of items. The Contentful `limit` bounds a page, while a Terraform `list` block's `limit` bounds the total number of results.

**Configuration** describes what the practitioner supplied to Terraform. The **effective plan** contains planned values after lifecycle processing such as `ignore_changes`, so a planned value can differ from the configured value.

**Prior state** is the previous representation of the resource available to a Terraform operation. During **refresh**, Terraform asks the provider to read the remote object to update that representation.

**Drift** is a change to the remote object relative to recorded state. A different ordering of equivalent Entry metadata can be a change in representation alone.

**Private state** is provider-maintained data stored alongside Terraform resource attributes, such as a Contentful **version** or a **pending draft version**. Anyone with access to the state can read this data.

A **sensitive value** is redacted in normal Terraform output. The value can still appear in state and saved plans.

A **write-only argument** such as `value_wo` excludes its input from planned and applied resource values. A saved plan can still contain that secret in configuration, ordinary input variables or prior state.

An **ephemeral resource** supplies a temporary value such as an **App JWT** without storing it in the plan or state. Terraform's use of the value during an operation is distinct from the token's expiration time.

A **verifier** is comparison data for a previously acknowledged secret. Neither a verifier nor a redacted response proves which complete secret is currently in Contentful.

**Destroy** is the Terraform operation to remove a managed instance. The provider's `Delete` method can request deletion of an **Entry** (HTTP `DELETE`), request revocation of a **Personal Access Token** (HTTP `PUT`) or leave an **Editor Interface** in place.

**Replacement** combines creation and destruction of resource instances. An overwrite at an existing Contentful ID can occur in a single request, even during the creation step of a replacement.

### Requests and responses

**Unknown** describes a Terraform value that has yet to be determined. It differs from a known empty collection, a null value and an unrecognized Contentful value.

**Terraform null** represents absence of a value. Depending on the attribute, it can lead to omission of a JSON member or an explicit JSON `null`, while `jsonencode(null)` produces a known Terraform string.

The provider's **OpenAPI description** models selected Contentful operations. **ogen** generates Go representations of those operations and their request and response types.

An **optional property** in the **OpenAPI description** may be absent. A **nullable property** may contain JSON `null`.

For example, the provider's **Locale** request requires `fallbackCode` and allows null. The response also permits omission, so [ogen distinguishes](https://ogen.dev/docs/types/optional/) a required nullable string (`NilString`) from an optional nullable string (`OptNilString`).

An **operation ID** (`operationId`) names one HTTP operation in the OpenAPI description. For example, `activateContentType` and `publishEntry` distinguish two different PUT requests.

**Request conversion** builds a Contentful request from Terraform values. **Response projection** maps a Contentful response to values in a Terraform schema.

**Mutation reconciliation** compares the result of a write with the **effective plan** and the **endpoint identity**.

**Recovery state** is the information available to resume management after an incomplete or inconsistent operation. The provider can return state with an error, and Terraform Core determines what it saves.
_Avoid_ “publish” when describing a state update or list result that could be confused with **Entry** publication.
