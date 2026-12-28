# Changelog

## [0.4.2](https://github.com/cysp/terraform-provider-contentful/compare/v0.4.1...v0.4.2) (2026-12-28)


### Bug fixes

* **contentful-management-go:** advance Team versions in the CMA test server ([32a01ba](https://github.com/cysp/terraform-provider-contentful/commit/32a01ba89012c647bdaf99278196f43440b43e8a))
* **contentful-management-go:** isolate App Definition children in the CMA test server ([43e6873](https://github.com/cysp/terraform-provider-contentful/commit/43e687317f6b66555b35a487256be3f80f8ef61e))
* **contentful-management-go:** preserve CMA error statuses for lifecycle decisions ([3579fce](https://github.com/cysp/terraform-provider-contentful/commit/3579fceb8c374242e0dccfca298ad3bb2c32c944))
* **contentful-management-go:** preserve HTTP 401 for App Event Subscriptions ([0ef495e](https://github.com/cysp/terraform-provider-contentful/commit/0ef495e74e1f8ce0211df22cfd657b5b9fb01698))
* **provider:** check the requested scope before publishing app, key and team lookups ([756cbeb](https://github.com/cysp/terraform-provider-contentful/commit/756cbeb5cacda7a0275d6152c93f7bd74f1e2f6c))
* **provider:** decline retries when Retry-After exceeds duration limits ([2d4a4c4](https://github.com/cysp/terraform-provider-contentful/commit/2d4a4c482f76c7dab48b454ca1d4ba933626c343))
* **provider:** guard empty Webhook IDs from older state ([34b516d](https://github.com/cysp/terraform-provider-contentful/commit/34b516da3695e74062387227ee51f5340bc09555))
* **provider:** keep App Installation error text out of diagnostics and logs ([f4c6f07](https://github.com/cysp/terraform-provider-contentful/commit/f4c6f07d1e696889b3cd13a57bf0645f27ce6124))
* **provider:** omit credential source excerpts from Webhook warnings ([5eed7fb](https://github.com/cysp/terraform-provider-contentful/commit/5eed7fbfec309dbd054713f73c6ed423de67643a))
* **provider:** recover Preview Environment writes with empty response IDs ([507690a](https://github.com/cysp/terraform-provider-contentful/commit/507690a95f97f28bb9c9c68a9552f8e1c800793e))
* **provider:** reject Contentful:Entry as an external Content Type resource ([d2f99d8](https://github.com/cysp/terraform-provider-contentful/commit/d2f99d81c95c4df961274aef439735128c01039b))
* **provider:** reject empty generated IDs before saving created resources ([b39e6bb](https://github.com/cysp/terraform-provider-contentful/commit/b39e6bbce30d3e5de8888562d9c6eab557f96864))
* **provider:** report duplicate webhook headers in Contentful responses ([38fa133](https://github.com/cysp/terraform-provider-contentful/commit/38fa1335edd8ba0309f33158ff7462788c99fdd0))
* **provider:** stop requests with empty resource IDs in prior state ([618656f](https://github.com/cysp/terraform-provider-contentful/commit/618656f2e9cfe006491ea69e48c20fb49e86ce40))
* **provider:** verify the personal access token ID on revocation ([277c8c4](https://github.com/cysp/terraform-provider-contentful/commit/277c8c4ee6897ae386dee5838481a305af8154b3))
* **terraform-plugin-framework-reflection:** reject unassignable attribute values ([a9fbcf6](https://github.com/cysp/terraform-provider-contentful/commit/a9fbcf6d2c03d1f218199e2b6c22e4bbd0d7fb51))


### Documentation

* **agents:** focus Terraform guidance and tests on provider behavior ([a23c4e4](https://github.com/cysp/terraform-provider-contentful/commit/a23c4e4acceffa69d1248825191da89c8e42fcb3))
* **provider:** clarify how base URL queries affect requests ([a53a74b](https://github.com/cysp/terraform-provider-contentful/commit/a53a74b0fc88b8a8da0cf350b8c7fcc3dfe0736e))
* **provider:** prepare token consumers before removing the state binding ([e3906b6](https://github.com/cysp/terraform-provider-contentful/commit/e3906b6fe96fa94daf9c00dba5e34d889b035a22))
* **provider:** warn about reusing a Function action ID during replacement ([f4d7ad6](https://github.com/cysp/terraform-provider-contentful/commit/f4d7ad6c6f472d59b16b867883ae68548e72f514))


### Tests

* **contentful-management-go:** check each sibling after App Definition deletion ([c6c1eee](https://github.com/cysp/terraform-provider-contentful/commit/c6c1eee88b77a872f471edbeaba957489ec9364d))
* **contentful-management-go:** isolate HTTP clients across parallel integration tests ([8c72b64](https://github.com/cysp/terraform-provider-contentful/commit/8c72b646a74afd6ccad6b61cad857d1c17deaf3b))
* **contentful-management-go:** simplify App Key validation and check rejected material ([bbc1565](https://github.com/cysp/terraform-provider-contentful/commit/bbc1565cf5a78d04d058eb344bf857122a52d0db))
* **contentful-management-go:** simplify Taxonomy fixtures and verify complete errors ([ae268d1](https://github.com/cysp/terraform-provider-contentful/commit/ae268d14f978ed2c8641b83c729efef730051598))
* **contentful-management-go:** use synctest for rate limit windows ([bc4359d](https://github.com/cysp/terraform-provider-contentful/commit/bc4359dcf884bf98c48fbf9ba208faa2f4899f90))
* **contentful-management-go:** verify both Team version conflicts over HTTP ([5367f32](https://github.com/cysp/terraform-provider-contentful/commit/5367f32d411496303f8955823e2829a7aac30a06))
* **contentful-management-go:** verify Live Preview Variables isolation and deletion ([f5f62ef](https://github.com/cysp/terraform-provider-contentful/commit/f5f62efb7102c0ec650e68e1524e665bbfc73bf8))
* **contentful-management-go:** verify sibling App Definition records survive deletion ([9c562dc](https://github.com/cysp/terraform-provider-contentful/commit/9c562dcf24924e363f93ea4c41a2595abf8d08c2))
* distinguish Live Preview Variables failures and missing documents ([773aaeb](https://github.com/cysp/terraform-provider-contentful/commit/773aaeb9d45b6cac4b50f32c2104961b4ad4a348))
* **provider:** build the provider once for direct Terraform CLI tests ([683d2b9](https://github.com/cysp/terraform-provider-contentful/commit/683d2b93770aa02a56f61ec8001f91ad0f9e053d))
* **provider:** check App Key fingerprints independently when one is unknown ([78303a1](https://github.com/cysp/terraform-provider-contentful/commit/78303a1a2c573e41c292c1afc54e084ef265bdc9))
* **provider:** check decoded webhook credentials across recovery and migration ([ad6891c](https://github.com/cysp/terraform-provider-contentful/commit/ad6891c0d39c5104e3352e5080a71805d4fceeed))
* **provider:** check ephemeral resource documentation against registrations ([cf2fa0b](https://github.com/cysp/terraform-provider-contentful/commit/cf2fa0b3a6d49a0fafc471e3eb92cfe3cc9bb640))
* **provider:** check Locale diagnostic severity and name attribution ([525d041](https://github.com/cysp/terraform-provider-contentful/commit/525d041bd3a11eecdc637583fae3b3bf18ea86fd))
* **provider:** check the Extension response version before refresh ([d6898f5](https://github.com/cysp/terraform-provider-contentful/commit/d6898f5559dbb34ea122fce067f364aef3dcdfbb))
* **provider:** check Webhook signing secret summaries and unconfirmed writes ([508869f](https://github.com/cysp/terraform-provider-contentful/commit/508869ffb8d7bb448c46e20c09608e4faea7272d))
* **provider:** confirm Preview Environment absence after DELETE returns 404 ([bdfe2c2](https://github.com/cysp/terraform-provider-contentful/commit/bdfe2c299903c4c72227e1a411d95e03d4324e01))
* **provider:** consolidate App lifecycle and Extension source checks ([0a6a663](https://github.com/cysp/terraform-provider-contentful/commit/0a6a66342259ae8e69b9fdd29eef01384a3be434))
* **provider:** consolidate Content Type drafts and isolate missing Environment errors ([9b34bf7](https://github.com/cysp/terraform-provider-contentful/commit/9b34bf7801f6c07dd3ead2542ae95cd07185c546))
* **provider:** consolidate Content Type mutation history and version overrides ([37a8e0a](https://github.com/cysp/terraform-provider-contentful/commit/37a8e0acb5ea5a19e37d8658eae77ef6f1c8e4b2))
* **provider:** consolidate discovery scope and state checks ([8cbfa9b](https://github.com/cysp/terraform-provider-contentful/commit/8cbfa9bdf7fce6358b52262a1a0c521ec99239a0))
* **provider:** consolidate Entry response faults and check projection independently ([b964793](https://github.com/cysp/terraform-provider-contentful/commit/b9647934d71de8bd1c9a05a14c718f57c7c67e32))
* **provider:** consolidate Webhook filter conversion checks ([b9c4f58](https://github.com/cysp/terraform-provider-contentful/commit/b9c4f58945991e0375550bf0c732cfd5a9bb9b82))
* **provider:** cover rate-limited Space Enablements PUT attempts ([e2d35ca](https://github.com/cysp/terraform-provider-contentful/commit/e2d35ca4604aa29f0573c96f96f1e69dad9c2216))
* **provider:** cover rearming a pending Taxonomy identity fault ([a9a0334](https://github.com/cysp/terraform-provider-contentful/commit/a9a0334db00acb0bd0aa5feb2b12ba1eeb46c6ac))
* **provider:** detect App Signing Secret writes during CLI import ([ef1725c](https://github.com/cysp/terraform-provider-contentful/commit/ef1725c8e4ec061cd2076271874b93bff3230f64))
* **provider:** detect unintended writes during Entry import and refresh ([ddbdc7e](https://github.com/cysp/terraform-provider-contentful/commit/ddbdc7e17ad401f696cd30a76c163d3f249a16ca))
* **provider:** exercise stale Preview Environment writes through the mocked API ([6dbc4e9](https://github.com/cysp/terraform-provider-contentful/commit/6dbc4e904162256cb1bac1cd30abb55f9b24486c))
* **provider:** expose repeated version headers in Taxonomy requests ([f09e22f](https://github.com/cysp/terraform-provider-contentful/commit/f09e22f87637942a997cf1b63f926261eb1ab689))
* **provider:** isolate App Action identity errors and verify import requests ([cf64a68](https://github.com/cysp/terraform-provider-contentful/commit/cf64a68f0c8fdd25f8c7d3b58c4b10fcec6b5b26))
* **provider:** isolate App Action parent identity mismatches ([acc5fce](https://github.com/cysp/terraform-provider-contentful/commit/acc5fce771860bbcc9c31d1466cc5246e80cd4b0))
* **provider:** isolate conversion failures with configured resources ([658121d](https://github.com/cysp/terraform-provider-contentful/commit/658121d903683ae2c89d379fe28c2f98e32d2059))
* **provider:** isolate Environment status and alias projection checks ([0efab7c](https://github.com/cysp/terraform-provider-contentful/commit/0efab7c909432ae9b76843a2d53813db3f1b80ac))
* **provider:** isolate Preview Environment cleanup and verify stale updates ([d088759](https://github.com/cysp/terraform-provider-contentful/commit/d088759adb21f00a7cae5b1b1ac9a6b461cb568b))
* **provider:** isolate Taxonomy response faults and verify label patches ([56fab19](https://github.com/cysp/terraform-provider-contentful/commit/56fab192354d0f4c29a6d17a8f417e902828c0fa))
* **provider:** move process-wide CLI setup into shared support ([e9e42d0](https://github.com/cysp/terraform-provider-contentful/commit/e9e42d091435af83131ea05b8cadad60f513c5f7))
* **provider:** reuse public key fixtures in mocked App Key tests ([c04c23c](https://github.com/cysp/terraform-provider-contentful/commit/c04c23c04129a39ce2aa6d5d65a6ba982a76b26e))
* **provider:** share Content Type discovery and list fixtures ([bc8b802](https://github.com/cysp/terraform-provider-contentful/commit/bc8b80235f1d451a19e1e56596b73d9dc0d3a931))
* **provider:** simplify private state and protocol test setup ([4273a5a](https://github.com/cysp/terraform-provider-contentful/commit/4273a5a52ca2448f4368e16fc6dfa29e8c82fdfa))
* **provider:** verify complete Space Enablements PUT requests ([aae0425](https://github.com/cysp/terraform-provider-contentful/commit/aae0425c2389ccf3002812079df9458d88292046))
* **provider:** verify Content Type request snapshots own their data ([8eae320](https://github.com/cysp/terraform-provider-contentful/commit/8eae3200afa1b2550d6da1fdfe7286817f6ab4be))
* **provider:** verify Editor Interface conversion and concurrent updates ([32694c4](https://github.com/cysp/terraform-provider-contentful/commit/32694c4aef21f5c187b64ea1b88f5ea65bd53839))
* **provider:** verify failed imports and Resource Type import before update ([6c9d629](https://github.com/cysp/terraform-provider-contentful/commit/6c9d6290eb55419bc20e4d11c6daed5db614a6b3))
* **provider:** verify Locale request count and checkpoint identity ([c6158e0](https://github.com/cysp/terraform-provider-contentful/commit/c6158e0c6896815d9b5a8c730a5ad15bf5440f71))
* **provider:** verify pagination yields and retry log redaction ([e66e783](https://github.com/cysp/terraform-provider-contentful/commit/e66e7830e4e449f397dd7c4475c88bab354c7a52))
* **provider:** verify Preview Environment conversion through the protocol ([11c71b8](https://github.com/cysp/terraform-provider-contentful/commit/11c71b821e0dcfd05ef84005e98d09cb8461a95f))
* **provider:** verify Preview Environment recovery against returned IDs ([e61a62d](https://github.com/cysp/terraform-provider-contentful/commit/e61a62d36208db04ebeada3a083472c4cded618d))
* **provider:** verify signing secret deletion and recovery guidance ([7ff0d7e](https://github.com/cysp/terraform-provider-contentful/commit/7ff0d7e9f5507f57222711630a0807470b17f97c))
* **provider:** verify the pending Entry draft before import ([7dbbaec](https://github.com/cysp/terraform-provider-contentful/commit/7dbbaecf93164c12102a6c1acaa90829f7fc5afa))
* **provider:** verify Webhook credential diagnostics and lifecycle logs ([0728c17](https://github.com/cysp/terraform-provider-contentful/commit/0728c171138410ccd4e74956b4493198730837b9))
* **provider:** verify webhook filter diagnostics and deferred credential selection ([aa78244](https://github.com/cysp/terraform-provider-contentful/commit/aa78244433c94f905a9d090969b8248f1a1a8903))


### Refactoring

* **contentful-management-go:** remove redundant OpenAPI inputs ([ba329d4](https://github.com/cysp/terraform-provider-contentful/commit/ba329d4e8a1c83a5803c8b57f0a8dd2b4e8d5933))
* **provider:** checkpoint Role and Extension versions from mutation responses ([65f69ff](https://github.com/cysp/terraform-provider-contentful/commit/65f69fff4b6ae30f0214c738bbb9834981e5a63e))
* **provider:** compare projected Entry fields once and unify unpublish checks ([8758de7](https://github.com/cysp/terraform-provider-contentful/commit/8758de72be86ee24965625df27c3dc745221d3d7))
* **provider:** consolidate discovery response errors ([0f4871c](https://github.com/cysp/terraform-provider-contentful/commit/0f4871ca3cc5178d01f0f93967e9e87a4be503ee))
* **provider:** convert Content Type allowed resources once ([ff148dd](https://github.com/cysp/terraform-provider-contentful/commit/ff148dd1414230c2ed6ced6f4dc1cd037d7fd9e0))
* **provider:** remove unreachable lifecycle checks and unused action data ([fabe745](https://github.com/cysp/terraform-provider-contentful/commit/fabe745fd93cd16ed9a818fb0e4a1660d7118f93))
* **provider:** require JSON marshalers for Taxonomy patches ([95a30cc](https://github.com/cysp/terraform-provider-contentful/commit/95a30cc80aa153c7274534d6f68ee3aa4a2782c1))
* **provider:** reuse typed value descriptors and simplify fixture construction ([3d5bb1d](https://github.com/cysp/terraform-provider-contentful/commit/3d5bb1d4b827012a138e616c042c1ac2b19ffdf3))
* **provider:** share App Definition request preparation and parameter schemas ([a489abf](https://github.com/cysp/terraform-provider-contentful/commit/a489abf8c65a8967bc5adbc61945f685422798c1))
* **provider:** share collection fetch diagnostics ([691cf99](https://github.com/cysp/terraform-provider-contentful/commit/691cf9989d211d65d1fd1b486941d98fe1c86887))
* **provider:** share Locale mutation state publication ([04d08db](https://github.com/cysp/terraform-provider-contentful/commit/04d08dbcece1745bf76fd713f01361bdc5b9abca))
* **provider:** share the final cancellation check for discovery data sources ([a6c7ca6](https://github.com/cysp/terraform-provider-contentful/commit/a6c7ca6da00b5e0c2d3210850f3be45bff70e6e3))
* **provider:** share validated App Installation writes ([d96c232](https://github.com/cysp/terraform-provider-contentful/commit/d96c2327213fcfdb980298acbb6961edb839f08d))
* **provider:** simplify App Action and App Definition parameter conversion ([fa5d16f](https://github.com/cysp/terraform-provider-contentful/commit/fa5d16ff8fbdca3fc1206fcc5c20dc05b74e534e))
* **provider:** simplify Content Type mutation response projection ([f6f8177](https://github.com/cysp/terraform-provider-contentful/commit/f6f817725e742d036e638a4738323600e4fbf6b3))
* **provider:** simplify Contentful rate limit header selection ([3e20f01](https://github.com/cysp/terraform-provider-contentful/commit/3e20f01705478892f5cf47ec3d03c24d81a23e60))
* **provider:** simplify Entry list requests and ordered map conversion ([dc23ee5](https://github.com/cysp/terraform-provider-contentful/commit/dc23ee5f3bb7b5b150589709ef2e75d0bbe9ee89))
* **provider:** simplify Entry publication and Content Type activation recovery ([5ffee6a](https://github.com/cysp/terraform-provider-contentful/commit/5ffee6a9a7a9a6843b43b3074366ff3722c70955))
* **provider:** simplify pending Entry and Content Type draft planning ([e6d85d2](https://github.com/cysp/terraform-provider-contentful/commit/e6d85d231507823e8bac8928dc86b34b8c8b53e4))
* **provider:** simplify preview response comparison and configuration deltas ([17e1f2a](https://github.com/cysp/terraform-provider-contentful/commit/17e1f2a18e86c622832bf87dbf1144f5002ad797))
* **provider:** simplify sorting after collection reads ([5dfe116](https://github.com/cysp/terraform-provider-contentful/commit/5dfe116789f703e5cc730b9ddaf9a39c4d5bba66))
* **provider:** simplify taxonomy mutation response projection ([15c5ce7](https://github.com/cysp/terraform-provider-contentful/commit/15c5ce787221696bd624cf7d569d8b8726dd0366))
* **provider:** simplify Webhook filter encoding and optional schema attributes ([7bfe1e1](https://github.com/cysp/terraform-provider-contentful/commit/7bfe1e187cf1565113490be073ae0fd846e559d9))


### Maintenance

* **deps:** bump indirect dependencies ([3f22b97](https://github.com/cysp/terraform-provider-contentful/commit/3f22b97e57aa04d2c82b16ae513f70ddf988554f))
* **deps:** bump indirect dependencies ([0534425](https://github.com/cysp/terraform-provider-contentful/commit/0534425bb63adf5cc59c508cedf2b2af779656ac))
* **deps:** bump pullfrog/pullfrog from 0.1.192 to 0.1.195 ([9f789fc](https://github.com/cysp/terraform-provider-contentful/commit/9f789fc1e2c1bf48f69daac33e0e507df37d0635))
* remove redundant generation comments and empty fixture file ([ccb7fa7](https://github.com/cysp/terraform-provider-contentful/commit/ccb7fa72fca43eae923602c3bb487dcdd60e73e9))

## [0.4.1](https://github.com/cysp/terraform-provider-contentful/compare/v0.4.0...v0.4.1) (2026-12-23)


### Bug fixes

Upgrading from v0.4.0 requires no configuration changes or state migration.

* **Taxonomy** — Updates to [`contentful_taxonomy_concept`](https://github.com/cysp/terraform-provider-contentful/blob/ee5106a5db7c66ac397002101c61f0069f78a860/docs/resources/taxonomy_concept.md) and [`contentful_taxonomy_concept_scheme`](https://github.com/cysp/terraform-provider-contentful/blob/ee5106a5db7c66ac397002101c61f0069f78a860/docs/resources/taxonomy_concept_scheme.md) now omit unchanged relationship lists. Concept updates also omit unchanged `alt_labels`, `hidden_labels` and `notations`. This prevents unrelated edits from restoring links that Contentful removed after planning. ([24b3625](https://github.com/cysp/terraform-provider-contentful/commit/24b36250b454e34e524226b055123d2fd2f9430d), [11af780](https://github.com/cysp/terraform-provider-contentful/commit/11af7803314dc39004706fbb82c1d2dd0182dacc))

  Changing a list or its order replaces the whole list. A change to labels, their order or the required locales replaces the whole label map. Use `[]` to clear a list and `{}` to clear a label map.

  If someone deletes a linked concept after planning, Contentful can accept your other changes while Terraform reports a relationship mismatch. Review a fresh plan before applying again.

* **Resource discovery** — [Terraform list queries](https://github.com/cysp/terraform-provider-contentful/blob/ee5106a5db7c66ac397002101c61f0069f78a860/docs/guides/resource-discovery.md) for `contentful_entry`, `contentful_content_type` and `contentful_locale` now stop at the requested positive `limit` even when Contentful returns extra items in a page. Increase the list limit if you need more results for import. ([1c5c796](https://github.com/cysp/terraform-provider-contentful/commit/1c5c796e5dca47e7d5404f6e482f3b28d03e9ea3))


### Documentation

* **release:** backfill the changelog in Release Please format ([5d22f12](https://github.com/cysp/terraform-provider-contentful/commit/5d22f12957b0a19200499d2bdf845d88570b7323))
* **release:** lead release notes with changes practitioners will see ([4737ecc](https://github.com/cysp/terraform-provider-contentful/commit/4737ecc27608f180c39ec2d9011cc88ec585dad6))


### Continuous integration

* **test:** reserve full response fuzzing for manual runs ([83bb014](https://github.com/cysp/terraform-provider-contentful/commit/83bb014557b96f790a715aa5217e333f45097eab))


### Tests

* **provider:** align Editor Interface and Preview Environment fixtures ([c1ef459](https://github.com/cysp/terraform-provider-contentful/commit/c1ef4598a8556e931d876301a621a9da52992d4b))
* **provider:** check combined Taxonomy Concept patch operations ([acd594a](https://github.com/cysp/terraform-provider-contentful/commit/acd594abe6ad3b98a0a7a55e9144e9619f285f0f))
* **provider:** check Content Type requests before projecting responses ([3f19101](https://github.com/cysp/terraform-provider-contentful/commit/3f1910143325f129750d781aa735777dccd6abbe))
* **provider:** check endpoint identity when reconciling mutations ([5d35444](https://github.com/cysp/terraform-provider-contentful/commit/5d354447fc75616c1efa5ac3dd8695fde545ee20))
* **provider:** check identity-only Entry list results ([97e072e](https://github.com/cysp/terraform-provider-contentful/commit/97e072e85c4ee3f36543f1a99f76ea2a2da89614))
* **provider:** check taxonomy update conversion errors before any request ([41ad2e6](https://github.com/cysp/terraform-provider-contentful/commit/41ad2e6cdd0dbdc37e20ef3bb6f70ad8a0de94c3))
* **provider:** check unavailable plans for configured taxonomy relationships ([ccbb9c7](https://github.com/cysp/terraform-provider-contentful/commit/ccbb9c74881c44ecfb7b6289839210c02f1d45b3))
* **provider:** consolidate endpoint recovery and version checks ([6841ee0](https://github.com/cysp/terraform-provider-contentful/commit/6841ee08ec6cefaab06068b1173a0089e2e943aa))
* **provider:** consolidate mutation reconciliation checks ([15b2b00](https://github.com/cysp/terraform-provider-contentful/commit/15b2b00ee76e80958f7f1333d1a2ec10396a6880))
* **provider:** detect decoder omissions and swapped parameter labels ([6d47fc5](https://github.com/cysp/terraform-provider-contentful/commit/6d47fc5913707929b00082ca2c8c37ed8f601e0f))
* **provider:** distinguish prior Editor Interface layout from the update response ([2a7f73a](https://github.com/cysp/terraform-provider-contentful/commit/2a7f73a90dc1f9357cf4eba5a021a59b49c3f85c))
* **provider:** distinguish Space Enablements recovery from prior state ([4064e6d](https://github.com/cysp/terraform-provider-contentful/commit/4064e6dd2d5a34dd50c6db78f8ddcfed7fd0c44c))
* **provider:** exhaust Space Enablements states and vary valid Content Type taxonomy lists ([7a6614b](https://github.com/cysp/terraform-provider-contentful/commit/7a6614bd6f48f0ed21dc20799953c2acaa4f72f9))
* **provider:** fuzz JSON normalization directly ([7481865](https://github.com/cysp/terraform-provider-contentful/commit/74818655f9c09af45f15cef0bd0efc065c4038ce))
* **provider:** generate structured App Definition and Extension responses ([5484e50](https://github.com/cysp/terraform-provider-contentful/commit/5484e5057f5562cc680b86d0002cebc493e4d0af))
* **provider:** isolate endpoint ID mismatches and verify Environment Alias version reuse ([317e921](https://github.com/cysp/terraform-provider-contentful/commit/317e9212c66f15beb12da27655a08ef3eb5c9f92))
* **provider:** isolate refresh ID mismatches and verify retained identity ([4dd0ea6](https://github.com/cysp/terraform-provider-contentful/commit/4dd0ea61155e2977fa1b12cf0138356ff58715df))
* **provider:** isolate Role and Webhook ID mismatches and Role policy swaps ([1011d48](https://github.com/cysp/terraform-provider-contentful/commit/1011d484abb266d17019053a1a9cca4d1d70f341))
* **provider:** name and share Entry import and update fixtures ([380cadc](https://github.com/cysp/terraform-provider-contentful/commit/380cadcce92cf3209380fe403e91095eba04e0a6))
* **provider:** name and share minimal Role fixtures ([0aa4dd8](https://github.com/cysp/terraform-provider-contentful/commit/0aa4dd847652d29c8b6c6e0848ca212171e15745))
* **provider:** name Content Type update fixtures by field changes ([a8f8960](https://github.com/cysp/terraform-provider-contentful/commit/a8f8960602d6e7bff885d42de547da819fc38d21))
* **provider:** name null and unknown taxonomy plan cases ([45ada34](https://github.com/cysp/terraform-provider-contentful/commit/45ada34b81cf7b36060f37094905af2f238f6d8b))
* **provider:** name Resource Type fixtures by field mapping ([fd2d8bf](https://github.com/cysp/terraform-provider-contentful/commit/fd2d8bf24d6888718bd86b4bf31f764490061f32))
* **provider:** pin App Event Subscription URLs for singleton and parent tests ([ac4b674](https://github.com/cysp/terraform-provider-contentful/commit/ac4b674b4393d4c5c14e34ee7f3491f8956dfa33))
* **provider:** pin private visibility for missing Tag import ([300068f](https://github.com/cysp/terraform-provider-contentful/commit/300068f110ba166dad1963cb3be2da1717d58a5e))
* **provider:** remove unused JSON string generator ([7c6e81d](https://github.com/cysp/terraform-provider-contentful/commit/7c6e81de9b88e597970c44b2a3f9f496913c4821))
* **provider:** replay upgrade risks from saved Terraform state ([1b746b7](https://github.com/cysp/terraform-provider-contentful/commit/1b746b78bfd6252ceffd55c4b0dd4925b793f330))
* **provider:** reuse Entry deletion configurations across lifecycle steps ([0c362d4](https://github.com/cysp/terraform-provider-contentful/commit/0c362d4feef160e3aba9714005337899e57faf8b))
* **provider:** reuse identical acceptance fixtures across lifecycle steps ([4c90754](https://github.com/cysp/terraform-provider-contentful/commit/4c9075444c95fe338a18d3610e0f140a7e5f7c08))
* **provider:** share App Installation fixtures across acceptance tests ([94132fe](https://github.com/cysp/terraform-provider-contentful/commit/94132fe1864d781404a89ed2b0e73c304d7e8cca))
* **provider:** share Editor Interface fixtures across acceptance tests ([bb38407](https://github.com/cysp/terraform-provider-contentful/commit/bb38407a3c9a6b05c1ebc00e7260dfc6ab069946))
* **provider:** share Resource Provider configuration by function ID ([1fdf712](https://github.com/cysp/terraform-provider-contentful/commit/1fdf71252aceb381f264017654647789726136a0))
* **provider:** share Tag configuration across import and update tests ([d6dc9ba](https://github.com/cysp/terraform-provider-contentful/commit/d6dc9ba2add14ae9574336d1db4ade82c36e1087))
* **provider:** share Teams and Environment Status Ready data source fixtures ([9965bc9](https://github.com/cysp/terraform-provider-contentful/commit/9965bc9a9fbd51048c0ca0e2c0c84dd1183be709))
* **provider:** share the App Definition import fixture ([060142d](https://github.com/cysp/terraform-provider-contentful/commit/060142d1f49e9218510e3ff33a37f8c61e0dd421))
* **provider:** share the App Event Subscription target URL fixture ([7c11468](https://github.com/cysp/terraform-provider-contentful/commit/7c11468042faea0f3a577a83e3e631a61bb94dad))
* **provider:** share the App Signing Secret configuration ([22df87f](https://github.com/cysp/terraform-provider-contentful/commit/22df87fd4c01ebf217c3d1964ea133b22548ba6d))
* **provider:** share the minimal Space Enablements import fixture ([31e0b94](https://github.com/cysp/terraform-provider-contentful/commit/31e0b94ca879183846fa3da86ffea118af87bd1c))
* **provider:** share the Team Space Membership configuration ([72ac8b7](https://github.com/cysp/terraform-provider-contentful/commit/72ac8b78b6e1f4bff120ce0339c3056e092402a6))
* **provider:** share the Webhook import fixture ([04ec13c](https://github.com/cysp/terraform-provider-contentful/commit/04ec13c38e67673a5c8b6ce23e184310c9d4f840))
* **provider:** share Webhook credential baselines across rejected plans ([4eaa98d](https://github.com/cysp/terraform-provider-contentful/commit/4eaa98dd9d5e83a38e5ab477cfdbba444e5b4650))
* **provider:** specify Tag lifecycle visibility explicitly ([238729f](https://github.com/cysp/terraform-provider-contentful/commit/238729f0696fa795d480848579301345bfdc79b0))
* **provider:** specify the initial App Event Subscription recovery URL ([06b82ec](https://github.com/cysp/terraform-provider-contentful/commit/06b82ec9973006a2645a78a51ade7e9a1a41186f))
* **provider:** vary Role action lists and the position of all ([af413d9](https://github.com/cysp/terraform-provider-contentful/commit/af413d9513b0295d8b51680223012fcf654ebd73))
* **provider:** verify App Installation recovery state after a contradictory update ([4ae1dad](https://github.com/cysp/terraform-provider-contentful/commit/4ae1dad3197e5dd9a65d6b402b1d7b1f0506de87))
* **provider:** verify known taxonomy collections reach the final patch ([05b4663](https://github.com/cysp/terraform-provider-contentful/commit/05b4663423475e280c97f97beb9d39f34125ee4b))
* **provider:** verify Role and Webhook refresh identity and independent PUT bodies ([e8e5070](https://github.com/cysp/terraform-provider-contentful/commit/e8e5070f52c2f12d639f63550c835dcb4c31fb3e))
* **provider:** verify taxonomy concept version survives timeout updates ([b8f663d](https://github.com/cysp/terraform-provider-contentful/commit/b8f663d50760ab3dffe609a5fbe39ef07355d8c2))
* **provider:** verify taxonomy recovery preserves the delete version ([3bd7fe3](https://github.com/cysp/terraform-provider-contentful/commit/3bd7fe3bacbec3c8c2d3376f41f87879a3a0cdb3))
* **provider:** verify version recovery across failed updates and refreshes ([d7b9c8a](https://github.com/cysp/terraform-provider-contentful/commit/d7b9c8ad38a44697dd0aead1a0cf0c44851bbb5d))


### Refactoring

* **contentful-management-go:** convert Content Type field items directly ([4addb26](https://github.com/cysp/terraform-provider-contentful/commit/4addb26b76311b23d3f8e0df2d01caeeae66dc5a))
* **contentful-management-go:** inline typed link sys construction ([faa5aae](https://github.com/cysp/terraform-provider-contentful/commit/faa5aae3d2a64e655412a74177345de7e75484b5))
* **contentful-management-go:** remove the unused mock rate limiter bypass ([b0a70e7](https://github.com/cysp/terraform-provider-contentful/commit/b0a70e79da0e8a9ddbfe91f6acb2f4de1263a365))
* **contentful-management-go:** share storage for organization, space and environment maps ([e18976b](https://github.com/cysp/terraform-provider-contentful/commit/e18976b0fd02d290021f5962fba0b8729d558384))
* **contentful-management-go:** simplify mock environment registration ([a66342b](https://github.com/cysp/terraform-provider-contentful/commit/a66342b0d8c19b811b617988a5f32f77537e38ed))
* **contentful-management-go:** use zero values for scoped maps ([e76ebe4](https://github.com/cysp/terraform-provider-contentful/commit/e76ebe49a943188aa12ee09cef0a6694450790f4))
* **provider:** build taxonomy patches in one pass ([e8d40d9](https://github.com/cysp/terraform-provider-contentful/commit/e8d40d9269f35562b3c2ae25fe30593b8b459865))
* **provider:** configure resources with concrete provider data ([068992b](https://github.com/cysp/terraform-provider-contentful/commit/068992bcc1e76c8d8417002641f127500d0dd078))
* **provider:** construct Space Enablements request fields directly ([b303c48](https://github.com/cysp/terraform-provider-contentful/commit/b303c4857264916b7ef4b9538bd02f55bde46b23))
* **provider:** defer Locale projection for identity-only queries ([c482f57](https://github.com/cysp/terraform-provider-contentful/commit/c482f573ccd4517dafb1e8b3299b00a2be8b7d9c))
* **provider:** encode Personal Access Token expiry directly ([1596343](https://github.com/cysp/terraform-provider-contentful/commit/15963436d3c876f7e33f747aff9f21a884f0a025))
* **provider:** share App Definition and Extension parameter response conversion ([7d17d07](https://github.com/cysp/terraform-provider-contentful/commit/7d17d07bc23b648f39998edd4156d876c76648ee))
* **provider:** share Delete response diagnostics across resources ([86d0703](https://github.com/cysp/terraform-provider-contentful/commit/86d07034c0c3cb821ae8ef97d18d12b1e7f6c1db))
* **provider:** share failure handling for managed resource reads ([616be13](https://github.com/cysp/terraform-provider-contentful/commit/616be136c603a67c489a9c29f31937c2e35d0441))
* **provider:** share the Resource Provider PUT on create and update ([9ad4721](https://github.com/cysp/terraform-provider-contentful/commit/9ad47213191279b43f3bccf8511ad4de3f7c1fb4))
* **provider:** share the Resource Type PUT on create and update ([7085531](https://github.com/cysp/terraform-provider-contentful/commit/7085531cab663345f4218ca87cfa09f2890bdb94))
* **provider:** simplify App Definition parameter options conversion ([5f227c2](https://github.com/cysp/terraform-provider-contentful/commit/5f227c2acebae9abbe5f4b3fea287f34832fd9b9))
* **provider:** simplify Content Type field response conversion ([ee5106a](https://github.com/cysp/terraform-provider-contentful/commit/ee5106a5db7c66ac397002101c61f0069f78a860))
* **provider:** simplify Entry response conversion ([9641062](https://github.com/cysp/terraform-provider-contentful/commit/9641062ecc8e9f19faf52636620a8756dad9f08f))
* **provider:** simplify list result projection ([7036263](https://github.com/cysp/terraform-provider-contentful/commit/70362632647361758d6e6acfdcb1bd671fc69200))
* **provider:** simplify taxonomy concept and scheme mutation preparation ([94f3ad7](https://github.com/cysp/terraform-provider-contentful/commit/94f3ad7fbaa8565ee4b70c008cd543f1413896d5))
* **provider:** use returned versions directly after create and update ([5906642](https://github.com/cysp/terraform-provider-contentful/commit/590664287651da336350300bae9450a334ae8867))


### Maintenance

* **deps:** bump chikachow/cyspbot-app-token-action ([92aabe2](https://github.com/cysp/terraform-provider-contentful/commit/92aabe24bc0f7a9de7ba1ffc6c78322a0a488556))
* **deps:** bump golangci/golangci-lint-action from 9.3.0 to 10.0.0 ([2e0f43d](https://github.com/cysp/terraform-provider-contentful/commit/2e0f43daeeea4a095228b53fba7dc0254422ceb2))
* **deps:** bump googleapis/release-please-action from 5.0.0 to 5.0.3 ([d32ee6d](https://github.com/cysp/terraform-provider-contentful/commit/d32ee6d6c7b7182d2f5d6b0d029e16704d201e1e))
* **deps:** bump googleapis/release-please-action from 5.0.3 to 5.0.4 ([6ec44dc](https://github.com/cysp/terraform-provider-contentful/commit/6ec44dcea74902340148378b1b0a370c479d6586))
* **deps:** bump indirect dependencies ([92d4f50](https://github.com/cysp/terraform-provider-contentful/commit/92d4f50ab9217a7d00c16075d8e72481685b0b00))
* **deps:** bump indirect dependencies ([413ceb3](https://github.com/cysp/terraform-provider-contentful/commit/413ceb3984d776b87bc1caefd84b9fe364979805))
* **deps:** bump indirect dependencies ([8775135](https://github.com/cysp/terraform-provider-contentful/commit/877513561adce7a2cf31df3a7dd2b103c98ea786))
* **deps:** bump indirect dependencies ([9946345](https://github.com/cysp/terraform-provider-contentful/commit/9946345eb8fce7680a6a4c99421bc518d9ce516d))
* **deps:** bump indirect dependencies ([cdf94bd](https://github.com/cysp/terraform-provider-contentful/commit/cdf94bd9c71fe1b8ceb6cc35a40e281407006100))
* **deps:** bump peter-evans/create-pull-request from 8.1.3 to 8.1.4 ([fd18133](https://github.com/cysp/terraform-provider-contentful/commit/fd18133598d15a08092a3f14c3a4660eac864889))
* **deps:** bump pullfrog/pullfrog from 0.1.171 to 0.1.187 ([78b9369](https://github.com/cysp/terraform-provider-contentful/commit/78b93698d10ef3dac9e9d308e512ec7228ecfab7))
* **deps:** bump pullfrog/pullfrog from 0.1.187 to 0.1.191 ([e74de4f](https://github.com/cysp/terraform-provider-contentful/commit/e74de4ff86f3309f5860819ccc99ea2e9ad52ff5))
* **deps:** bump pullfrog/pullfrog from 0.1.191 to 0.1.192 ([382ae3d](https://github.com/cysp/terraform-provider-contentful/commit/382ae3d2dc2e30e21576d0d901dabb1d9f24df13))

## [0.4.0](https://github.com/cysp/terraform-provider-contentful/compare/v0.3.4...v0.4.0) (2026-12-13)


### ⚠ BREAKING CHANGES

Keep refresh enabled when upgrading to v0.4.0 so Terraform reads existing editor tabs and JSON values from Contentful. If your workflow skips refresh, review and apply a refresh-only plan with v0.4.0 first.

* **Editor tabs** — `contentful_editor_interface` now manages entry editor tabs through the `editors` list. Even with unchanged configuration, Terraform can plan to remove existing custom tabs. Applying that plan restores Contentful’s defaults.

  To keep existing tabs after upgrade or import, configure `editors` to match their order, settings and disabled flags. For tabs managed outside Terraform, add `ignore_changes = [editors]` to the resource’s `lifecycle` block. If you use a [legacy editor override](https://github.com/cysp/terraform-provider-contentful/blob/56dc4a89e5e527b9fb2d3b674dce77b928217116/docs/resources/editor_interface.md#legacy-editor-overrides), review the converted tabs before applying.

  After downgrading to v0.3.4, any Editor Interface update can remove custom tabs.

* **Layout groups** — When refreshing Editor Interface layout groups, the provider now distinguishes omitted `items` (`null`) from an explicitly empty list (`[]`). Previously, both appeared as `[]`.

  If `ignore_changes` retains a null list, Terraform can plan an update but `terraform apply` fails before writing the interface. Remove the affected layout path from `ignore_changes`, [configure the intended items](https://github.com/cysp/terraform-provider-contentful/blob/56dc4a89e5e527b9fb2d3b674dce77b928217116/docs/resources/editor_interface.md#layout-groups) and review the tabs before applying.

  If you ignore `editor_layout`, apply Content Type field changes first. Then plan Editor Interface changes with refresh enabled.

* **Unicode in JSON strings** — The provider now preserves the original Unicode spelling of JSON keys and string values. After refresh, you may see JSON escapes that keep keys such as `"é"` and `"e\u0301"` distinct.

  Review modules and outputs that decode or compare [JSON strings](https://github.com/cysp/terraform-provider-contentful/blob/56dc4a89e5e527b9fb2d3b674dce77b928217116/docs/index.md#unicode-in-json-strings), including Entry field values and Extension parameters. `jsondecode` can normalize text or fail during planning even when no resource changes are needed. Pass the JSON string through unchanged when exact keys or text matter.

### Features

* **provider:** manage entry editor tabs in contentful_editor_interface ([b15f485](https://github.com/cysp/terraform-provider-contentful/commit/b15f4850fda064d962c6dcb940d3a41cfad291a5))
* **provider:** read legacy Editor Interface overrides as editor tabs ([7202b80](https://github.com/cysp/terraform-provider-contentful/commit/7202b802e85febfc9f683347a2acfed450e9abee))


### Bug fixes

* **provider:** explain when Entry and Content Type draft recovery stops ([fe1ad36](https://github.com/cysp/terraform-provider-contentful/commit/fe1ad3689ba0e523c6ca7e4d1b5778a7171d2230))
* **provider:** locate nested Editor Interface layout warnings ([03ade2d](https://github.com/cysp/terraform-provider-contentful/commit/03ade2d109c8d884379068e4b5b6f8c3d686e58a))
* **provider:** preserve distinct Unicode keys and text in JSON strings ([d8e6686](https://github.com/cysp/terraform-provider-contentful/commit/d8e6686578a89409f520f1c615ea033b8f80ab94))
* **provider:** preserve omitted Editor Interface layout group items ([54e1e04](https://github.com/cysp/terraform-provider-contentful/commit/54e1e04acb43eeff653a02d43f8ce027946d602a))


### Documentation

* **agents:** focus provider documentation on practitioner decisions ([8752b93](https://github.com/cysp/terraform-provider-contentful/commit/8752b93140380a2e418a9dbdcb382c28fc650330))
* **agents:** prefer Terraform refresh and review related writes across upgrades ([fb77575](https://github.com/cysp/terraform-provider-contentful/commit/fb7757559d09e7e8ef5cbc1d1dfe720f35ac0b64))
* **provider:** clarify alias requirements and App Event Function links ([56dc4a8](https://github.com/cysp/terraform-provider-contentful/commit/56dc4a89e5e527b9fb2d3b674dce77b928217116))
* **provider:** clarify Editor Interface tab configuration and upgrades ([0b02543](https://github.com/cysp/terraform-provider-contentful/commit/0b02543549b5d6c933e3dda6dc6bcaa64bd8217e))
* **provider:** distinguish ignored changes from credential retention ([df4b2d7](https://github.com/cysp/terraform-provider-contentful/commit/df4b2d7fd573eda7442fc4a9682fa97c41385f9a))
* **provider:** explain Editor Interface layout upgrades ([7e426fe](https://github.com/cysp/terraform-provider-contentful/commit/7e426fee4666a79cfb2c4d32928ac59645104707))


### Tests

* **provider:** check editor tab validation severity and attribute paths ([722cdea](https://github.com/cysp/terraform-provider-contentful/commit/722cdeaabd49dcbf247c699c9eb4f4703d03b548))
* **provider:** distinguish Editor Interface create and update conflict guidance ([4353a34](https://github.com/cysp/terraform-provider-contentful/commit/4353a34baa625136484497fc17098ad8a5d7cf68))
* **provider:** verify Editor Interface layout repairs retain tabs with ignore_changes ([2f16297](https://github.com/cysp/terraform-provider-contentful/commit/2f16297c6fa37fdfa2399b9baf732b0a658e6230))
* **provider:** verify Editor Interface refresh replaces imported legacy tabs ([d1725dd](https://github.com/cysp/terraform-provider-contentful/commit/d1725dda11568eaa5c67722071f91e19457b8a56))


### Refactoring

* **provider:** distinguish configured collections from planned values ([4e63856](https://github.com/cysp/terraform-provider-contentful/commit/4e638561c3548bd4a9666a9f78a2b15f6cdf247e))
* **provider:** share Editor Interface response list projection ([e0e5662](https://github.com/cysp/terraform-provider-contentful/commit/e0e5662bd1c089efea9da7eb6f84f26a26fec539))
* **provider:** share Editor Interface settings and list conversion ([e530eb3](https://github.com/cysp/terraform-provider-contentful/commit/e530eb3adaa714113be4cfd48f55607554d0ec25))
* **provider:** share the field model across editor layout depths ([4d6233e](https://github.com/cysp/terraform-provider-contentful/commit/4d6233e3648fa660ebf6ea897ce3511403c3eaf9))
* **provider:** share the versioned editor interface write ([fad2db6](https://github.com/cysp/terraform-provider-contentful/commit/fad2db6313bfb904dfca98b94733b747150d86c6))


### Maintenance

* **deps:** bump indirect dependencies ([177c28c](https://github.com/cysp/terraform-provider-contentful/commit/177c28c068e50362b7913a884a1a3b3cf9a4ea92))
* **deps:** bump pullfrog/pullfrog from 0.1.167 to 0.1.171 ([9b54a0b](https://github.com/cysp/terraform-provider-contentful/commit/9b54a0b8581b77e286af0b82823f6f058253e8ab))

## [0.3.4](https://github.com/cysp/terraform-provider-contentful/compare/v0.3.3...v0.3.4) (2026-12-11)


### Bug fixes

* **deps:** update Go and x/net for HTTP and JSON security fixes ([90075ea](https://github.com/cysp/terraform-provider-contentful/commit/90075ea636c6f507c9982fb25d4aeb0e63849782))


### Continuous integration

* **deps:** update govulncheck and support on-demand scans ([051cf56](https://github.com/cysp/terraform-provider-contentful/commit/051cf56d7d10252349412c400ae7136db2fb0c0e))
* **pullfrog:** pin workflow actions to commit SHAs ([c11e4ed](https://github.com/cysp/terraform-provider-contentful/commit/c11e4edfdd4f05a8fe3bbd71ac687918cbf69ec1))


### Maintenance

* add Pullfrog workflow file ([ad3c73f](https://github.com/cysp/terraform-provider-contentful/commit/ad3c73f17909f11a768c9721cf339a5ebd034024))
* **deps:** bump actions/checkout from 6.1.0 to 7.0.1 ([d667870](https://github.com/cysp/terraform-provider-contentful/commit/d667870695384a64f4df9e51f9df6009a8e3bbf9))
* **deps:** bump crazy-max/ghaction-import-gpg from 7.0.0 to 7.1.0 ([373e211](https://github.com/cysp/terraform-provider-contentful/commit/373e211be67f82af7144d202487b55d3693e237f))
* **deps:** bump github.com/golang-jwt/jwt/v5 from 5.3.1 to 5.4.0 ([07ce1e7](https://github.com/cysp/terraform-provider-contentful/commit/07ce1e780b0ea78f60d2b13a625c4c22b63ec952))
* **deps:** bump github.com/ogen-go/ogen from 1.26.0 to 1.27.0 ([0b7b028](https://github.com/cysp/terraform-provider-contentful/commit/0b7b028ed103ce8d0be7f76b01e836a4d9e48e95))
* **deps:** bump indirect dependencies ([0a786d8](https://github.com/cysp/terraform-provider-contentful/commit/0a786d8affb760f6387569df1eeb9ef2d3563702))
* **deps:** bump indirect dependencies ([0cf4e25](https://github.com/cysp/terraform-provider-contentful/commit/0cf4e25d1a16aaeba0d8b87a9e5712fb215fbd85))
* **deps:** bump indirect dependencies ([b06a9a9](https://github.com/cysp/terraform-provider-contentful/commit/b06a9a9008bc1b713281335828efafa0b2c472aa))
* **deps:** bump pullfrog/pullfrog from 0.1.166 to 0.1.167 ([3facab8](https://github.com/cysp/terraform-provider-contentful/commit/3facab8b0f17131d23a3477fefc3bb7123e8e409))
* **lint:** update golangci-lint to 2.16.0 ([614217d](https://github.com/cysp/terraform-provider-contentful/commit/614217d2767e3d85125487d941dfacfb57e77d64))
* **release:** update GoReleaser to 2.20.6 ([cba4bac](https://github.com/cysp/terraform-provider-contentful/commit/cba4bace26e75570d92c75c2169e5647ae89bd3c))

## [0.3.3](https://github.com/cysp/terraform-provider-contentful/compare/v0.3.2...v0.3.3) (2026-12-03)


### Features

* **provider:** allow configuration without a management access token ([c2c37a1](https://github.com/cysp/terraform-provider-contentful/commit/c2c37a12c3ff15153ee19c3a53fd3882fd2f398e))


### Documentation

* **provider:** show how to authenticate as an installed app ([7171e5b](https://github.com/cysp/terraform-provider-contentful/commit/7171e5b100c3d08fbf50819d0acb7ea25acb539b))


### Maintenance

* **deps:** bump github.com/ogen-go/ogen from 1.25.0 to 1.26.0 ([ea0cb62](https://github.com/cysp/terraform-provider-contentful/commit/ea0cb62236ac9f6c666616c39a7a0d006663c954))
* **deps:** bump indirect dependencies ([a21d17b](https://github.com/cysp/terraform-provider-contentful/commit/a21d17b3ee3468eaa50ac1e4a80921cbfe2f0904))

## [0.3.2](https://github.com/cysp/terraform-provider-contentful/compare/v0.3.1...v0.3.2) (2026-12-02)


### Bug fixes

* **provider:** check for timeout-only updates before validating CMA writes ([983cefa](https://github.com/cysp/terraform-provider-contentful/commit/983cefa8eada2a1999fdd92855aad8443ce35fc8))
* **provider:** keep timeout-only team space membership updates local ([08dbd57](https://github.com/cysp/terraform-provider-contentful/commit/08dbd574c1f5cc74bf5c7f0f98d0459411000439))
* **provider:** persist versioned resource timeout edits locally ([a52617f](https://github.com/cysp/terraform-provider-contentful/commit/a52617fac7733a84a3cc36d35c0ce00f499b9bc1))
* **provider:** preserve external app and preview edits on timeout updates ([8eca2a9](https://github.com/cysp/terraform-provider-contentful/commit/8eca2a9dc01b2099a88fc30e8aba3a28ee29550b))


### Documentation

* **provider:** clarify when app updates validate request models ([94f0e57](https://github.com/cysp/terraform-provider-contentful/commit/94f0e57bcedadff3152d1f4a0400ebd5c6bc2dbf))
* **provider:** scope timeout validation order to participating resources ([5f542f4](https://github.com/cysp/terraform-provider-contentful/commit/5f542f4507abc918a4513ed94c9c7550f0134e93))


### Continuous integration

* cancel superseded PR jobs while live acceptance finishes ([2cdda24](https://github.com/cysp/terraform-provider-contentful/commit/2cdda24a94fa2e71ddd7343ee7cc32259a320838))


### Tests

* **provider:** apply the planned Taxonomy label edits ([411c6eb](https://github.com/cysp/terraform-provider-contentful/commit/411c6eb743641e9600185da7c44924b3f5325ff4))
* **provider:** consolidate Entry pagination coverage ([ce3a92a](https://github.com/cysp/terraform-provider-contentful/commit/ce3a92aedba2cb3d2f627e772ee31c1197189b53))
* **provider:** exercise Entry upgrades from v0.0.62 state ([ca88a01](https://github.com/cysp/terraform-provider-contentful/commit/ca88a01f0306bcd813984bfea995866947bf5932))
* **provider:** reproduce timeout-only team space membership writes ([c2da15e](https://github.com/cysp/terraform-provider-contentful/commit/c2da15e81152c8fe227d3df72cfc7b70220c76d1))
* **provider:** skip mock-only cases in live acceptance runs ([392c31a](https://github.com/cysp/terraform-provider-contentful/commit/392c31ac3eb668a06c93ee0d218622aee89b3cf2))
* **provider:** verify Taxonomy Update at the protocol boundary ([c685971](https://github.com/cysp/terraform-provider-contentful/commit/c685971d4b0076f9bf13ef49a912d6c77aa10e00))
* **provider:** verify timeout updates retain every identity attribute ([69d1941](https://github.com/cysp/terraform-provider-contentful/commit/69d1941a5ee57fc11ce1527983447aa55057de12))


### Refactoring

* **provider:** encode managed resource read state once ([94a9896](https://github.com/cysp/terraform-provider-contentful/commit/94a989685447d58fa48c439c9092b0f887eacb26))


### Maintenance

* **deps:** bump indirect dependencies ([0287cee](https://github.com/cysp/terraform-provider-contentful/commit/0287cee7b8c750b21e7870029f53c186619ab583))
* **deps:** bump indirect dependencies ([727bfc3](https://github.com/cysp/terraform-provider-contentful/commit/727bfc3a6262b5b87f79f6c349fab626ea7796ee))

## [0.3.1](https://github.com/cysp/terraform-provider-contentful/compare/v0.3.0...v0.3.1) (2026-11-29)


### Features

* **contentful-management-go:** issue app access tokens ([8f5f587](https://github.com/cysp/terraform-provider-contentful/commit/8f5f5875fb212842e4382b239dbfa87d1e9c37ca))
* **provider:** exchange signed JWTs with contentful_app_access_token ([8c026aa](https://github.com/cysp/terraform-provider-contentful/commit/8c026aa5c9e679b30cc8331129c3780d28c6b59a))
* **provider:** sign JWTs with contentful_app_jwt ([d40ad18](https://github.com/cysp/terraform-provider-contentful/commit/d40ad18ec1f3d6cf9152b2e348bdccf95e542401))


### Bug fixes

* **contentful-management-go:** allow alias creation without X-Contentful-Version ([7db1ab8](https://github.com/cysp/terraform-provider-contentful/commit/7db1ab8138989236e3f7aa079012a06b177c96cc))
* **contentful-management-go:** model sys.aliases on Environment responses ([b491a9e](https://github.com/cysp/terraform-provider-contentful/commit/b491a9e6fd52abcabdae68a7c738e8ef30725f47))
* **contentful-management-go:** protect alias targets from deletion in the CMA test server ([7a61174](https://github.com/cysp/terraform-provider-contentful/commit/7a61174771c1b78d1007c14acedc9d408dcdc323))
* **contentful-management-go:** recognize Spaces with a master alias in the CMA test server ([72f8e69](https://github.com/cysp/terraform-provider-contentful/commit/72f8e69b1dc5982a4c79eaf710b3d777154a38cd))
* **contentful-management-go:** reject Environment and alias ID collisions in the CMA test server ([5bbd251](https://github.com/cysp/terraform-provider-contentful/commit/5bbd25119bfdbcf890754aef14e91e68c755c2d5))
* **contentful-management-go:** require Space opt-in for custom aliases in the CMA test server ([66517ad](https://github.com/cysp/terraform-provider-contentful/commit/66517adab21d4dfcf40c2a29202f3a1df97802c2))
* **contentful-management-go:** return the addressed Environment ID in CMA test server child responses ([5b81e79](https://github.com/cysp/terraform-provider-contentful/commit/5b81e791e93b7bfa739678a78d963c8579e382ab))
* **provider:** prevent alias creation from retargeting an existing alias ([dc1a8a9](https://github.com/cysp/terraform-provider-contentful/commit/dc1a8a9736e448a9ed15c9df6d206eb1fe09ee8f))


### Documentation

* **agents:** add a skill to assess provider upgrade impact ([da0ee7f](https://github.com/cysp/terraform-provider-contentful/commit/da0ee7f0e9b7c95767d1c4c3e43cad73c49b333a))
* **agents:** add a skill to review implementation PRs ([9b99724](https://github.com/cysp/terraform-provider-contentful/commit/9b997246e552f6838ac3d3c891dd1707a54f209f))
* **agents:** ground review prompts in observable behavior ([eb019f1](https://github.com/cysp/terraform-provider-contentful/commit/eb019f126a670ed3c97d181e8b757c9416a8198b))
* **contentful-management-go:** record alias identities for entries and content types ([5e0ead7](https://github.com/cysp/terraform-provider-contentful/commit/5e0ead79132ffbd958caf8bf95a2771656e03790))
* **provider:** link App Key registration to the key generation example ([4fd5078](https://github.com/cysp/terraform-provider-contentful/commit/4fd507841992fb1dd3210763459588c5a83a4596))
* **release:** add a skill to assess provider release readiness ([2bd50d0](https://github.com/cysp/terraform-provider-contentful/commit/2bd50d0321e21d406484c3202f0095af5c6050e0))


### Tests

* **provider:** centralize empty CMA server setup ([ab4eb99](https://github.com/cysp/terraform-provider-contentful/commit/ab4eb991443149ec2ef9277b80a561cb20a7b790))
* **provider:** serialize live-capable acceptance test setup ([2bc24c2](https://github.com/cysp/terraform-provider-contentful/commit/2bc24c2770d8589393e6241913e9ba5530434fc0))
* **provider:** skip unused setup when acceptance tests are disabled ([6f5fb32](https://github.com/cysp/terraform-provider-contentful/commit/6f5fb321894a4ee66807dd8e3d8ecd16e2b9ea4c))


### Maintenance

* **deps:** bump indirect dependencies ([8583221](https://github.com/cysp/terraform-provider-contentful/commit/8583221e415500a500656881da6a4a9abd783194))

## [0.3.0](https://github.com/cysp/terraform-provider-contentful/compare/v0.2.1...v0.3.0) (2026-11-28)


### ⚠ BREAKING CHANGES

* **provider:** omitting headers on a Webhook now removes them unless a lifecycle rule retains the collection. Declare the headers to manage or delegate them before upgrading.
* **provider:** Omitting contentful_app_definition.src now plans to remove an existing frontend URL, including after import. Before upgrading, configure the current URL or add lifecycle.ignore_changes = [src] to delegate it. To remove the frontend entirely, omit src and set locations = [].

### Features

* **provider:** allow clearing the App Definition frontend URL ([345377b](https://github.com/cysp/terraform-provider-contentful/commit/345377b3f3a08868a206bdc263eedee0a55c8d2a))
* **provider:** preserve delegated Basic passwords on Webhook updates ([248de7b](https://github.com/cysp/terraform-provider-contentful/commit/248de7b764c5acbbd52796b5b74bdbf6d861344e))
* **provider:** support write-only App and Webhook Signing Secret values ([3e72163](https://github.com/cysp/terraform-provider-contentful/commit/3e72163f6805f8a0480d294bca94554494be36dc))
* **provider:** support write-only Webhook Basic authentication passwords ([676b1f6](https://github.com/cysp/terraform-provider-contentful/commit/676b1f63c2d379f75e7921fdf499eb091e8dc383))
* **provider:** support write-only Webhook secret headers ([9549578](https://github.com/cysp/terraform-provider-contentful/commit/954957874b7ae5a66afea5a907a9255646b53e7f))


### Bug fixes

* **contentful-management-go:** distinguish Webhook POST and PUT headers ([31c242c](https://github.com/cysp/terraform-provider-contentful/commit/31c242c91d45fd2b407ec09e9522fbacbda13bc5))
* **contentful-management-go:** match CMA’s Webhook Basic credential limits ([bf7f71a](https://github.com/cysp/terraform-provider-contentful/commit/bf7f71a582f8baf02879dad2dba853f779496708))
* **contentful-management-go:** preserve Webhook creation timestamps ([164284c](https://github.com/cysp/terraform-provider-contentful/commit/164284ce64ef6ca49eb08408857b91e629b7672e))
* **contentful-management-go:** retain omitted Webhook credentials ([a88a339](https://github.com/cysp/terraform-provider-contentful/commit/a88a339bdf1135c6c4fd0dbdfa545fb4ab859ea3))
* **provider:** check the space before adopting a created Webhook ([8e67086](https://github.com/cysp/terraform-provider-contentful/commit/8e670866936f88cc60cb06ade57af83817f97f9b))
* **provider:** drop stale Webhook credentials on refresh ([1c26efd](https://github.com/cysp/terraform-provider-contentful/commit/1c26efd9ea766166c03c1b713ad6d1bf6152a39a))
* **provider:** forget prior credentials after same-ID Webhook recreation ([26503ac](https://github.com/cysp/terraform-provider-contentful/commit/26503acc405329e42e7b42f7c21fa34cd3a2ce17))
* **provider:** honor Webhook header ownership when the receiver changes ([2b3ec3c](https://github.com/cysp/terraform-provider-contentful/commit/2b3ec3c2e6044e301c76cf0f7bf2e0ea92ada509))
* **provider:** keep credentials out of Webhook diagnostics ([f29d0c9](https://github.com/cysp/terraform-provider-contentful/commit/f29d0c9a16c17c7edbe8c3878047f9c619878aed))
* **provider:** reject Webhook header flag changes only on in-place writes ([a35a9ca](https://github.com/cysp/terraform-provider-contentful/commit/a35a9cab32115b6716bfcc02b659d7833fe53b14))
* **provider:** retain the Webhook target’s checkpoint after contradictory PUTs ([7a239da](https://github.com/cysp/terraform-provider-contentful/commit/7a239da79d33e5dfdbe6d2134388a4a28bc8566a))
* **provider:** validate Webhook credentials against the effective plan ([5843891](https://github.com/cysp/terraform-provider-contentful/commit/584389103d98373f666c05a3534ad4de4b21e6f7))
* **provider:** verify the App Signing Secret suffix before acknowledgement ([7a12ecb](https://github.com/cysp/terraform-provider-contentful/commit/7a12ecb06c53ede341adb1f4c5be1f81f65d186e))


### Tests

* **provider:** cover App Definition source ownership across upgrade ([5bc5935](https://github.com/cysp/terraform-provider-contentful/commit/5bc5935f105f35bdc0e37a0ab176e65afeb278f1))


### Refactoring

* **provider:** bind write-only verifiers to individual credentials ([7cedfb8](https://github.com/cysp/terraform-provider-contentful/commit/7cedfb889272d6d49f6b2d7f49d0815307fc654d))


### Maintenance

* **deps:** bump indirect dependencies ([ae88c5e](https://github.com/cysp/terraform-provider-contentful/commit/ae88c5ee78db0146fdc9436073356a458f155f6f))
* **deps:** bump indirect dependencies ([488285a](https://github.com/cysp/terraform-provider-contentful/commit/488285a8d38cd6faa1a5ad35fc1a0ed92ba442e3))
* **deps:** bump indirect dependencies ([0637da0](https://github.com/cysp/terraform-provider-contentful/commit/0637da03bdee9ee4b9f501841cfad5b9e55a66ab))
* **deps:** bump indirect dependencies ([7aaca16](https://github.com/cysp/terraform-provider-contentful/commit/7aaca169175c2e3fd3e1a491c124742edbd5f39c))
* **deps:** bump indirect dependencies ([9ed9de6](https://github.com/cysp/terraform-provider-contentful/commit/9ed9de62a2e1d0785e2f31a85f1452b78020faf1))

## [0.2.1](https://github.com/cysp/terraform-provider-contentful/compare/v0.2.0...v0.2.1) (2026-11-23)


### Bug fixes

* **provider:** avoid replaying secrets for omitted webhook header keys ([2bc952a](https://github.com/cysp/terraform-provider-contentful/commit/2bc952a13aec87357e02da8d92d3c26948d64d9d))


### Documentation

* **provider:** clarify how to clear all webhook headers ([9dbe621](https://github.com/cysp/terraform-provider-contentful/commit/9dbe621f94fbe68f401d2f472eb4e6de154293fc))


### Maintenance

* **deps:** bump indirect dependencies ([88af99d](https://github.com/cysp/terraform-provider-contentful/commit/88af99dd81b7816033793c260fb5fe65c15c5066))
* **release:** bump patch for compatible pre-1.0 features ([5af08fc](https://github.com/cysp/terraform-provider-contentful/commit/5af08fcdde277453b7ca2247025026968fa77c97))

## [0.2.0](https://github.com/cysp/terraform-provider-contentful/compare/v0.1.0...v0.2.0) (2026-11-22)


### ⚠ BREAKING CHANGES

* **provider:** `contentful_app_installation.parameters` now takes a map. Use each parameter ID as a key and apply `jsonencode` to each value. Existing configurations that encode all parameters as one JSON string must be updated. Module outputs that return `parameters` directly now return a map of JSON-encoded strings, even when the installation has no planned changes. Saved null values and JSON objects with NFC-normalized parameter IDs upgrade in place. See the [App Installation upgrade guide](https://github.com/cysp/terraform-provider-contentful/blob/7f99fd52bd221141265753a746702bd2f1e15ab8/docs/resources/app_installation.md#upgrading-from-the-single-json-string) for nullable inputs, sensitive parameters and state recovery.

### Features

* **provider:** allow omitting values for existing secret webhook headers ([3fab538](https://github.com/cysp/terraform-provider-contentful/commit/3fab53899b80d69966d545eeaf6daa074c262450))
* **provider:** expose the observed webhook version ([25a66eb](https://github.com/cysp/terraform-provider-contentful/commit/25a66eba8a524d89f4896084f69b64d47f051ff5))
* **provider:** model App Installation parameters as a map ([022bb20](https://github.com/cysp/terraform-provider-contentful/commit/022bb20ee0fb000b130fd43c7d13d3c04c1d25cb))


### Bug fixes

* **contentful-management-go:** match webhook definition versioning ([e7b29c2](https://github.com/cysp/terraform-provider-contentful/commit/e7b29c2dd77b3107eddb62cfcab81c41be7059c2))
* **contentful-management-go:** reject missing header values on webhook creation ([05d1bbd](https://github.com/cysp/terraform-provider-contentful/commit/05d1bbdd294b90daab53c660e09adce3e4160029))
* **provider:** clarify unconfirmed app signing secret mutations ([5403e3b](https://github.com/cysp/terraform-provider-contentful/commit/5403e3b6a44e2b1f223e97c1eb2043f22f9f143e))
* **provider:** default app installation Marketplace acknowledgments to an empty set ([dc9ef01](https://github.com/cysp/terraform-provider-contentful/commit/dc9ef019248dcce763730909cb40ad78bc2fc8bf))
* **provider:** persist webhook timeout updates without a PUT ([b2987d1](https://github.com/cysp/terraform-provider-contentful/commit/b2987d19f839dc798cc158a8bcbc3f0f6b86b343))
* **provider:** preserve webhook secrets when the headers map is omitted ([6c47aca](https://github.com/cysp/terraform-provider-contentful/commit/6c47acac96ed7a5e5d3d3eaf51c0b2317f87e106))
* **provider:** reconcile webhook credentials and require a created ID ([6d71e5d](https://github.com/cysp/terraform-provider-contentful/commit/6d71e5d396e2f4b6b28a691e4e301d6a6063db67))
* **provider:** require paired Basic credentials when writing webhooks ([38daaa9](https://github.com/cysp/terraform-provider-contentful/commit/38daaa9a46cfed168105f596937338aba0cf2f14))
* **provider:** retain ignored webhook secret headers on update ([987eb18](https://github.com/cysp/terraform-provider-contentful/commit/987eb18b3b8a7faa75c04adaa4dccca70075b7af))
* **provider:** retain resource identity when refresh finds absence ([a8f0093](https://github.com/cysp/terraform-provider-contentful/commit/a8f00938bd9f12b9afe6e988a6cce3303c9db7f0))
* **provider:** validate app signing secrets before mutation ([2162229](https://github.com/cysp/terraform-provider-contentful/commit/216222932154b14007b3b2c10395a15795b8435a))
* **provider:** validate webhook header values for creation and update ([b4b7bc0](https://github.com/cysp/terraform-provider-contentful/commit/b4b7bc0aacf4d93d95ec494d6db9a1baa61b5b0f))


### Documentation

* **provider:** show per-key plan diffs for App Installation parameters ([7f99fd5](https://github.com/cysp/terraform-provider-contentful/commit/7f99fd52bd221141265753a746702bd2f1e15ab8))


### Tests

* **provider:** cover webhook credential and identity publication ([bd4f7a3](https://github.com/cysp/terraform-provider-contentful/commit/bd4f7a3a692beb6382a65736a8ea9e0d9902d961))
* **provider:** exercise webhook Basic credential pairs at mutation ([3274c6f](https://github.com/cysp/terraform-provider-contentful/commit/3274c6fcb1467d622f6ac7eca64878a0c83dd0f6))
* **provider:** isolate Basic credential checks from webhook header fixtures ([93cbd8c](https://github.com/cysp/terraform-provider-contentful/commit/93cbd8c86c9b549e1fffb037d5060bde90eb58ba))
* **provider:** preserve the webhook password fixture for concurrent callers ([57f68e3](https://github.com/cysp/terraform-provider-contentful/commit/57f68e3cadd83c3e2422d2902458eed1e6aafee9))
* **provider:** refresh webhook state without a version attribute ([d2bbefe](https://github.com/cysp/terraform-provider-contentful/commit/d2bbefe3ea24c21024dd9647714695ec45fd17a1))


### Style

* **provider:** address app signing secret validation lint ([7e2df34](https://github.com/cysp/terraform-provider-contentful/commit/7e2df3405e4e321a3be0d5f3697b2bd589f4d13a))
* **provider:** format webhook credential test assertions ([5c7467e](https://github.com/cysp/terraform-provider-contentful/commit/5c7467e42c2eb6db594bcf8d5b5cade597b659e9))


### Maintenance

* **deps:** bump actions/setup-go from 7.0.0 to 7.1.0 ([fbf1d33](https://github.com/cysp/terraform-provider-contentful/commit/fbf1d330cff398a7ffdd9762140e553c9207e9b0))
* **deps:** bump indirect dependencies ([bed1de7](https://github.com/cysp/terraform-provider-contentful/commit/bed1de7987eda865e563e0359f1ec6fb28bd0466))
* **deps:** bump indirect dependencies ([6c57bbb](https://github.com/cysp/terraform-provider-contentful/commit/6c57bbb44fbc191745a933dc06f8bf2c84d66b76))
* **deps:** bump indirect dependencies ([51e225b](https://github.com/cysp/terraform-provider-contentful/commit/51e225b42e1bd483a678a28d03e4185dfa882723))
* **deps:** bump indirect dependencies ([3ab13af](https://github.com/cysp/terraform-provider-contentful/commit/3ab13afa6f6e91276fa1a55b7d35c1846c8f7a99))

## [0.1.0](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.74...v0.1.0) (2026-11-19)


### Bug fixes

* **provider:** preserve typed descriptor contracts ([7e10e6f](https://github.com/cysp/terraform-provider-contentful/commit/7e10e6f1a6db4060c07ad9b79f620241a7edeac3))


### Documentation

* **agents:** clarify design decisions and verification workflows ([6d571c7](https://github.com/cysp/terraform-provider-contentful/commit/6d571c70c24aca066fb37cb7358fc69f3a2463a0))
* **agents:** distinguish prose from generation inputs in validation ([fff2062](https://github.com/cysp/terraform-provider-contentful/commit/fff2062a636755e7066f90ba9a176d823bffd560))
* **provider:** consolidate design contracts and contributor guidance ([1789f2f](https://github.com/cysp/terraform-provider-contentful/commit/1789f2f5f747ac0ba910832620f294135e3dd01c))
* **provider:** streamline Registry guidance and connect examples ([38a4a72](https://github.com/cysp/terraform-provider-contentful/commit/38a4a72276f37c99c1264b371280c320d2830de3))


### Continuous integration

* **test:** cover terraform 1.16 and 1.17 ([ac51609](https://github.com/cysp/terraform-provider-contentful/commit/ac51609b6c8194aa8ac0b73aa95c7a5481ee6b76))


### Tests

* **provider:** preserve Role model boundary contracts ([2998ea3](https://github.com/cysp/terraform-provider-contentful/commit/2998ea37e34330ea9affbef4e2ae8bc548832da7))


### Refactoring

* **provider:** simplify Role permissions models ([b5e9293](https://github.com/cysp/terraform-provider-contentful/commit/b5e929332ba53c68acc3baa9045c6df50f31ef2f))
* **provider:** simplify Role policy models ([a310457](https://github.com/cysp/terraform-provider-contentful/commit/a310457c07c65c9b9c6ecd0c657223ff2312f6d7))


### Maintenance

* **deps:** bump github.com/ogen-go/ogen from 1.24.0 to 1.25.0 ([7d571bd](https://github.com/cysp/terraform-provider-contentful/commit/7d571bde3b83af5f984979a34dde1b2bc416f3e9))
* **deps:** bump indirect dependencies ([e493b32](https://github.com/cysp/terraform-provider-contentful/commit/e493b323927ef6cf653d0645750e61079fcd361a))
* **deps:** bump indirect dependencies ([955dce3](https://github.com/cysp/terraform-provider-contentful/commit/955dce36ec532f51d233ddf05b1f4b478f0d2259))
* **release:** bump minor for pre-1.0 features and breaking changes ([3b6567a](https://github.com/cysp/terraform-provider-contentful/commit/3b6567a37c2ca57d297427eb4f6097315244fe6f))

## [0.0.74](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.73...v0.0.74) (2026-11-16)

### Compatibility and recovery

No configuration, resource schema, or state-format migration is introduced. This
release changes recovery after successful API responses that contradict the
requested resource identity or Entry content type:

* Mutation recovery keeps the addressed target. If a response identifies another
  object, the provider clears the saved version; further versioned updates require
  a successful refresh confirming the target. Entry publication and Content Type
  activation stop, and refresh alone does not authorize them again.
* Entry recovery retains the returned `content_type_id`. After a contradictory
  response, retrying with `-refresh=false` can plan replacement. Inspect Contentful
  and review a refreshed plan before applying.
* App Signing Secret responses identifying another endpoint do not acknowledge
  the new secret. Any prior secret state remains, although the remote write may
  have succeeded; check the secret in Contentful before applying again.

Upgrading does not repair incorrect identities or version data already saved by
an older provider. If recovering from a previously failed apply, inspect the
intended Contentful object and review a normal refreshed plan before proceeding.


### Bug fixes

* **provider:** preserve mutation targets and version authority ([6ac47f4](https://github.com/cysp/terraform-provider-contentful/commit/6ac47f4a5fbcb2a330bf71d1966bd2d7cb2da764))
* **provider:** preserve returned entry content type ([324e310](https://github.com/cysp/terraform-provider-contentful/commit/324e31073c41240ede0a35acb204c9547d41b1fb))
* **provider:** retain supplied app key identity during recovery ([417d982](https://github.com/cysp/terraform-provider-contentful/commit/417d982009184ef5780977b993e389d573015926))
* **provider:** validate taxonomy identity before recovery deletion ([5b024b0](https://github.com/cysp/terraform-provider-contentful/commit/5b024b0a19e9344613678d1e562c64228be476a3))


### Tests

* **provider:** cover identity failures with pending lifecycle authority ([68150fe](https://github.com/cysp/terraform-provider-contentful/commit/68150fe0ac2a0514d0a757a07bcba38ffafc74a8))
* **provider:** migrate recovery lifecycles to the test framework ([21c7737](https://github.com/cysp/terraform-provider-contentful/commit/21c7737d6778b1c024a48c250196eafd2d9f6a9b))
* **provider:** simplify mutation protocol fixtures and oracles ([8d7d6c7](https://github.com/cysp/terraform-provider-contentful/commit/8d7d6c7c8b1f52d8afbdd8d0a7ea24b36cb037c7))


### Refactoring

* **provider:** centralize mutation response publication ([8172085](https://github.com/cysp/terraform-provider-contentful/commit/8172085e007ecb9d1c6b3bd5f9949e4418ddf785))
* **provider:** simplify reconciliation candidate models ([86c5a8b](https://github.com/cysp/terraform-provider-contentful/commit/86c5a8bd083a76faaefba2f48b80351ef8b46fce))

## [0.0.73](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.72...v0.0.73) (2026-11-15)


### Features

* **provider:** validate App Action legacy parameter definitions ([e24b83c](https://github.com/cysp/terraform-provider-contentful/commit/e24b83c3a83a0b0677481ed4902138357a26802a))
* **provider:** validate App Definition locations and parameter definitions ([3af8cfb](https://github.com/cysp/terraform-provider-contentful/commit/3af8cfb656d1e5119f790de7d9fd315fa2d0e09e))
* **provider:** validate Content Type field IDs and JSON object shapes ([3dfe16c](https://github.com/cysp/terraform-provider-contentful/commit/3dfe16c9f05721ef6953801c7d0e6af63c335127))
* **provider:** validate Editor Interface settings and layout relationships ([0a374b0](https://github.com/cysp/terraform-provider-contentful/commit/0a374b0438c8ea7da28503c6722807095246b889))
* **provider:** validate Extension field types and parameter definitions ([ddece6b](https://github.com/cysp/terraform-provider-contentful/commit/ddece6b163e1bcc970310679405688118d0b5129))
* **provider:** validate Webhook transformation methods and content types ([9b49139](https://github.com/cysp/terraform-provider-contentful/commit/9b491390c32725ee28880525008844ba68c64630))


### Bug fixes

* **provider:** clarify diagnostic outcomes and coverage wording ([067982d](https://github.com/cysp/terraform-provider-contentful/commit/067982ddae87c3f4e4f4e235395fc9494b186b60))


### Documentation

* **provider:** clarify App Definition authoring examples ([a21e276](https://github.com/cysp/terraform-provider-contentful/commit/a21e27637870b8acd8699941f6f6019396e735cb))
* **provider:** clarify identifiers and standalone schema help ([5380fea](https://github.com/cysp/terraform-provider-contentful/commit/5380fea39504e77fbfa40cdee01e46d3957cece2))
* **provider:** complete standalone schema help cleanup ([bf1a770](https://github.com/cysp/terraform-provider-contentful/commit/bf1a770f1223f8d1911d7cbeb503c2698f6060db))
* **provider:** tighten practitioner schema descriptions ([006042d](https://github.com/cysp/terraform-provider-contentful/commit/006042de270ecd0a333ec16189aabfdb71d99794))


### Continuous integration

* remove redundant step names ([4fdede8](https://github.com/cysp/terraform-provider-contentful/commit/4fdede8d4754fdfbd8e843e98003c2483ab82912))
* share one required gate for merges and releases ([21b7618](https://github.com/cysp/terraform-provider-contentful/commit/21b761886079a0ee784ca8c662a807d2aea5786a))
* **test:** run bounded property and fuzz campaigns ([44c939a](https://github.com/cysp/terraform-provider-contentful/commit/44c939a2a456d7c6c3e5a0845e6a0e08608efda4))


### Tests

* **contentful-management-go:** remove redundant Entry and taxonomy checks ([61cead0](https://github.com/cysp/terraform-provider-contentful/commit/61cead0fabd659f451e8bb3c19cd329d6aa10dd4))
* **provider:** add mutation reconciliation properties ([7bf3e30](https://github.com/cysp/terraform-provider-contentful/commit/7bf3e307eb24be08eb049c128562477bea4c4c8e))
* **provider:** broaden Entry and Content Type properties ([6e55e89](https://github.com/cysp/terraform-provider-contentful/commit/6e55e89e3c094037bc253ca4a586c19120e99b00))
* **provider:** compare opaque JSON semantically in fuzz oracles ([e5eaec3](https://github.com/cysp/terraform-provider-contentful/commit/e5eaec346da6b82e98501658be4c4961f4dc7b21))
* **provider:** construct reconciliation expectations after mutation ([959c766](https://github.com/cysp/terraform-provider-contentful/commit/959c76671f41cce62af49d8b81362e4a3bf6419f))
* **provider:** cover typed value and request state combinations ([d8d3f51](https://github.com/cysp/terraform-provider-contentful/commit/d8d3f51df2c2d68a20f7f17270d3d25554dd7914))
* **provider:** exhaust request union state combinations ([dd71ac9](https://github.com/cysp/terraform-provider-contentful/commit/dd71ac924303e1f0ba63ba4c53b3f8fb6e74cd94))
* **provider:** remove redundant request and lifecycle tests ([d020fb1](https://github.com/cysp/terraform-provider-contentful/commit/d020fb14521552915bce211736db5dfbf920eda1))


### Maintenance

* **deps:** bump indirect dependencies ([8bf80d6](https://github.com/cysp/terraform-provider-contentful/commit/8bf80d6d5f580baf2aec38b12ceea18ca09d1d4d))
* **deps:** bump indirect dependencies ([298a371](https://github.com/cysp/terraform-provider-contentful/commit/298a37111ddf5c4a6fa4bc9633cdc646d2fac5c2))
* **deps:** bump peter-evans/create-pull-request from 8.1.1 to 8.1.2 ([3ad4237](https://github.com/cysp/terraform-provider-contentful/commit/3ad42370a12c9e85237fc8caad9721ebc559b943))
* **deps:** bump peter-evans/create-pull-request from 8.1.2 to 8.1.3 ([1444f32](https://github.com/cysp/terraform-provider-contentful/commit/1444f32ae8efe9b3fe1598dbea97fc5f4b8ded7e))
* **deps:** update Go to 1.27.4 ([fbdf1e5](https://github.com/cysp/terraform-provider-contentful/commit/fbdf1e52f7511b85658887b84f8da23671e3e07e))
* **release:** update GoReleaser to 2.20.2 ([11d36be](https://github.com/cysp/terraform-provider-contentful/commit/11d36be15bb77bca318c467817b941be9c9fd639))

## [0.0.72](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.71...v0.0.72) (2026-11-07)

**Compatibility:** Opaque JSON returned in App Installation and Extension
parameters, Role policy constraints, and Editor Interface settings now follows
Go's `encoding/json` normalization. Malformed Unicode is replaced with the Unicode
replacement character, and object keys that decode to the same name retain the
last value. These cases can produce different state values than v0.0.71. See the
[JSON normalization rules](https://github.com/cysp/terraform-provider-contentful/blob/v0.0.72/docs/design/terraform-value-semantics.md#json-normalization).


### Bug fixes

* **provider:** revoke stale Entry publication authority after a contradictory draft response, including when the response repeats the pending version ([2552df9](https://github.com/cysp/terraform-provider-contentful/commit/2552df927d78a7878ed17ec134c484ea267266ab))
* **provider:** retain collection warnings and stop pagination when response projection fails ([5baea3d](https://github.com/cysp/terraform-provider-contentful/commit/5baea3d570bec15062a15e6b3136750401476255))


### Documentation

* **contentful-management-go:** clarify Role mock version evidence ([0db3a38](https://github.com/cysp/terraform-provider-contentful/commit/0db3a38e254103a0388b29501420158e244c9aee))
* **research:** document settings and access behavior ([b0e5d6a](https://github.com/cysp/terraform-provider-contentful/commit/b0e5d6aca31642c1fbb7652bdc437a6e4ef88467))


### Tests

* **contentful-management-go:** enforce app parent scope in mock handlers ([1207ac4](https://github.com/cysp/terraform-provider-contentful/commit/1207ac432fb571ce7a05a4b5d302d58e8d287742))
* **contentful-management-go:** retain Role descriptions and advance mock versions ([9134bf4](https://github.com/cysp/terraform-provider-contentful/commit/9134bf4a7c4f79b8903ffd6c566d6faba18747d7))
* **contentful-management-go:** consolidate client protocol coverage ([d8d9e6b](https://github.com/cysp/terraform-provider-contentful/commit/d8d9e6b3c11babc24961331cb4b006e9c754abbd))
* **provider:** consolidate HTTP retry coverage ([12aa723](https://github.com/cysp/terraform-provider-contentful/commit/12aa7233a590c5d2aa8cac766abe9b10b11c556b))
* **provider:** consolidate model and discovery coverage ([cd48a58](https://github.com/cysp/terraform-provider-contentful/commit/cd48a5816eda05fd3fce2a06354fe8c4b67d4c26))
* **provider:** cover JSON normalization compatibility boundaries ([f080664](https://github.com/cysp/terraform-provider-contentful/commit/f080664d7066959388bf81358a4fe8f0a91b98ab))
* **provider:** organize lifecycle coverage and shared fixtures ([8530024](https://github.com/cysp/terraform-provider-contentful/commit/85300248bc58bbd44c45855868bb6a79e3a96045))
* **provider:** stop Content Type pagination after projection failure ([9f775d6](https://github.com/cysp/terraform-provider-contentful/commit/9f775d62b81c839d54fbb9cc65ffc938ba7783ab))


### Refactoring

* **contentful-management-go:** remove app key request wrapper ([19cc508](https://github.com/cysp/terraform-provider-contentful/commit/19cc508525e4011be31c9baecef637f516577476))
* **contentful-management-go:** share nested request and response models ([80aa4f4](https://github.com/cysp/terraform-provider-contentful/commit/80aa4f4fdd720b3e2d9c24b3f979f808cddb4f89))
* **provider:** centralize app installation response reconciliation ([d5d5089](https://github.com/cysp/terraform-provider-contentful/commit/d5d50894410f1b4518cc05add52a8f96ca6e865c))
* **provider:** centralize versioned resource state publication ([5a414e3](https://github.com/cysp/terraform-provider-contentful/commit/5a414e30cadfd2e611a0612547e320fc49df6d02))
* **provider:** consolidate opaque JSON normalization ([5f6ef50](https://github.com/cysp/terraform-provider-contentful/commit/5f6ef504c419cd8dabbd1e1d45ac3db808f6e672))
* **provider:** construct typed response models directly ([6465f0a](https://github.com/cysp/terraform-provider-contentful/commit/6465f0a8acee4642184beaac089beeac1013288a))
* **provider:** delegate typed value codecs to framework types ([9c28cdb](https://github.com/cysp/terraform-provider-contentful/commit/9c28cdb5aa84c11bd2518a6e908ac47ce9f247b1))


### Maintenance

* **deps:** bump indirect dependencies ([bd0af43](https://github.com/cysp/terraform-provider-contentful/commit/bd0af434562219e87c9a30a7110df37f503ff876))

## [0.0.71](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.70...v0.0.71) (2026-11-06)

**Compatibility:** The provider now rejects HTTP redirects for mutation requests.
If you use a custom API endpoint or reverse proxy, configure it to handle writes
directly, without redirecting them. Set the provider's `url` to the final API
endpoint where appropriate.


### Features

* **release:** prepare and publish releases with cyspbot-releaser ([06a3460](https://github.com/cysp/terraform-provider-contentful/commit/06a3460ef577a8c29d55a7e6d1c5ca20c1cf6ecc))
* **release:** prepare release PRs on demand ([2af3fe6](https://github.com/cysp/terraform-provider-contentful/commit/2af3fe684ffcfe3235c1176ea10fe464722686b1))


### Bug fixes

* **contentful-management-go:** detach mock response snapshots ([ad5e562](https://github.com/cysp/terraform-provider-contentful/commit/ad5e562eb313a774b11e30e34cd7265411847d78))
* **contentful-management-go:** enforce Extension mock versions ([510c803](https://github.com/cysp/terraform-provider-contentful/commit/510c803175de60e9751b4a13e0e959eb7bf19f1a))
* **contentful-management-go:** export transport client result type ([9040651](https://github.com/cysp/terraform-provider-contentful/commit/9040651393f6392018d5b7141d9afaa30da9e6bd))
* **contentful-management-go:** reject updates to missing mock roles ([3e39942](https://github.com/cysp/terraform-provider-contentful/commit/3e39942887563ef9308e13517afa9a278ad17abe))
* **provider:** enforce planned content type taxonomy in responses ([025cf75](https://github.com/cysp/terraform-provider-contentful/commit/025cf752242143c437e0b8b5271e195769ca359c))
* **provider:** keep personal access token create state known ([2d59b03](https://github.com/cysp/terraform-provider-contentful/commit/2d59b03f634382079abe1b3fb0222fa6021d1211))
* **provider:** reject contradictory managed read identities ([51eb73b](https://github.com/cysp/terraform-provider-contentful/commit/51eb73b32f64baf2c89a9a0e03c22ad7df1920c8))
* **provider:** reject redirects for every mutation ([56d4232](https://github.com/cysp/terraform-provider-contentful/commit/56d42324b4f24ba74b3822e6d1b9af32d9e5b161))
* **provider:** revoke stale content type activation authority ([7ca7032](https://github.com/cysp/terraform-provider-contentful/commit/7ca70327450bcbfb32d293e157557a0cc0bde38f))
* **provider:** validate environment readiness endpoint identity ([3b977d5](https://github.com/cysp/terraform-provider-contentful/commit/3b977d56057705a5f7da10fb3b9e648c7ec4ddbd))


### Documentation

* **agents:** clarify outcome and test evidence requirements ([96bd8e9](https://github.com/cysp/terraform-provider-contentful/commit/96bd8e968550f2614da8012b898614e7d25d97fc))
* **agents:** evaluate designs against required outcomes ([75f2121](https://github.com/cysp/terraform-provider-contentful/commit/75f21216d9d93897a4701687ce12d6e4322f998e))
* **agents:** refine design exceptions and route commit conventions ([384b387](https://github.com/cysp/terraform-provider-contentful/commit/384b3871bba4b3975512afc65c4dddcb6973eb81))
* **agents:** route work to authoritative documentation ([7f79951](https://github.com/cysp/terraform-provider-contentful/commit/7f79951b13d98015147449a6c22bd427ce3e0f30))
* **provider:** align signing secret redirect guidance ([17a8b5d](https://github.com/cysp/terraform-provider-contentful/commit/17a8b5dde8d61bb63fda31ab6edd9345491b2353))
* **provider:** explain direct mutation endpoint requirement ([17fa3ee](https://github.com/cysp/terraform-provider-contentful/commit/17fa3ee7f341244536e2f5d9cf7c9e37dfefcbe8))


### Continuous integration

* **deps:** retire redundant Go dependency submission workflow ([57a5b0e](https://github.com/cysp/terraform-provider-contentful/commit/57a5b0e6b1f01cc1f0b020ff2c07284f73dafca1))
* **release:** orchestrate checks through reusable workflows ([34086e8](https://github.com/cysp/terraform-provider-contentful/commit/34086e8d722befde6522f99ee88fdc8da108e536))


### Tests

* **provider:** construct unknown taxonomy responses structurally ([0da91a0](https://github.com/cysp/terraform-provider-contentful/commit/0da91a0a65572b3984674b925416960cab9820c3))
* **provider:** pass owning contexts through test helpers ([84961b1](https://github.com/cysp/terraform-provider-contentful/commit/84961b1f989fb519748e0bfe6c399991667336bd))
* **provider:** reproduce content type taxonomy activation mismatch ([6ae56e1](https://github.com/cysp/terraform-provider-contentful/commit/6ae56e1439ed1990d8a1b88bb5fb21592a47e4f9))


### Refactoring

* **provider:** share app definition discovery parameter schema ([642b0eb](https://github.com/cysp/terraform-provider-contentful/commit/642b0ebd9fad4e7a34fe31df17875002fb3d8ddf))
* **release:** select explicit Release Please operations ([88c5860](https://github.com/cysp/terraform-provider-contentful/commit/88c58606bbf9943639c5e275b9e96f97cd70e7bf))


### Maintenance

* **deps:** bump indirect dependencies ([affc6e7](https://github.com/cysp/terraform-provider-contentful/commit/affc6e714c745ea995f023c0bd917bb02596a999))
* **deps:** bump indirect dependencies ([a2b8df5](https://github.com/cysp/terraform-provider-contentful/commit/a2b8df5bbf3ffef7746b692a23cccb59f59d599c))

## [0.0.70](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.69...v0.0.70) (2026-10-21)


### Bug fixes

* **deps:** propagate indirect dependency update failures ([5ce7121](https://github.com/cysp/terraform-provider-contentful/commit/5ce71219e714e58c010a03d58f91f48f22e2b0f7))
* **deps:** select indirect requirements from go.mod ([4ced0c4](https://github.com/cysp/terraform-provider-contentful/commit/4ced0c49287524496c38a1a22222b6b9b6201502))
* **deps:** update golang.org/x/net to v0.60.0 ([3dd4bff](https://github.com/cysp/terraform-provider-contentful/commit/3dd4bffa0ed0af6fd862843937cb9a5fec47630c))
* **provider:** avoid App Installation writes for timeout-only changes ([a8aaa6b](https://github.com/cysp/terraform-provider-contentful/commit/a8aaa6b540347b2183a1269ae2f4bcd0573afde7))
* **provider:** preserve App Installation parameters when Contentful redacts them ([ce3e13f](https://github.com/cysp/terraform-provider-contentful/commit/ce3e13fa3058d09b56d7eaa388bbc0becd6d2eff))
* **provider:** retry rate-limited mutations consistently ([194297e](https://github.com/cysp/terraform-provider-contentful/commit/194297ebc273198d5e75d8c2e980e7f08f0fbce7))


### Documentation

* **agents:** clarify test and documentation review criteria ([5599679](https://github.com/cysp/terraform-provider-contentful/commit/55996794f67c9329ba5c6469a92086feb8769c24))
* **agents:** define a reusable change review process ([11d33b2](https://github.com/cysp/terraform-provider-contentful/commit/11d33b202a570d7c0df0d9803c0a56e25f73229e))
* **agents:** focus review investigation and remove duplication ([d4da19b](https://github.com/cysp/terraform-provider-contentful/commit/d4da19bce9ec3805e1931724997556b3bf3e4a52))
* **agents:** sharpen change review decisions ([2bb5ced](https://github.com/cysp/terraform-provider-contentful/commit/2bb5cedea6dd22e764bffcea48e02e9cf4bf8a7c))
* **agents:** simplify the review procedure ([661e51d](https://github.com/cysp/terraform-provider-contentful/commit/661e51d24326bf8bc6702d1b413670e142a0608d))
* define JSON test fixture conventions ([0f35ae2](https://github.com/cysp/terraform-provider-contentful/commit/0f35ae2e301a262f45ece991cb27e5eab70f1c66))
* **provider:** clarify App Installation parameter ownership ([288cea8](https://github.com/cysp/terraform-provider-contentful/commit/288cea8f8d9a05f084b7fa3f536386457a734b83))
* **provider:** define handling of redacted App Installation parameters ([fe897de](https://github.com/cysp/terraform-provider-contentful/commit/fe897de5e37734f0478948a63e3373cad62443a0))
* **provider:** document App Installation Secret parameter behavior ([c5206a4](https://github.com/cysp/terraform-provider-contentful/commit/c5206a47efc391e2614ae3dcf5db463d6ac56057))


### Tests

* **contentful-management-go:** encode JSON fixtures from Go objects ([4901ddd](https://github.com/cysp/terraform-provider-contentful/commit/4901dddd30ca433b2c309c04346c0051d337cd4c))
* **provider:** encode App Action response fixtures with generated models ([6f107dc](https://github.com/cysp/terraform-provider-contentful/commit/6f107dc6bb18c3cf87c730375971ab77c553f92f))
* **provider:** encode JSON fixtures from Go objects ([5cf41b0](https://github.com/cysp/terraform-provider-contentful/commit/5cf41b0938548e023007ed0b3b40e6c9acaee734))
* **provider:** encode Live Preview Variables response fixtures ([b98d939](https://github.com/cysp/terraform-provider-contentful/commit/b98d9398eb6ae50e52ccb0255bd58697816dd9d0))
* **provider:** reject ignored import assertions ([ef7403f](https://github.com/cysp/terraform-provider-contentful/commit/ef7403fe9fd98bafd70e99cae085951abb5aca2e))
* **provider:** replace App Action JSON assembly with literal requests ([7f1eb53](https://github.com/cysp/terraform-provider-contentful/commit/7f1eb53ac2f8daba234968464c266201a863781a))
* **provider:** simplify Live Preview Variables response fixtures ([4e4e84b](https://github.com/cysp/terraform-provider-contentful/commit/4e4e84b3bd586383fee03d3d254ad095c819b84c))


### Maintenance

* **deps:** bump github.com/hashicorp/terraform-json ([52b694a](https://github.com/cysp/terraform-provider-contentful/commit/52b694ab565082b6316010c75b71d2b974268753))
* **deps:** bump goreleaser/goreleaser-action from 7.2.3 to 7.3.0 ([891a866](https://github.com/cysp/terraform-provider-contentful/commit/891a86641bdd6aca9e6509c990a8ce62fe7fa23b))
* **deps:** bump indirect dependencies ([5abba5a](https://github.com/cysp/terraform-provider-contentful/commit/5abba5aaf3a391225dac301fc6e61c757fe08bbe))
* **deps:** bump indirect dependencies ([36bc0ce](https://github.com/cysp/terraform-provider-contentful/commit/36bc0ce6313f4db537cf891c1a1b3ca1e0819de0))
* **deps:** pin govulncheck to v1.9.0 ([2617fc3](https://github.com/cysp/terraform-provider-contentful/commit/2617fc34ac6de20620cd82fafdaf9a0683a0b2a3))
* **deps:** update Go to 1.27.3 and golangci-lint to 2.15.0 ([ee28d59](https://github.com/cysp/terraform-provider-contentful/commit/ee28d59433921c08ca2e4731b797ff501f4f4acc))
* **release:** update GoReleaser to 2.18.3 ([3496926](https://github.com/cysp/terraform-provider-contentful/commit/3496926b430182ed3a05db0b720691a22c0b6643))
* **test:** streamline CI build and test setup ([3862184](https://github.com/cysp/terraform-provider-contentful/commit/3862184e25e5f3092721a582a13a8440506485cd))

## [0.0.69](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.68...v0.0.69) (2026-09-29)


### ⚠ BREAKING CHANGES

* **App Definition data sources** — Both `contentful_app_definition` and `contentful_marketplace_app_definition` now expose field type `items` as a nullable object. Check for `null` and replace `field.items[0].type` with `field.items.type`. The managed resource is unchanged. See the [migration guide](https://github.com/cysp/terraform-provider-contentful/blob/v0.0.69/docs/guides/app-definition-items.md).

### Features

* **contentful-management-go:** add space roles collection GET ([a8d2f6e](https://github.com/cysp/terraform-provider-contentful/commit/a8d2f6e52515e484f45b9fb7b0618fe5e11597c9))
* **provider:** add Content Type discovery data sources ([2b6318f](https://github.com/cysp/terraform-provider-contentful/commit/2b6318fa45eb69041eb680b7b07421ebb08883d6))
* **provider:** add Role discovery data sources ([7f5dbc0](https://github.com/cysp/terraform-provider-contentful/commit/7f5dbc015af0407ec8f9301f8ef1c36f590a7b98))
* **provider:** allow specified App Action IDs on create ([3e82307](https://github.com/cysp/terraform-provider-contentful/commit/3e82307b2523340bfb58c9773ce46b84252b1cfd))


### Bug fixes

* **provider:** expose App Definition data source items as an object ([1f5b2cf](https://github.com/cysp/terraform-provider-contentful/commit/1f5b2cf3ad5a55743427fa37c7b1caae3fca6646))
* **provider:** require one Role in discovery example ([5a2e440](https://github.com/cysp/terraform-provider-contentful/commit/5a2e440475ea462a4d50c5701b6587fd75586c59))
* **provider:** validate App Definition locations before writes ([8db2a7b](https://github.com/cysp/terraform-provider-contentful/commit/8db2a7bc70666b6c1b1b7011c2e688373eb8ed2b))


### Documentation

* **provider:** correct Content Type discovery guidance ([f5bed8f](https://github.com/cysp/terraform-provider-contentful/commit/f5bed8fd5cc73b5f32bb5f4ea82db520cfb2dde1))
* **provider:** remove stale discovery test count ([9095463](https://github.com/cysp/terraform-provider-contentful/commit/909546376041a8b35689ea04bf3081b301558af7))
* **provider:** streamline Role discovery guidance ([6ea2634](https://github.com/cysp/terraform-provider-contentful/commit/6ea2634022fa4afb859e2b411b987e2b408a2a23))
* **provider:** tighten Content Type discovery guidance ([6a282f6](https://github.com/cysp/terraform-provider-contentful/commit/6a282f687ac61e42eb8b8042ad5d26f0ec7d1113))


### Tests

* **provider:** cover irregular App Definition data source values ([a6dca20](https://github.com/cysp/terraform-provider-contentful/commit/a6dca2032aa9cb54b41238c6f49e650c7ab6e041))


### Maintenance

* **deps:** bump codecov/codecov-action from 7.1.0 to 7.1.1 ([8b25d3e](https://github.com/cysp/terraform-provider-contentful/commit/8b25d3e0e7df3050097498585c6e850ad135f68f))
* **release:** bump GoReleaser to 2.18.2 ([65f91c9](https://github.com/cysp/terraform-provider-contentful/commit/65f91c9eed0665203bca42080f62ee03869501a9))
* **release:** share GoReleaser version across workflows ([836e558](https://github.com/cysp/terraform-provider-contentful/commit/836e5583476c09e0554e04be8fd51da532d026f5))

## [0.0.68](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.67...v0.0.68) (2026-09-22)


### Features

* **contentful-management-go:** add App Action management API endpoints ([660cfb1](https://github.com/cysp/terraform-provider-contentful/commit/660cfb12150a214675f2acb8a2a9d661c12c8ebb))
* **contentful-management-go:** support locale mutations ([70ebeb2](https://github.com/cysp/terraform-provider-contentful/commit/70ebeb245c243493af7f87463c2d4604c3c4419f))
* **provider:** add App Action resource and data sources ([61ca723](https://github.com/cysp/terraform-provider-contentful/commit/61ca723955aa7db51bb73fca0c27ba0078c16e72))
* **provider:** manage locales and expose locale list resource ([dea50da](https://github.com/cysp/terraform-provider-contentful/commit/dea50da162c054506154ca59b5a2e6e95a3f9b4c))


### Documentation

* **provider:** clarify locale discovery semantics ([80d6d9c](https://github.com/cysp/terraform-provider-contentful/commit/80d6d9c77b6348e1544fa91b65d1cb5d4a51d585))
* **provider:** correct signing secret coverage reference ([5b3e2d1](https://github.com/cysp/terraform-provider-contentful/commit/5b3e2d1fe27e0c9924345a95287d01d6823bd041))


### Tests

* **provider:** consolidate lifecycle and mutation recovery tests ([557f5a8](https://github.com/cysp/terraform-provider-contentful/commit/557f5a83ae732dcb888d8761014d9785c693a1d2))
* **provider:** cover list pagination termination ([2d3dd9a](https://github.com/cysp/terraform-provider-contentful/commit/2d3dd9a649c35d9adfb8b02f96e106cae27bb01c))
* **provider:** extract Locale and App Event Subscription fixtures ([a65bf77](https://github.com/cysp/terraform-provider-contentful/commit/a65bf77ffd33f23e952fb10ee4ed2f96c692f561))
* **provider:** give App Event Subscription tests their own fixtures ([2e3fb9d](https://github.com/cysp/terraform-provider-contentful/commit/2e3fb9d74aa87cc72550ac6da656cce6031f6be2))
* **provider:** preserve non-empty Locale fallback creation coverage ([36f2f96](https://github.com/cysp/terraform-provider-contentful/commit/36f2f96cb8fa1bbcd1bac9863144457256aac7b2))
* **provider:** verify applied imports and Locale selection guards ([2d7a844](https://github.com/cysp/terraform-provider-contentful/commit/2d7a84461d1d54c43c8aa0d7cd3e0a3d788748d4))


### Refactoring

* **contentful-management-go:** clarify environment alias resolution ([164568f](https://github.com/cysp/terraform-provider-contentful/commit/164568f996e667146ca27e9a874b9f712c1d1f89))


### Maintenance

* **deps:** bump codecov/codecov-action from 7.0.0 to 7.1.0 ([35a3bac](https://github.com/cysp/terraform-provider-contentful/commit/35a3bac1fb3a496ecf36d97322fc70766938a2fd))
* **deps:** bump indirect dependencies ([7bacad2](https://github.com/cysp/terraform-provider-contentful/commit/7bacad2ccb57183cb9cb14ee33027fc927e329d9))
* **deps:** bump indirect dependencies ([9157b6f](https://github.com/cysp/terraform-provider-contentful/commit/9157b6fa27bc99b95ad969bc4c6dd54576beffed))

## [0.0.67](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.66...v0.0.67) (2026-09-14)


### Features

* **contentful-management-go:** add webhook signing secret support ([1251847](https://github.com/cysp/terraform-provider-contentful/commit/1251847db4cb128b94c7660a379a92a28aeb6d81))
* **contentful-management-go:** support configuration discovery endpoints ([4ac1e30](https://github.com/cysp/terraform-provider-contentful/commit/4ac1e3001e9cde82889700d3695df32e7845f9aa))
* **provider:** add app event subscription resource ([d22f4b8](https://github.com/cysp/terraform-provider-contentful/commit/d22f4b89c5cb1add6e020520f046ef0654ebeed5))
* **provider:** add configuration discovery data sources ([c67d54d](https://github.com/cysp/terraform-provider-contentful/commit/c67d54d4761072b9d5b8aa4793eb71b6a248756d))
* **provider:** manage space webhook signing secrets ([3d555ba](https://github.com/cysp/terraform-provider-contentful/commit/3d555ba9891d41156e47fc50492dca99142a7e98))


### Bug fixes

* **provider:** avoid misleading app event validation errors ([37a8a05](https://github.com/cysp/terraform-provider-contentful/commit/37a8a050ba847edd9e6f70650c865f09145bca58))
* **provider:** enforce no-retry policy across HTTP redirects ([a5568d1](https://github.com/cysp/terraform-provider-contentful/commit/a5568d1084cbabe6cda59a3e645f0efaaadd446a))
* **provider:** prevent app event subscription mutation retries ([c0a26f7](https://github.com/cysp/terraform-provider-contentful/commit/c0a26f703f9fa4b2914085efe95bf36f0d852524))


### Documentation

* **agents:** define commit scope conventions ([7d05f9b](https://github.com/cysp/terraform-provider-contentful/commit/7d05f9b1d0631dcebc9388659c303dce5a89117b))
* **provider:** clarify app event subscription contracts and evidence ([15398b5](https://github.com/cysp/terraform-provider-contentful/commit/15398b5cb57007a8d238df4503dd472e9e2accb6))
* **provider:** explain app event subscription replacement hazards ([9a445dc](https://github.com/cysp/terraform-provider-contentful/commit/9a445dc57a201c1bd5208569c6e32ff7c5923d32))
* **provider:** simplify resource descriptions and examples ([01ebae2](https://github.com/cysp/terraform-provider-contentful/commit/01ebae224466e855996eb2a54ec6e1764ab1884a))


### Tests

* **provider:** cover app event validation and cancellation ([badab6d](https://github.com/cysp/terraform-provider-contentful/commit/badab6d1681fb869e61a37d66d52fd96b1cb579c))
* **provider:** verify app event subscription recovery and replacement ([e796675](https://github.com/cysp/terraform-provider-contentful/commit/e79667561d974905fa0e2c7b6db8646d47e8dcb0))


### Refactoring

* **provider:** share signing secret error redaction ([0dd5f8f](https://github.com/cysp/terraform-provider-contentful/commit/0dd5f8f2d1c949d98cfb128852773d7048bbf9cb))
* **provider:** type collection fetch boundaries ([3babb3d](https://github.com/cysp/terraform-provider-contentful/commit/3babb3d2955abe3499974b57dbd77907eebcec30))


### Maintenance

* **deps:** bump indirect dependencies ([f3dff9e](https://github.com/cysp/terraform-provider-contentful/commit/f3dff9e78e6b5e0b9ab5419040fbf8ef542f5a17))
* **lint:** check gofumpt separately in CI ([9e209a5](https://github.com/cysp/terraform-provider-contentful/commit/9e209a59825e2cb552b7c8fc0d61dc84849ab764))

## [0.0.66](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.65...v0.0.66) (2026-09-13)


### Documentation

* **provider:** align documentation with behavior and reader tasks ([f722dc0](https://github.com/cysp/terraform-provider-contentful/commit/f722dc0a3f09f8c6cb85ebeb9f4fc0ef3d09b639))
* **research:** add App Framework resource and API reference ([67be561](https://github.com/cysp/terraform-provider-contentful/commit/67be5619f1ffae349f3acafdb81fb47890b11b3a))
* **research:** incorporate observed Contentful response contracts ([6a8f4a7](https://github.com/cysp/terraform-provider-contentful/commit/6a8f4a7b84976c6abd19b948e4685305a02b77a9))
* **research:** organize durable Contentful API references ([1488ee5](https://github.com/cysp/terraform-provider-contentful/commit/1488ee597c0db394ea2e2cd5f206dfcdef2fdafb))


### Tests

* simplify acceptance verification ([aa40d50](https://github.com/cysp/terraform-provider-contentful/commit/aa40d50fe11b552acd4b4b4f165d2bcb6c45cbb7))
* standardize provider and API test suites ([04278c9](https://github.com/cysp/terraform-provider-contentful/commit/04278c9f6ab0975f3fa45b24ea29042e0a45aa51))


### Maintenance

* **deps:** bump indirect dependencies ([a050afe](https://github.com/cysp/terraform-provider-contentful/commit/a050afe307cb670c055cd7629bd71f23e0ed4aa5))
* **deps:** bump indirect dependencies ([f531e5f](https://github.com/cysp/terraform-provider-contentful/commit/f531e5f6377d90846fa2239214b52014d0e59cc9))

## [0.0.65](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.64...v0.0.65) (2026-09-08)


### Features

* **live-preview-variables:** add CMA document operations and mock ([1637e46](https://github.com/cysp/terraform-provider-contentful/commit/1637e4666616c66a0ab84ca52d07802d98e5ee91))
* **live-preview-variables:** manage variables documents with Terraform ([9169900](https://github.com/cysp/terraform-provider-contentful/commit/91699006ff946f2df3a2fc4beae3f5d2c74bdea3))


### Bug fixes

* **app-signing-secret:** preserve secrets on timeout-only updates ([ebd952f](https://github.com/cysp/terraform-provider-contentful/commit/ebd952fa904b5e7434cf25546204d514717a51cd))
* **entry:** omit content from lifecycle logs ([795ae80](https://github.com/cysp/terraform-provider-contentful/commit/795ae80a36d6a8cdbe698c130e61105bdac92570))
* **extension:** freeze version-zero state decoding ([30ddfbd](https://github.com/cysp/terraform-provider-contentful/commit/30ddfbd35631cdf891ae25600a4ce2286ed449dd))


### Documentation

* clarify documentation authoring and release workflows ([3f2d716](https://github.com/cysp/terraform-provider-contentful/commit/3f2d716f8c7fb61497af6b3b6ae22c57224c6a9c))
* **live-preview-variables:** explain ownership and recovery ([fd5d3d6](https://github.com/cysp/terraform-provider-contentful/commit/fd5d3d656016f5cd55de4c039e08c1679e7d4723))
* organize design contracts and endpoint evidence ([c105893](https://github.com/cysp/terraform-provider-contentful/commit/c10589336088b17af838184fcd734d0f09351406))
* **provider:** improve setup and workflow guides ([1c6dd32](https://github.com/cysp/terraform-provider-contentful/commit/1c6dd3228f9191a4a3c28a405230aafafadb28ef))
* **provider:** lead timeout guidance with configuration ([fb0e665](https://github.com/cysp/terraform-provider-contentful/commit/fb0e66599bd4a147f8f5350dc42a9cddaf72a825))
* **resource:** clarify contracts and reference examples ([63ed6c9](https://github.com/cysp/terraform-provider-contentful/commit/63ed6c98b9bbfc27b94569f0dd30be4c02319cda))
* **resource:** put configuration before recovery details ([383e2b6](https://github.com/cysp/terraform-provider-contentful/commit/383e2b618083df40f067c0a46669cadcab04dc0b))


### Continuous integration

* **test:** update Terraform minor version coverage ([962e9a6](https://github.com/cysp/terraform-provider-contentful/commit/962e9a699e0186504c43888bb1a34bf0423fcdc1))


### Tests

* **provider:** avoid incidental rate limiting in lifecycle fixtures ([ee125ce](https://github.com/cysp/terraform-provider-contentful/commit/ee125ce4f1a6f75b351d4e35829fd070ff956a8c))
* **resource:** verify remote destroy and retention contracts ([a39c317](https://github.com/cysp/terraform-provider-contentful/commit/a39c31758a65631f5a73732f7d314907b6745070))


### Refactoring

* **provider:** colocate response equivalence with resource models ([25db69d](https://github.com/cysp/terraform-provider-contentful/commit/25db69d07a06a7c651e3dc4e5c6ae87d46092a78))
* **taxonomy:** separate concept and scheme mutations ([1924aa2](https://github.com/cysp/terraform-provider-contentful/commit/1924aa2eee61b9fa1bc0aa000f1dabb44cbfbdce))


### Maintenance

* **deps:** bump indirect dependencies ([14d3115](https://github.com/cysp/terraform-provider-contentful/commit/14d3115a3752911958454bf419a14a79147d7d70))

## [0.0.64](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.63...v0.0.64) (2026-09-06)


### Features

* **preview-environment:** manage content preview platforms ([f6d34e5](https://github.com/cysp/terraform-provider-contentful/commit/f6d34e503df3815995a4f6fe83f1fb02dc4d7d34))


### Bug fixes

* **contentful-management:** remove editor interface on deactivation ([a5436b2](https://github.com/cysp/terraform-provider-contentful/commit/a5436b217e9edefe195a263d3fff7598c9867e63))
* **editor-interface:** account for first activation during recovery ([ba93674](https://github.com/cysp/terraform-provider-contentful/commit/ba936748d22b5f3faf40c9dd471c20d08c957cff))
* **personal-access-token:** preserve token on timeout update ([9cd793e](https://github.com/cysp/terraform-provider-contentful/commit/9cd793edd5fdf9455f73b8792317595c2d29953a))
* **provider:** report cancelled environment readiness waits ([9e8a183](https://github.com/cysp/terraform-provider-contentful/commit/9e8a1835a5856d9fbed795f03cbb16a4226513bc))


### Documentation

* **agents:** focus guidance on provider development ([f40f2c2](https://github.com/cysp/terraform-provider-contentful/commit/f40f2c29a3f623163b79f8deed4fe8f0cc1cd805))
* document repository workflows and documentation ownership ([a42d8e6](https://github.com/cysp/terraform-provider-contentful/commit/a42d8e6db3b059991927bd4224f1fc0295f1bab7))
* **list:** explain Contentful discovery and import ([d7fff02](https://github.com/cysp/terraform-provider-contentful/commit/d7fff024ad20ba6b29d289dc268cce7ca0fca325))
* **provider:** clarify configuration and authentication ([b30499b](https://github.com/cysp/terraform-provider-contentful/commit/b30499b7780c69b5379bbffb60c50f6fb056d891))
* **provider:** correct stale research guidance ([6d9af79](https://github.com/cysp/terraform-provider-contentful/commit/6d9af79557539ae1b03eaafd891a9e7a61fb37fd))
* **provider:** explain environment readiness timeouts ([b5fd0bf](https://github.com/cysp/terraform-provider-contentful/commit/b5fd0bfb2003085a26958ac6ca3cf836464c287d))
* **resource:** clarify Entry and Content Type lifecycle ([ee66d1a](https://github.com/cysp/terraform-provider-contentful/commit/ee66d1a79c98378b3ec665885cd5220417af419e))
* **resource:** clarify identifiers and configuration examples ([bd61c03](https://github.com/cysp/terraform-provider-contentful/commit/bd61c03d6c063626535e538fcc54ea6f6ebcc2bb))
* **secrets:** clarify credentials and Webhook behavior ([a993843](https://github.com/cysp/terraform-provider-contentful/commit/a99384372b82cfb73f70bdbcf468b29e62368358))


### Continuous integration

* **generate:** make generation reproducible ([9bf5bf2](https://github.com/cysp/terraform-provider-contentful/commit/9bf5bf22b0b3a9277d415040363088343d7b050f))


### Tests

* **editor-interface:** cover first activation and deactivation lifecycles ([45dd876](https://github.com/cysp/terraform-provider-contentful/commit/45dd876fc7a7610e424dd6dc7f4722facd8a2d55))
* **personal-access-token:** reproduce timeout update failure ([ee3b1c6](https://github.com/cysp/terraform-provider-contentful/commit/ee3b1c64d4427d194e1cecca6698ba499a08a053))
* **preview-environment:** use external test package ([9ab34b7](https://github.com/cysp/terraform-provider-contentful/commit/9ab34b7ea3d914e2ab05ebf23e862e9c2c6f05b6))
* **preview-environment:** wait for deletion visibility ([fc23c5e](https://github.com/cysp/terraform-provider-contentful/commit/fc23c5e455322cbaba0d67f2d29e3af831e689d4))
* **provider:** align suite names and fixture conventions ([553fc97](https://github.com/cysp/terraform-provider-contentful/commit/553fc973a9643ff0264e0bfafd20eebb1205e6f5))
* **provider:** assert lifecycle values and versioned requests ([448449f](https://github.com/cysp/terraform-provider-contentful/commit/448449f64a963d1c40519dfda48ef124ff5d7e26))
* **provider:** consistently gate Terraform execution with TF_ACC ([b0cc29b](https://github.com/cysp/terraform-provider-contentful/commit/b0cc29be0aa35dc03025819d0f35a482960b478f))
* **provider:** cover opaque JSON normalization contracts ([5143095](https://github.com/cysp/terraform-provider-contentful/commit/5143095e05dbbc9d36f27687abe6f774a5cd8f86))
* **provider:** require setup success and complete handler cleanup ([6dd7204](https://github.com/cysp/terraform-provider-contentful/commit/6dd7204a35df3dfcfb4660a228f80e16c0d03786))
* **provider:** share configurations for scalar lifecycle changes ([65c0144](https://github.com/cysp/terraform-provider-contentful/commit/65c014494cfed0850a78b92747d7ed8b780aff58))
* **provider:** verify imported state and secret preservation ([df52ac0](https://github.com/cysp/terraform-provider-contentful/commit/df52ac016e2ff212679b706f355f86616e004dce))


### Refactoring

* **contentful-management-go:** remove unused nullable integer conversions ([a3f4605](https://github.com/cysp/terraform-provider-contentful/commit/a3f4605fe73f50a57fc7898e8a4a71dfd9881c6a))
* **contentful-management:** collapse transport client wrappers ([2d11dbe](https://github.com/cysp/terraform-provider-contentful/commit/2d11dbeb9123049e54e0f89a3009b33405d1534f))
* **editor-interface:** simplify conflict checks and guidance ([53f89d7](https://github.com/cysp/terraform-provider-contentful/commit/53f89d7dbc2327592827f53cf57d7587069baf07))
* **preview-environment:** follow shared API and model conventions ([3f1f084](https://github.com/cysp/terraform-provider-contentful/commit/3f1f084626f4ace1477e94c8fbf633ddfce2153c))
* **provider:** share provider data assignment policy ([29a101d](https://github.com/cysp/terraform-provider-contentful/commit/29a101d19ab565998285a0497d0f7fb280e27459))


### Maintenance

* **deps:** bump indirect dependencies ([e6890a1](https://github.com/cysp/terraform-provider-contentful/commit/e6890a138d87a107badce439b37f263633afd50e))

## [0.0.63](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.62...v0.0.63) (2026-09-04)

**Entries and Content Types** — The provider now publishes or activates only the draft it wrote. After an interrupted apply, check Contentful and review a refreshed plan. If creation succeeded but Terraform has no state for the object, import it before retrying.

**JSON numbers** — Refresh now preserves large integers in JSON. Check any values written by v0.0.48 through v0.0.62 against the original data. Refresh cannot recover precision already lost in Contentful.


### Features

* **cli:** report provider build identity ([4bf8d83](https://github.com/cysp/terraform-provider-contentful/commit/4bf8d83be53b3a229f080dbb041b5010f60bc27d))
* **provider:** log CMA response retry decisions ([bcaff3b](https://github.com/cysp/terraform-provider-contentful/commit/bcaff3bc11369b6f62547306b61886e36e0e95b0))


### Bug fixes

* **app-definition:** reject empty source URLs ([03a4453](https://github.com/cysp/terraform-provider-contentful/commit/03a4453939e1f08a9b472053dbe0610b4de017d7))
* **app-installation:** reject unresolved request values ([7eada08](https://github.com/cysp/terraform-provider-contentful/commit/7eada085e44947a110a5d91aea3594c2917a4a2f))
* **app:** reject unresolved request values ([78f12c3](https://github.com/cysp/terraform-provider-contentful/commit/78f12c3e0960d550eb5a95cb60d1264558e21502))
* **content-type:** activate only provider-authored drafts ([89da6a2](https://github.com/cysp/terraform-provider-contentful/commit/89da6a29c9aae6df4d92b294b4a32d89f2f1f6d4))
* **content-type:** harden activation lifecycle ([d24b350](https://github.com/cysp/terraform-provider-contentful/commit/d24b3508d4e0e69ea6f66085ac67205fbc7b3e8d))
* **content-type:** recover pending activation ([09cb434](https://github.com/cysp/terraform-provider-contentful/commit/09cb434f014bf907e4e5a36c2da907ac8fa8e76e))
* **content-type:** reject specified ID creation collisions ([38de0c8](https://github.com/cysp/terraform-provider-contentful/commit/38de0c8e9d8bde26b6156980a28787b7ff15514f))
* **content-type:** reject unresolved field request values ([a066d80](https://github.com/cysp/terraform-provider-contentful/commit/a066d8002417779eb765999f4f02264d4941187e))
* **content-type:** reject unresolved request unions ([870bbea](https://github.com/cysp/terraform-provider-contentful/commit/870bbeae8e2399eeaa23f70e56fac0f406e75611))
* **content-type:** separate lifecycle update paths ([727491c](https://github.com/cysp/terraform-provider-contentful/commit/727491c4e9f6998d223fe299462d99f7a1340712))
* **contentful-management-go:** align test server conformance ([8790199](https://github.com/cysp/terraform-provider-contentful/commit/8790199a4eb6101a69db02f93ebcb2444ce11934))
* **contentful-management-go:** make test stores zero-value safe ([d524a09](https://github.com/cysp/terraform-provider-contentful/commit/d524a0926296719258fa4d5afcbbbbc4f1030e2e))
* **contentful-management-go:** model observed taxonomy lifecycle behavior ([9148436](https://github.com/cysp/terraform-provider-contentful/commit/9148436b010a2bec130275965cdb1ae3e1923ceb))
* **contentful-management-go:** refine conformance boundaries ([1db9823](https://github.com/cysp/terraform-provider-contentful/commit/1db982334eb509630ac847ae2bf6ea6a27266244))
* **contentful-management:** omit signing-secret audit metadata ([832f74f](https://github.com/cysp/terraform-provider-contentful/commit/832f74fa14a43f00180b307394a05e0c721724c6))
* **contentful-management:** tolerate redaction format changes ([f66f55a](https://github.com/cysp/terraform-provider-contentful/commit/f66f55aeef67186059e0e1243acc4eda2fd1a40a))
* **editor-interface:** reject unresolved request values ([c4d7902](https://github.com/cysp/terraform-provider-contentful/commit/c4d79020aac13bbcfc99e49cbddfb626028310ed))
* **editor-interface:** require import after modification ([fcdeffb](https://github.com/cysp/terraform-provider-contentful/commit/fcdeffb33fc9d1dd1b7352dbfc52d3e5aef59280))
* **entry:** align destroy with CMA lifecycle ([c9dc69a](https://github.com/cysp/terraform-provider-contentful/commit/c9dc69a89ee961c15bdcd50b59e80b9f88ce0477))
* **entry:** harden publication lifecycle ([f2987ad](https://github.com/cysp/terraform-provider-contentful/commit/f2987addab82c5c6991a757a3289c4df00f30490))
* **entry:** omit content type from updates ([c50c591](https://github.com/cysp/terraform-provider-contentful/commit/c50c591065a15acf3e2df663e5e7e83da818a042))
* **entry:** publish only newly written drafts ([4dcc69f](https://github.com/cysp/terraform-provider-contentful/commit/4dcc69f7d88aa3f13efd8fccbfd266482f219a35))
* **entry:** reject duplicate metadata links ([9f41bb3](https://github.com/cysp/terraform-provider-contentful/commit/9f41bb3cebe5e7b0a512e9a444171e3f0defa9c9))
* **entry:** reject specified ID creation collisions ([d3bcca1](https://github.com/cysp/terraform-provider-contentful/commit/d3bcca117d9d889b27517123133208c35a3a7726))
* **entry:** reject unresolved request values ([2f21fb7](https://github.com/cysp/terraform-provider-contentful/commit/2f21fb7532d7168d10de8c4fd6349bfc3a6c5f8f))
* **environment-status:** stop polling failed environments ([eac1044](https://github.com/cysp/terraform-provider-contentful/commit/eac1044c25bd58643022e30916a413847c59ef04))
* **extension:** avoid duplicate source diagnostics ([f7471b0](https://github.com/cysp/terraform-provider-contentful/commit/f7471b008ec3cb7517b870488c21768487f9b455))
* **extension:** migrate legacy source state ([b33bdde](https://github.com/cysp/terraform-provider-contentful/commit/b33bdde1c86f8d40f78cae9033207fd4eabfd377))
* **extension:** preserve response-owned sources ([6168273](https://github.com/cysp/terraform-provider-contentful/commit/61682735acd48f698802f822dae0f4e23a841d32))
* **list:** reject unresolved configuration values ([edecedf](https://github.com/cysp/terraform-provider-contentful/commit/edecedfbe35a264d1547e12efeea590654c29ddc))
* **provider/app-signing-secret:** align CMA semantics ([3853a4b](https://github.com/cysp/terraform-provider-contentful/commit/3853a4b9a61d2c79e5c9dea9914caa04ab1fd6a2))
* **provider:** align private version handling ([9e53ac9](https://github.com/cysp/terraform-provider-contentful/commit/9e53ac9da2833960214ac2420ba1665acedbfc22))
* **provider:** avoid replaying ambiguous mutations ([7278b84](https://github.com/cysp/terraform-provider-contentful/commit/7278b84d06e150f3e3ab339b56ed66487d0a4b43))
* **provider:** clarify import diagnostics ([f5e0285](https://github.com/cysp/terraform-provider-contentful/commit/f5e0285810f971601c996bc02d60595621acfba1))
* **provider:** correct app definition text ([c6b6d62](https://github.com/cysp/terraform-provider-contentful/commit/c6b6d6299a4404d25eaf83b7d7244b4d99f7598a))
* **provider:** correct typed value equality ([3e41b1d](https://github.com/cysp/terraform-provider-contentful/commit/3e41b1ddc0a5cc346ebfd81707e8ab2da30fdb2f))
* **provider:** enforce strict request value conversion ([abe590c](https://github.com/cysp/terraform-provider-contentful/commit/abe590c33da81136de792541f60721ab7eee94c0))
* **provider:** fail closed during configuration ([cc5eb20](https://github.com/cysp/terraform-provider-contentful/commit/cc5eb205b71c30a394992af93bcb9aa1906a8dd7))
* **provider:** improve configuration diagnostics ([8039f49](https://github.com/cysp/terraform-provider-contentful/commit/8039f496c59b8c7760c8718d4c5fd8e7095dd2b9))
* **provider:** log delete operations ([19e76aa](https://github.com/cysp/terraform-provider-contentful/commit/19e76aae1af42945df3ef96daa355afde6bb0246))
* **provider:** log list operations ([d9777f7](https://github.com/cysp/terraform-provider-contentful/commit/d9777f77c04f9a1ae4c649138e787a2de6150f69))
* **provider:** omit secret-bearing log payloads ([4a7098d](https://github.com/cysp/terraform-provider-contentful/commit/4a7098dcaf138d928474fa7b2be1ea33d49d8d94))
* **provider:** preserve opaque JSON number precision ([e7c947b](https://github.com/cysp/terraform-provider-contentful/commit/e7c947b0546eafaac7957f8f4522d2e234a582d7))
* **provider:** project response values leniently ([310f978](https://github.com/cysp/terraform-provider-contentful/commit/310f9781b81e4a856d5c2df06afad696790cae69))
* **provider:** protect secret-capable values ([af126b9](https://github.com/cysp/terraform-provider-contentful/commit/af126b97aa7ef9b8d35e3b17ac32820ca14d30e4))
* **provider:** reconcile complete mutation responses ([78e9781](https://github.com/cysp/terraform-provider-contentful/commit/78e97811595d589b8fcf07c9383592e84f6bf5e5))
* **provider:** reconcile mutation responses with plans ([d8d7747](https://github.com/cysp/terraform-provider-contentful/commit/d8d7747c62ef863de5594f11efa607d2200e2aa9))
* **provider:** recover exact publication versions ([15b8d69](https://github.com/cysp/terraform-provider-contentful/commit/15b8d695b8264571065f465011a0f400c4669320))
* **provider:** reject invalid opaque JSON boundaries ([1143463](https://github.com/cysp/terraform-provider-contentful/commit/1143463c3f56046be93deff94617298c2485269b))
* **provider:** reject unresolved mutation request values ([f251fb1](https://github.com/cysp/terraform-provider-contentful/commit/f251fb1a951696d02dbddfe2b87cb4d8d3939235))
* **provider:** reject unresolved webhook request values ([4f3b00f](https://github.com/cysp/terraform-provider-contentful/commit/4f3b00fca2ed38b3020903a7168d7040e6bdf443))
* **provider:** stage managed resource results ([b6b4a6b](https://github.com/cysp/terraform-provider-contentful/commit/b6b4a6b45f6a23d60619ae52cba4a459960da8bd))
* **release:** fail closed before publication ([65d01c2](https://github.com/cysp/terraform-provider-contentful/commit/65d01c25b7afcabb166f73d71100ccfa99aa4048))
* **release:** preserve clean artifact provenance ([8a4b81a](https://github.com/cysp/terraform-provider-contentful/commit/8a4b81a9d00249a187f91a9d0946cc1b677a2a13))
* **release:** restore published release trigger ([88961af](https://github.com/cysp/terraform-provider-contentful/commit/88961af8affe03785b5b4c92d665adea663b29cb))
* **role:** reject unresolved request values ([f518998](https://github.com/cysp/terraform-provider-contentful/commit/f518998afdd66f00275f15d975b31ee211b9a8ad))
* **role:** validate "all" permission values and policy actions ([5f59980](https://github.com/cysp/terraform-provider-contentful/commit/5f59980a107195120a85868f5be4059ee8ac2356))
* **space-enablement:** align example and CMA fake ([7cbe94c](https://github.com/cysp/terraform-provider-contentful/commit/7cbe94c0c16309b740a50ba94a785341074d9b6a))
* **space-enablement:** preserve independent ownership ([18bc518](https://github.com/cysp/terraform-provider-contentful/commit/18bc51828712d16d95303cc3126d96ddbb6021e9))
* **space-enablement:** validate coupled enablements ([720d489](https://github.com/cysp/terraform-provider-contentful/commit/720d489ec98030b85d9485ce706c62a4966fc65f))
* **taxonomy:** enforce optimistic version locking ([6dc69ec](https://github.com/cysp/terraform-provider-contentful/commit/6dc69ecaa34c73533d448db0b9977e4f61c8cbd6))
* **taxonomy:** preserve explicit empty localized maps ([7218745](https://github.com/cysp/terraform-provider-contentful/commit/7218745a7680fccdd319735a6f2d9bc04e950929))
* **taxonomy:** project collections by lifecycle ownership ([8ca0b59](https://github.com/cysp/terraform-provider-contentful/commit/8ca0b59cf5c12d03134d98630975354b99ba987b))
* **taxonomy:** validate response identity across lifecycles ([97dbeaa](https://github.com/cysp/terraform-provider-contentful/commit/97dbeaaac219f52090ad3ea8332f918b2acca9ed))
* **team:** configure default description ([30fad53](https://github.com/cysp/terraform-provider-contentful/commit/30fad536d2544be2a7f2736cb0c7ed373a9feca0))
* **team:** reject unresolved request values ([cfc14a0](https://github.com/cysp/terraform-provider-contentful/commit/cfc14a0b2e344854c738f12f39d36b664a1d2260))
* **teams:** align collection pagination contract ([3836668](https://github.com/cysp/terraform-provider-contentful/commit/383666882e5eb20daeef6a9ba62fc33e4a97b23e))
* **webhook:** preserve basic password state ([fa63252](https://github.com/cysp/terraform-provider-contentful/commit/fa6325208687085767b6ea37861a22dc5298c39a))
* **webhook:** preserve imported secret headers on update ([7400fc5](https://github.com/cysp/terraform-provider-contentful/commit/7400fc58a8438ea9fcb9fdcf7cd6f9e8fb771703))
* **webhook:** reject unresolved filter values ([d11c6d4](https://github.com/cysp/terraform-provider-contentful/commit/d11c6d4a4ab5201b7fb72c293ac080242f79348d))
* **webhook:** report unsupported response filter properties ([5a07e14](https://github.com/cysp/terraform-provider-contentful/commit/5a07e143f26c644892d2de3985825f2a660ba368))
* **webhook:** report unsupported term properties ([d709123](https://github.com/cysp/terraform-provider-contentful/commit/d7091238590307c7a6b656c6eb7c3ce4c0da54a6))
* **webhook:** require at least one topic ([7c06d15](https://github.com/cysp/terraform-provider-contentful/commit/7c06d15f2267bcad76f0dc385e8eaac7e086933a))
* **webhook:** validate filter operators ([030e4fc](https://github.com/cysp/terraform-provider-contentful/commit/030e4fc39ccd2a670bdb3f9e2f6f49e6aead000c))


### Documentation

* **agents:** add repository-wide coding guidance ([347b118](https://github.com/cysp/terraform-provider-contentful/commit/347b1187a2194122b3073710f2fb7dd59e9f5c6a))
* **agents:** generalize simplicity guidance ([a57d130](https://github.com/cysp/terraform-provider-contentful/commit/a57d13063f51b4f783e7da31ed7f35f7027d4ef0))
* **agents:** preserve current audit guidance ([34a90b7](https://github.com/cysp/terraform-provider-contentful/commit/34a90b738f7dc4519118521f688f70b944a7cb70))
* **agents:** sharpen repository guidance ([ec026ba](https://github.com/cysp/terraform-provider-contentful/commit/ec026bae72f9218861e7d20821eed6c0b180ad54))
* **development:** document development workflow ([e3ac74a](https://github.com/cysp/terraform-provider-contentful/commit/e3ac74a56c759d16488f8959473e53054b6fa5e5))
* **entry:** align publication research with implementation ([9bd3e54](https://github.com/cysp/terraform-provider-contentful/commit/9bd3e54aad25b31afd67bc36f7f442db67d81c04))
* **entry:** repair destroy evidence links ([4109eb7](https://github.com/cysp/terraform-provider-contentful/commit/4109eb7ff7e15f0795117c89e0c97a613e44a3fc))
* **entry:** separate PUT evidence from policy ([67ded6d](https://github.com/cysp/terraform-provider-contentful/commit/67ded6df5b50299d29307ac0b0d9892be2c61aa7))
* **provider/app-signing-secret:** disclose state persistence ([fc23fd8](https://github.com/cysp/terraform-provider-contentful/commit/fc23fd8a54195f9c915a99cccd9204e318fb3bde))
* **provider/app-signing-secret:** focus lifecycle contract ([b5a0f05](https://github.com/cysp/terraform-provider-contentful/commit/b5a0f055af8c8b96bf69e17f0572c00869b9ec08))
* **provider:** document ambiguous generated-ID creation ([b368a63](https://github.com/cysp/terraform-provider-contentful/commit/b368a63ee38aab84dffa97cf554518b7f81bd741))
* **provider:** mark omitted sensitive log fields ([c2dbc9f](https://github.com/cysp/terraform-provider-contentful/commit/c2dbc9f94f7b6ed6f77f317a8d4b9f4220a75319))
* **provider:** qualify Contentful 429 retry evidence ([097018f](https://github.com/cysp/terraform-provider-contentful/commit/097018fcb87db12c1e90424be757d19b902b374d))
* **provider:** record mutation value evidence ([ad22479](https://github.com/cysp/terraform-provider-contentful/commit/ad22479a71f0f9956e8157a0c81b92826f465676))
* **provider:** record Terraform value semantics ([6b0e50a](https://github.com/cysp/terraform-provider-contentful/commit/6b0e50a89c54ab2ac1d0e796d96395fe8e1adbe5))
* **provider:** simplify 429 evidence boundary ([267d4de](https://github.com/cysp/terraform-provider-contentful/commit/267d4de578326182a14225e671faef23b59b1c80))
* **provider:** synchronize surface documentation ([7b351f4](https://github.com/cysp/terraform-provider-contentful/commit/7b351f4d87b00300e14727c6e65833711510e186))
* **readme:** remove duplicate provider inventories ([6551470](https://github.com/cysp/terraform-provider-contentful/commit/65514704777058bf349b3f9189a18e729c83a73d))
* **space-enablement:** restore general guidance ([b66c1a6](https://github.com/cysp/terraform-provider-contentful/commit/b66c1a6187e71122a00cdd17008caa08072187be))


### Build

* **go:** require Go 1.26.6 ([8a13c40](https://github.com/cysp/terraform-provider-contentful/commit/8a13c4084040c7507709c68ccbd68d33b8b616fd))
* **go:** simplify govulncheck workflow ([9fe8e87](https://github.com/cysp/terraform-provider-contentful/commit/9fe8e87be3f35d3148e9852debb6e0af136ecf86))


### Continuous integration

* **release:** cordon signing secrets ([85d252d](https://github.com/cysp/terraform-provider-contentful/commit/85d252d529b5fb632635854e2fbf063c3ecd19f5))
* **test:** remove Contentful credentials from non-live tests ([621280a](https://github.com/cysp/terraform-provider-contentful/commit/621280a458760723ddb544d314a5d7f30198e08a))


### Tests

* **contentful-management-go:** strengthen conformance oracles ([689b5bc](https://github.com/cysp/terraform-provider-contentful/commit/689b5bcadd96c67a159ddd545e36621ddb7438c8))
* **entry:** model update header boundary ([008cc9c](https://github.com/cysp/terraform-provider-contentful/commit/008cc9c136a8a9c791a4c43942150cc25cc17d29))
* **provider:** align API key fixture paths ([81ce8ed](https://github.com/cysp/terraform-provider-contentful/commit/81ce8ed7cf3685a2676707c1e2d8186f6e953422))
* **provider:** close mutation reconciliation coverage gaps ([f39df49](https://github.com/cysp/terraform-provider-contentful/commit/f39df493f3940e90b7d5d39e7623fa3fb7dac787))
* **provider:** close semantic coverage gaps ([66cc26b](https://github.com/cysp/terraform-provider-contentful/commit/66cc26b44d18bb75d4d135751dda049fb7abe8d8))
* **provider:** guard private version representatives ([a69a3d8](https://github.com/cysp/terraform-provider-contentful/commit/a69a3d89a02af72fc4f1369835abdb6293c530d6))
* **provider:** remove source-inspection logging test ([a6fab04](https://github.com/cysp/terraform-provider-contentful/commit/a6fab042b5308f0d5e15a7b52709e529d8b84e70))
* **provider:** strengthen mutation reconciliation coverage ([67f0f12](https://github.com/cysp/terraform-provider-contentful/commit/67f0f120ae412da897602dfe62ed849c5987df29))
* **provider:** verify entry list request conformance ([bb8a9ab](https://github.com/cysp/terraform-provider-contentful/commit/bb8a9abd4c5647a6c9eb5e4300ab853e7ea84b76))
* **space-enablement:** focus conformance coverage ([b17033d](https://github.com/cysp/terraform-provider-contentful/commit/b17033d54945c89f2f6ed7cefad19468869ccfc5))
* **taxonomy:** exclude rate-limited recorder attempts ([d2b304b](https://github.com/cysp/terraform-provider-contentful/commit/d2b304b1181d56779728b0b95a481cb83ada407a))
* **webhook:** cover mutation response contradictions ([f7743d0](https://github.com/cysp/terraform-provider-contentful/commit/f7743d0979b16366a8c6e4c1313703b2ada63212))


### Refactoring

* **entry:** use Contentful version terminology ([0062b1b](https://github.com/cysp/terraform-provider-contentful/commit/0062b1b4bae856b174458f6e0704fd9bcf6f0e6e))
* **extension:** name configuration directly ([a6f6410](https://github.com/cysp/terraform-provider-contentful/commit/a6f6410b7aa87b664453c2b4c5e0bdb807df1363))
* **list:** stage list resource results ([c1b7788](https://github.com/cysp/terraform-provider-contentful/commit/c1b7788d4be8ba907e1f9fbc35d0ad9c1071c3dd))
* **provider:** align API key terminology ([5f5eb92](https://github.com/cysp/terraform-provider-contentful/commit/5f5eb92a6deda6c1d8009f78bf60cf1f982d36b1))
* **provider:** centralize known value conversion ([253d178](https://github.com/cysp/terraform-provider-contentful/commit/253d1788998ecee321f768e1d2d1cae86399fdc0))
* **provider:** centralize resource timeout policy ([8599bab](https://github.com/cysp/terraform-provider-contentful/commit/8599babc0e86667c06cd81bd56bd5fd860a53632))
* **provider:** clarify post-mutation state construction ([beb0619](https://github.com/cysp/terraform-provider-contentful/commit/beb0619a70f7d1a37b1f2a958af5ef6a580ccc5d))
* **provider:** consolidate request string policies ([c5d4cb4](https://github.com/cysp/terraform-provider-contentful/commit/c5d4cb40992ab8108a82fb25d6bae3678b791333))
* **provider:** consolidate required string conversion ([0202416](https://github.com/cysp/terraform-provider-contentful/commit/02024164124911bd188af2fd1e76332242abe23f))
* **provider:** polish mutation safety checks ([89b02d2](https://github.com/cysp/terraform-provider-contentful/commit/89b02d25820a7e3a3dac846b7ee20812f9e53140))
* **provider:** remove unused scaffolding ([ac091f0](https://github.com/cysp/terraform-provider-contentful/commit/ac091f0da18d8abe8925804a2536e471d428bfa2))
* **provider:** share request scalar conversion ([eed1d80](https://github.com/cysp/terraform-provider-contentful/commit/eed1d80fed2c44145e6eac975b305d07973361a1))
* **provider:** simplify CMA response classification ([4b2715d](https://github.com/cysp/terraform-provider-contentful/commit/4b2715d910b41812c732a9405ecd4e5dcb3c6b4d))
* **provider:** simplify infallible response projection ([67e2d53](https://github.com/cysp/terraform-provider-contentful/commit/67e2d53225ce87ca3d808a83b30eca69be9609ac))
* **provider:** simplify mutation response reconciliation ([43267db](https://github.com/cysp/terraform-provider-contentful/commit/43267db1914794ef384eedc703659af00d71b102))
* **provider:** simplify normalized JSON naming ([d8b9901](https://github.com/cysp/terraform-provider-contentful/commit/d8b9901e1e83b9f23883d6bd59b232c701737b4b))
* **provider:** simplify resource identity handling ([219a28f](https://github.com/cysp/terraform-provider-contentful/commit/219a28f57f9f22e5bed9c252cf7095ae0295b731))
* **provider:** simplify terminal lifecycle control flow ([b4cbd0a](https://github.com/cysp/terraform-provider-contentful/commit/b4cbd0a7550c3bbc6825e1bcc733ab76ba336c1d))
* **provider:** standardize identifier plan modifiers ([c56ff22](https://github.com/cysp/terraform-provider-contentful/commit/c56ff22167fc71313d8e33da655d0dd33ec332be))
* **provider:** use Contentful version terminology ([343c001](https://github.com/cysp/terraform-provider-contentful/commit/343c001059407d23d0cc3bc05789d4b2a9de9b96))
* **release:** separate goreleaser validation ([fb12223](https://github.com/cysp/terraform-provider-contentful/commit/fb12223affd939fb2426e1b457244c82b500843a))
* **space-enablement:** simplify conformance coverage ([7efcf31](https://github.com/cysp/terraform-provider-contentful/commit/7efcf3135151f43be7731d3fb0cca885581fcc11))
* **taxonomy:** isolate HTTP test fixtures ([3cdadc1](https://github.com/cysp/terraform-provider-contentful/commit/3cdadc15c4adf8b78c9cd951f40755ec1a6b830a))
* **taxonomy:** remove shallow create request accessors ([775be96](https://github.com/cysp/terraform-provider-contentful/commit/775be96aa63f07a2020d49dc82fd1534b37415ea))


### Maintenance

* **deps:** bump actions/attest-build-provenance from 4.1.1 to 4.2.2 ([21b9048](https://github.com/cysp/terraform-provider-contentful/commit/21b90485b3ee0d5e0be3b5a8886ad81a59727bdc))
* **deps:** bump chikachow/cyspbot-app-token-action ([08854d6](https://github.com/cysp/terraform-provider-contentful/commit/08854d62c9014a5cfd877224053c7c751bbc2048))
* **deps:** bump github.com/hashicorp/terraform-plugin-log ([25ada82](https://github.com/cysp/terraform-provider-contentful/commit/25ada8256e792424201b9bbd3b265bf359612b20))
* **deps:** bump github.com/ogen-go/ogen from 1.23.0 to 1.24.0 ([9afb604](https://github.com/cysp/terraform-provider-contentful/commit/9afb604bdd8a194723faafb7b2323877f489640a))
* **deps:** bump github.com/stretchr/testify from 1.11.1 to 1.12.0 ([ef24946](https://github.com/cysp/terraform-provider-contentful/commit/ef24946eab98b4760e5d7da71b72a9b7bf52448e))
* **deps:** bump github.com/stretchr/testify from 1.12.0 to 1.12.1 ([3d3a6a8](https://github.com/cysp/terraform-provider-contentful/commit/3d3a6a89238d89e5589a5bc3f9a0a5a5f4768b70))
* **deps:** bump indirect dependencies ([dba90fc](https://github.com/cysp/terraform-provider-contentful/commit/dba90fccede5788dc763c28f826b5b9b9fd85c11))
* **deps:** bump indirect dependencies ([2deb85c](https://github.com/cysp/terraform-provider-contentful/commit/2deb85c96cef962b4c0a9eea92a50b169ad631eb))
* **deps:** bump indirect dependencies ([bdabe32](https://github.com/cysp/terraform-provider-contentful/commit/bdabe321f87775bc300358d969f40ab65d003a50))
* **deps:** bump indirect dependencies ([44997bf](https://github.com/cysp/terraform-provider-contentful/commit/44997bf775350299be4e90b33fc05183db5149ca))
* **deps:** bump indirect dependencies ([5e24f16](https://github.com/cysp/terraform-provider-contentful/commit/5e24f16f7927d946e9ecd2d411d770b83457e44b))
* **deps:** bump indirect dependencies ([1d724ec](https://github.com/cysp/terraform-provider-contentful/commit/1d724ec26c396b7b36a8c54cc1589f7f51edc5dc))
* **deps:** bump indirect dependencies ([03639ce](https://github.com/cysp/terraform-provider-contentful/commit/03639ceae9b74288169193f9ef3da199089d3449))
* **deps:** bump indirect dependencies ([8ad6c18](https://github.com/cysp/terraform-provider-contentful/commit/8ad6c18d20bc616e4b1985961e16fbe46de431fd))
* **deps:** bump indirect dependencies ([125fff6](https://github.com/cysp/terraform-provider-contentful/commit/125fff686aa04595c4871b0875da0c1a6aa3d6d9))
* **deps:** bump indirect dependencies ([f9eb4e2](https://github.com/cysp/terraform-provider-contentful/commit/f9eb4e2316f47d455183926fe7c904c0fc1e1a4b))
* **lint:** update golangci-lint ([f2be0d0](https://github.com/cysp/terraform-provider-contentful/commit/f2be0d09bce10094d4d35784199ba4c57385b490))

## [0.0.62](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.61...v0.0.62) (2026-08-02)


### Bug fixes

* **delivery-api-key:** round-trip environment absence ([054f031](https://github.com/cysp/terraform-provider-contentful/commit/054f031ee1694c5bd516a67d8db567b44fd618ec))
* **entry:** handle omitted response fields safely ([5a7ed4c](https://github.com/cysp/terraform-provider-contentful/commit/5a7ed4c99f7a72ba5b439d630fa348cfae1344e6))
* **environment-status:** publish converted state atomically ([b48a4fa](https://github.com/cysp/terraform-provider-contentful/commit/b48a4fa86e3c5c5b45957c387fd3dd001f7413fb))
* **provider:** make multipart imports transactional ([3684592](https://github.com/cysp/terraform-provider-contentful/commit/3684592d50c79c3910cf61dcc8a2e1900228b1e2))
* **provider:** reject invalid request list elements ([bbaedec](https://github.com/cysp/terraform-provider-contentful/commit/bbaedec882aea4bd678bc27163184b00a129d380))
* **schema:** validate configurable collection children ([7017cb8](https://github.com/cysp/terraform-provider-contentful/commit/7017cb89fbec979ab3b277492fd69a8705fa6547))
* **taxonomy:** stop after conversion errors ([c05bb54](https://github.com/cysp/terraform-provider-contentful/commit/c05bb5455938f8df10c21d681b72cf7b5804b28c))


### Refactoring

* **schema:** use framework state plan modifiers ([900aab1](https://github.com/cysp/terraform-provider-contentful/commit/900aab1d2b2654c96903043395b0b0b36bb7731d))
* **webhook:** consolidate response filter decoding ([b8db2b2](https://github.com/cysp/terraform-provider-contentful/commit/b8db2b27646800b763462223f0c1b0907f259e64))


### Maintenance

* **deps:** bump actions/checkout from 7.0.0 to 7.0.1 ([759c6e6](https://github.com/cysp/terraform-provider-contentful/commit/759c6e6a4eae1fefd9c607b06c375f91de536773))
* **deps:** bump chikachow/cyspbot-app-token-action ([52a524f](https://github.com/cysp/terraform-provider-contentful/commit/52a524f0bf4e916915952f19aecdd62a6f8a09a7))
* **deps:** bump github.com/go-faster/errors from 0.7.1 to 0.8.0 ([18a4e09](https://github.com/cysp/terraform-provider-contentful/commit/18a4e099717e4c0f49bd8b16382b2ed0730a0984))
* **deps:** bump golangci/golangci-lint-action from 9.2.1 to 9.3.0 ([fcc593f](https://github.com/cysp/terraform-provider-contentful/commit/fcc593f9f014272939676380a7e0eeb6474ce458))
* **deps:** bump indirect dependencies ([6888cf4](https://github.com/cysp/terraform-provider-contentful/commit/6888cf406c64de71d685cf562b3a4e35b84c0824))
* **deps:** bump indirect dependencies ([ed3e852](https://github.com/cysp/terraform-provider-contentful/commit/ed3e85288a2d6d1e9a36d82474256385ccf350f2))
* **deps:** bump indirect dependencies ([b67a0f2](https://github.com/cysp/terraform-provider-contentful/commit/b67a0f2a7864277be9c19f11424fcddcd91a437a))
* **deps:** bump indirect dependencies ([23b43c1](https://github.com/cysp/terraform-provider-contentful/commit/23b43c1799d109979a3d59e4d5f48c5f83489613))

## [0.0.61](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.60...v0.0.61) (2026-07-20)


### Features

* **contentful-management-go:** list organization teams ([aa4dd7e](https://github.com/cysp/terraform-provider-contentful/commit/aa4dd7e3697b139f24dbc64f2c5f8600ea6d82ce))
* **provider:** add organization teams data source ([74fbc40](https://github.com/cysp/terraform-provider-contentful/commit/74fbc40d5cb6f1fd4eedbf92f8a4b9db902d6843))


### Bug fixes

* **ci:** skip live acceptance without secrets ([f7029a9](https://github.com/cysp/terraform-provider-contentful/commit/f7029a93454aa8784295ed47bf21e5bff4746c07))


### Maintenance

* **deps:** bump indirect dependencies ([e0c40dc](https://github.com/cysp/terraform-provider-contentful/commit/e0c40dc961ffa0ad29a6352b2abe54caa100a081))

## [0.0.60](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.59...v0.0.60) (2026-07-19)


### Features

* **app-key:** manage caller-supplied public keys ([3e94362](https://github.com/cysp/terraform-provider-contentful/commit/3e94362eec483395ff1f0e71bbf8deb28d94d9b3))
* **contentful-management-go:** add app key API ([578e195](https://github.com/cysp/terraform-provider-contentful/commit/578e195b2b13481637a4b28f481ea0dbffefcf54))


### Bug fixes

* **app-key:** align encoding and deletion verification ([75e837d](https://github.com/cysp/terraform-provider-contentful/commit/75e837da6114b0a90bee586801d1d98230d59bdd))


### Refactoring

* **app-key:** address final review findings ([1d83e55](https://github.com/cysp/terraform-provider-contentful/commit/1d83e555b64c993301645de227641e1795275613))
* **contentful-management-go:** remove generated app keys ([e27a6bd](https://github.com/cysp/terraform-provider-contentful/commit/e27a6bdd68c8f88ddf340f8abc67215cd3275b5c))
* **contentful-management-go:** simplify app key mock ([c42c465](https://github.com/cysp/terraform-provider-contentful/commit/c42c4650ec99a7073f80c7ba57d8d15f5c092255))


### Maintenance

* **deps:** bump actions/setup-go from 6.5.0 to 7.0.0 ([0a72a13](https://github.com/cysp/terraform-provider-contentful/commit/0a72a13ccd69909461ce70eb012c11a23a141c02))
* **deps:** bump indirect dependencies ([78d278e](https://github.com/cysp/terraform-provider-contentful/commit/78d278e5c993dbd777db36345a84fe47df0ddbba))

## [0.0.59](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.58...v0.0.59) (2026-07-12)


### Features

* **contentful-management-go:** add taxonomy entity management ([7853f5c](https://github.com/cysp/terraform-provider-contentful/commit/7853f5c96fb340485c90ad2ebceff8f1196a153e))
* **provider:** add taxonomy entity resources ([9db0fa6](https://github.com/cysp/terraform-provider-contentful/commit/9db0fa65d3ab9370ebbba9e2e8a650d6fef7c75f))


### Bug fixes

* **contentful-management-go/testing:** match content type metadata semantics ([98a2d08](https://github.com/cysp/terraform-provider-contentful/commit/98a2d0839731fe8668f29ff9d8769217090cced3))
* **contentful-management-go/testing:** match content type publication lifecycle ([6c6f67c](https://github.com/cysp/terraform-provider-contentful/commit/6c6f67c0f430a820a3601b2429a3e7050a31df6d))
* **contentful-management-go/testing:** match editor interface lifecycle ([f8413a0](https://github.com/cysp/terraform-provider-contentful/commit/f8413a051d2bdf8b7f61ab59f5264c90501f4427))
* **contentful-management-go/testing:** validate content type pagination ([32251f7](https://github.com/cysp/terraform-provider-contentful/commit/32251f71c8f0b21c4ad215d6151d6d8475602599))
* **provider:** preserve configured taxonomy label maps ([5b42168](https://github.com/cysp/terraform-provider-contentful/commit/5b42168850356ed97c82aa3ae9f57c360e164460))
* **provider:** reconcile content type metadata plans ([01baaa3](https://github.com/cysp/terraform-provider-contentful/commit/01baaa393e18c487703d043b5c48e16715d755c6))


### Tests

* **provider:** cover content type metadata serialization ([95fb394](https://github.com/cysp/terraform-provider-contentful/commit/95fb394ca84d6b87d5b6e7dfd9e68fc9b0912619))
* **provider:** deduplicate metadata removal fixture ([187ed88](https://github.com/cysp/terraform-provider-contentful/commit/187ed88f072b13cc6ae4927d173a07d7fde4c77f))
* **provider:** improve test coverage ([ae9fd0e](https://github.com/cysp/terraform-provider-contentful/commit/ae9fd0ee614b7fe1cdaa317f0864b3062ce41407))
* **provider:** verify metadata plan reconciliation ([7faa4fd](https://github.com/cysp/terraform-provider-contentful/commit/7faa4fddf5921073ec6c391cf301bb4100b3b776))
* **taxonomy:** exercise lifecycle and failure semantics ([eada47e](https://github.com/cysp/terraform-provider-contentful/commit/eada47e3b1d3ca3a50474e4c8be30d1bcb3552a5))


### Maintenance

* **deps:** bump actions/attest-build-provenance from 4.1.0 to 4.1.1 ([ecfe748](https://github.com/cysp/terraform-provider-contentful/commit/ecfe7480e210b1a85250022e5dda252cd38c0168))
* **deps:** bump chikachow/cyspbot-app-token-action from 0.0.5 to 0.0.6 ([e538d50](https://github.com/cysp/terraform-provider-contentful/commit/e538d50cb84c13cb94758d9fa404000b9a501b27))
* **deps:** bump chikachow/cyspbot-app-token-action from 0.0.6 to 0.0.8 ([34f53e6](https://github.com/cysp/terraform-provider-contentful/commit/34f53e66215a12f35d1d392a8afb51b1bfea3060))
* **deps:** bump chikachow/cyspbot-app-token-action from 0.0.8 to 0.0.9 ([1d5960b](https://github.com/cysp/terraform-provider-contentful/commit/1d5960b8e6290e376ff3e855025411cd2fa0e99e))
* **deps:** bump github.com/ogen-go/ogen from 1.22.0 to 1.23.0 ([221e9ea](https://github.com/cysp/terraform-provider-contentful/commit/221e9ea33756961f9fe41dee90654f498a266906))
* **deps:** bump goreleaser/goreleaser-action from 7.2.2 to 7.2.3 ([6f01b10](https://github.com/cysp/terraform-provider-contentful/commit/6f01b1029294aaec0d85e22ae1b6ccc11dc23fde))
* **deps:** bump indirect dependencies ([f9a5ce4](https://github.com/cysp/terraform-provider-contentful/commit/f9a5ce4461a5a61e0f097ae1ada15be9347540d9))
* **deps:** bump indirect dependencies ([c560590](https://github.com/cysp/terraform-provider-contentful/commit/c56059003aebf0ac16104900e98c5531cf56b6b7))

## [0.0.58](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.57...v0.0.58) (2026-06-28)


### Refactoring

* **contentful-management:** normalize response content types ([6399537](https://github.com/cysp/terraform-provider-contentful/commit/6399537f0283b1689d66c2e4578800cf9ffeb591))


### Maintenance

* **deps:** bump actions/setup-go from 6.4.0 to 6.5.0 ([60848ad](https://github.com/cysp/terraform-provider-contentful/commit/60848ad2bca555e69656d95420ded254a821f012))
* **deps:** bump chikachow/cyspbot-app-token-action from 0.0.4 to 0.0.5 ([3bb0034](https://github.com/cysp/terraform-provider-contentful/commit/3bb00349c50320b69c6c12f3d3979e79bfc1c55a))
* **deps:** bump github.com/ogen-go/ogen from 1.20.3 to 1.22.0 ([cf5e7ea](https://github.com/cysp/terraform-provider-contentful/commit/cf5e7ea6b1aaa589c0c77767b8de420f8071c2eb))
* **deps:** bump indirect dependencies ([c355982](https://github.com/cysp/terraform-provider-contentful/commit/c35598266ff1d8c459c6290b53cb5e1ea5482f3c))
* **deps:** bump indirect dependencies ([7991cf6](https://github.com/cysp/terraform-provider-contentful/commit/7991cf63c369ff1f73788081a295f4c535105c27))

## [0.0.57](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.56...v0.0.57) (2026-06-20)


### Features

* **contentful-management-go:** support application/json team responses ([ef1ff96](https://github.com/cysp/terraform-provider-contentful/commit/ef1ff96198126b0a813f1548bdae1608ff6c5bee))


### Maintenance

* **deps:** bump actions/checkout from 6.0.3 to 7.0.0 ([2e79773](https://github.com/cysp/terraform-provider-contentful/commit/2e79773b672b802398404a0adc2308e34f8eadc6))
* **deps:** bump codecov/codecov-action from 6.0.1 to 7.0.0 ([0615c9a](https://github.com/cysp/terraform-provider-contentful/commit/0615c9a6a4b5e7ca39010e2b58d6676238e5da86))
* **deps:** bump golang.org/x/sync from 0.20.0 to 0.21.0 ([64eab3a](https://github.com/cysp/terraform-provider-contentful/commit/64eab3ab376706a9f2b89ad312fddadbcbe39d55))
* **deps:** bump indirect dependencies ([1adad29](https://github.com/cysp/terraform-provider-contentful/commit/1adad293414ecfcdb9b22d17b8b15f72e6222861))
* **deps:** bump indirect dependencies ([00eaf56](https://github.com/cysp/terraform-provider-contentful/commit/00eaf5635ec272a379105c83b36a74a437775f82))

## [0.0.56](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.55...v0.0.56) (2026-06-08)


### Continuous integration

* **golangci:** update lint binary ([25b333b](https://github.com/cysp/terraform-provider-contentful/commit/25b333b9e35c80316027b525a48ea48e8b81525b))


### Tests

* **provider/entry:** cover localised entry fields ([fa7824b](https://github.com/cysp/terraform-provider-contentful/commit/fa7824b4fd70b58e974d70aa4e9d915d3a4412cb))


### Maintenance

* **.github/workflows:** remove step-security harden-runner ([5ad6b92](https://github.com/cysp/terraform-provider-contentful/commit/5ad6b92445e77a91c0ff6503b3cd920ac05c4fe2))
* **.github/workflows:** use cyspbot-action for dependency updates ([432f369](https://github.com/cysp/terraform-provider-contentful/commit/432f369d5db5f5cf897abcfb8beb927e233c2a6e))
* **deps:** bump actions/checkout from 6.0.2 to 6.0.3 ([b07bfcd](https://github.com/cysp/terraform-provider-contentful/commit/b07bfcd5109d9c76a5a333d380d7ec71d980a237))
* **deps:** bump actions/create-github-app-token from 3.1.1 to 3.2.0 ([bf4d352](https://github.com/cysp/terraform-provider-contentful/commit/bf4d352830a51e861ca2c7855dfdf2fc10f12c9f))
* **deps:** bump chikachow/cyspbot-app-token-action from 0.0.3 to 0.0.4 ([ce45b12](https://github.com/cysp/terraform-provider-contentful/commit/ce45b12b8a8916a5f5ed526b67fed638f9c91920))
* **deps:** bump codecov/codecov-action from 6.0.0 to 6.0.1 ([7cbada9](https://github.com/cysp/terraform-provider-contentful/commit/7cbada9814f14172a08319b86202fbea66e566a8))
* **deps:** bump golangci/golangci-lint-action from 9.2.0 to 9.2.1 ([941f600](https://github.com/cysp/terraform-provider-contentful/commit/941f600db0e95bbd2eec960e0ce6c38a210db452))
* **deps:** bump goreleaser/goreleaser-action from 7.2.1 to 7.2.2 ([f543103](https://github.com/cysp/terraform-provider-contentful/commit/f543103a165eede1a64d40bf8f4eff81239da7da))
* **deps:** bump hashicorp/setup-terraform from 4.0.0 to 4.0.1 ([aa18ea0](https://github.com/cysp/terraform-provider-contentful/commit/aa18ea0b867d57a83e4617ec49cf738ff5c64c53))
* **deps:** bump indirect dependencies ([0e3c81f](https://github.com/cysp/terraform-provider-contentful/commit/0e3c81fa812da28b0a4578e66e7f941ef8c5d353))
* **deps:** bump indirect dependencies ([088f50f](https://github.com/cysp/terraform-provider-contentful/commit/088f50fd81cf8a93cd83e528d5a38d99c24716a8))
* **deps:** bump indirect dependencies ([774c273](https://github.com/cysp/terraform-provider-contentful/commit/774c27322b048c1fbbf27cfbf9e657f9fefd2421))
* **deps:** bump indirect dependencies ([e33756b](https://github.com/cysp/terraform-provider-contentful/commit/e33756b5ddfb99aff6f917b935ea1295cfd7717f))
* **deps:** bump indirect dependencies ([5d5fd99](https://github.com/cysp/terraform-provider-contentful/commit/5d5fd99e0cf696ba64bafb5bde31c46218640dd1))
* **deps:** bump indirect dependencies ([ac780aa](https://github.com/cysp/terraform-provider-contentful/commit/ac780aa63df69232ab19208957afa145939fc729))
* **deps:** bump indirect dependencies ([b09fb31](https://github.com/cysp/terraform-provider-contentful/commit/b09fb312b159428c4cfd441b4611b1d4bb5908ff))
* **deps:** bump indirect dependencies ([612a159](https://github.com/cysp/terraform-provider-contentful/commit/612a159efac5172c0f99ffc48794718931fa119c))
* **deps:** bump step-security/harden-runner from 2.19.1 to 2.19.3 ([b924d69](https://github.com/cysp/terraform-provider-contentful/commit/b924d69eeca46b3cf72c129e964a63e5daf21038))
* **github/workflows:** update cyspbot action owner ([8ee88d0](https://github.com/cysp/terraform-provider-contentful/commit/8ee88d05ac4bfa39a2f3b0206206e8c5acd094d9))
* **github/workflows:** update cyspbot app token action ([6ee0b33](https://github.com/cysp/terraform-provider-contentful/commit/6ee0b3366658c212a19c9d23b93da5cc6db839d9))

## [0.0.55](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.54...v0.0.55) (2026-05-10)


### Bug fixes

* **provider:** include null timeouts in list resources responses ([de327e9](https://github.com/cysp/terraform-provider-contentful/commit/de327e9151a312d647038d78cae260afddaafce4))
* **provider:** paginate list resource results ([e963702](https://github.com/cysp/terraform-provider-contentful/commit/e963702a235fde89ed4b0ea8f396499f0463cd1b))


### Tests

* **contentful-management-go/testing:** use localised entry field values ([55a6519](https://github.com/cysp/terraform-provider-contentful/commit/55a651963f58713bcee36b116cfadcb3c7c1aa7b))
* **provider:** cover query configuration generation ([67b9f1a](https://github.com/cysp/terraform-provider-contentful/commit/67b9f1ab3053662c2868f5a22fdb4c033298b6d0))


### Refactoring

* **provider:** extract a common implementation of list resource collection pagination ([ed706cb](https://github.com/cysp/terraform-provider-contentful/commit/ed706cb9de07690b1ebec0856b25b1d6588b4db7))


### Maintenance

* **deps:** bump indirect dependencies ([5c4d153](https://github.com/cysp/terraform-provider-contentful/commit/5c4d153c29f6a4b4a9f7ace3af7160bd36f6e35e))
* **deps:** bump indirect dependencies ([2c4e2b4](https://github.com/cysp/terraform-provider-contentful/commit/2c4e2b452703df81e360f00a6de4f92bf4a4b6c8))
* **deps:** bump indirect dependencies ([8ac0b93](https://github.com/cysp/terraform-provider-contentful/commit/8ac0b9320362ecdd9ff1acaf8edf64e68f138f6d))
* **deps:** bump indirect dependencies ([7aa5982](https://github.com/cysp/terraform-provider-contentful/commit/7aa598246b4f3f1d9690e0f617a6669c1a83f81d))
* **deps:** bump indirect dependencies ([1a4a43d](https://github.com/cysp/terraform-provider-contentful/commit/1a4a43da646e51a766b2e143515091b3f44c9151))
* **deps:** bump step-security/harden-runner from 2.19.0 to 2.19.1 ([17ff463](https://github.com/cysp/terraform-provider-contentful/commit/17ff4636cf510820549449d8540383a360ef8fff))
* **lint:** update golangci-lint ([cfee927](https://github.com/cysp/terraform-provider-contentful/commit/cfee927d771e901ae6b09ce1379cdad67916d8e2))

## [0.0.54](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.53...v0.0.54) (2026-05-01)


### Features

* **provider:** apply a small minimum duration to resource timeouts read from state ([91543a3](https://github.com/cysp/terraform-provider-contentful/commit/91543a32a674c4bf33ca386a8a3a02e3dabada91))


### Bug fixes

* **provider/preview_api_key:** report failure to retrieve preview api keys ([d0fde8c](https://github.com/cysp/terraform-provider-contentful/commit/d0fde8cc29bd5b4e4e78fa6dc380bda3a53924a8))


### Maintenance

* **deps:** bump github.com/hashicorp/terraform-plugin-testing ([6a7e4ae](https://github.com/cysp/terraform-provider-contentful/commit/6a7e4ae17a9b3c8343ccd717c07fce935f541974))
* **deps:** bump goreleaser/goreleaser-action from 7.1.0 to 7.2.1 ([968a0ba](https://github.com/cysp/terraform-provider-contentful/commit/968a0bad81d5beac231d68758b3461af2b6bc26d))
* **deps:** bump indirect dependencies ([6766022](https://github.com/cysp/terraform-provider-contentful/commit/6766022a555f898b809dbcebfb0a9eb9727b0998))
* **deps:** bump indirect dependencies ([cedb225](https://github.com/cysp/terraform-provider-contentful/commit/cedb225bf913dfe38b0ad54a658e96dc0613068b))
* **deps:** bump indirect dependencies ([eb41bbe](https://github.com/cysp/terraform-provider-contentful/commit/eb41bbee6559a990305090ee8cc6911702af4ad7))
* **deps:** bump pgregory.net/rapid from 1.2.0 to 1.3.0 ([c4b3990](https://github.com/cysp/terraform-provider-contentful/commit/c4b3990c535410ff106d38955ded42a4868c1ce4))

## [0.0.53](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.52...v0.0.53) (2026-04-24)


### Features

* **contentful-management-go/testing:** default to a 5/s rate limit in tests ([7b5c6d5](https://github.com/cysp/terraform-provider-contentful/commit/7b5c6d53ab45f4582071295e9cc04a9ce381ca16))
* **contentful-management-go/testing:** implement rate limiting ([b5a6c79](https://github.com/cysp/terraform-provider-contentful/commit/b5a6c797cad6aa63ce4eed86e400840122463f30))
* **provider/app_definition:** implement timeouts ([93ec84a](https://github.com/cysp/terraform-provider-contentful/commit/93ec84aad8e2d1633aa27322f7f3cdb639291bfe))
* **provider/app_installation:** implement timeouts ([52a9d98](https://github.com/cysp/terraform-provider-contentful/commit/52a9d986fb7ab6f5ca1fb7f8f5d3d82a5bb0c13d))
* **provider/app_signing_secret:** implement timeouts ([e75ab02](https://github.com/cysp/terraform-provider-contentful/commit/e75ab02b0760d98e880674d45f5bdb349384005d))
* **provider/content_type:** implement timeouts ([0a73ba3](https://github.com/cysp/terraform-provider-contentful/commit/0a73ba3697a30c283d61e8c022d33964d6770995))
* **provider/delivery_api_key:** implement timeouts ([e21806f](https://github.com/cysp/terraform-provider-contentful/commit/e21806f20eb9d20707011eeb08aad966cc81ee79))
* **provider/editor_interface:** implement timeouts ([a97351b](https://github.com/cysp/terraform-provider-contentful/commit/a97351bc97c8750d3505d2ac33f01aea0203be7a))
* **provider/entry:** implement timeouts ([95709b6](https://github.com/cysp/terraform-provider-contentful/commit/95709b6f24f17194de83c3958afbb8e025c588b7))
* **provider/environment_alias:** implement timeouts ([b4cf570](https://github.com/cysp/terraform-provider-contentful/commit/b4cf57031033da6bd7705dd2540d83580c53d6e4))
* **provider/environment_status_ready:** implement timeouts ([3c10931](https://github.com/cysp/terraform-provider-contentful/commit/3c10931a0a2dda7fe6eaeb6f8a2b1e3bf1add9d4))
* **provider/environment:** implement timeouts ([36358a3](https://github.com/cysp/terraform-provider-contentful/commit/36358a357b8790df921d0ee68f66156f613a2b74))
* **provider/extension:** implement timeouts ([dc43678](https://github.com/cysp/terraform-provider-contentful/commit/dc436784774de3af91504cfe6ba5b08deeeb3cdb))
* **provider/personal_access_token:** implement timeouts ([c1c9f84](https://github.com/cysp/terraform-provider-contentful/commit/c1c9f849f74caa4cd6bb65259d4022703c44283b))
* **provider/preview_api_key:** implement timeouts ([48e3e5e](https://github.com/cysp/terraform-provider-contentful/commit/48e3e5e05dac60c1210a8d156e3d97e3529e2589))
* **provider/resource_provider:** implement timeouts ([2a941d2](https://github.com/cysp/terraform-provider-contentful/commit/2a941d295d8cbb9526d378d3ba4a3bb6e82bee31))
* **provider/resource_type:** implement timeouts ([8e2d302](https://github.com/cysp/terraform-provider-contentful/commit/8e2d3027b23aa16be27d02464fac0ab79f1a9dd9))
* **provider/role:** implement timeouts ([5fc86e7](https://github.com/cysp/terraform-provider-contentful/commit/5fc86e7816c6baa1652814148ea6d33125892aeb))
* **provider/space_enablements:** implement timeouts ([0c288de](https://github.com/cysp/terraform-provider-contentful/commit/0c288ded4835cfe03d2fa500d21afecd8a1fc28a))
* **provider/tag:** implement timeouts ([bf514fb](https://github.com/cysp/terraform-provider-contentful/commit/bf514fb62fc057e26190fad4425c9a35c865a162))
* **provider/team_space_membership:** implement timeouts ([6d2c74f](https://github.com/cysp/terraform-provider-contentful/commit/6d2c74ff2cc40f099c0543aac90b0a49f354ed29))
* **provider/team:** implement timeouts ([59ffc00](https://github.com/cysp/terraform-provider-contentful/commit/59ffc00d6c2dccf66ab6162360e03f83a82a5eb9))
* **provider/webhook:** implement timeouts ([887a90a](https://github.com/cysp/terraform-provider-contentful/commit/887a90a9e4cbe4520bf796f7ff62ffa84966edfc))
* **provider:** respect contentful rate limit headers ([b287a17](https://github.com/cysp/terraform-provider-contentful/commit/b287a175b24c2a35a34a14c6f1830396bc625601))


### Tests

* **provider:** parallelise acceptance tests when mocked ([0e53fee](https://github.com/cysp/terraform-provider-contentful/commit/0e53feeb7ef3e593914cb4f1d82caa80d4f23e9f))


### Refactoring

* **contentful-management-go:** loosen resource-link modelling to not require discrimination ([3ad3574](https://github.com/cysp/terraform-provider-contentful/commit/3ad3574df9f8116941b0674cd0d81c601530ac85))
* modernise for go 1.26 ([47edccf](https://github.com/cysp/terraform-provider-contentful/commit/47edccf43c0f17dce9f5cd1fd6756b8fac6e22a3))
* **provider:** add timeouts framework ([8369fe7](https://github.com/cysp/terraform-provider-contentful/commit/8369fe7074f4335c5635632540357962807230f9))
* **provider:** allow infinite retries, rely on resource timeouts ([07fba1f](https://github.com/cysp/terraform-provider-contentful/commit/07fba1fd5b8e65815af02a53285903f4aff2cbd4))


### Maintenance

* apply security best practices ([98c0f01](https://github.com/cysp/terraform-provider-contentful/commit/98c0f01f0d03378e5ba416e46ab6663f18455835))
* **deps:** bump actions/attest-build-provenance from 3.2.0 to 4.1.0 ([c97978f](https://github.com/cysp/terraform-provider-contentful/commit/c97978ffea856b9f6f74e5f1e0f4c32131123f6f))
* **deps:** bump actions/create-github-app-token from 2.2.1 to 3.0.0 ([c4f1f1d](https://github.com/cysp/terraform-provider-contentful/commit/c4f1f1d09c5872d718fa512b17f6762ee597cf02))
* **deps:** bump actions/create-github-app-token from 3.0.0 to 3.1.1 ([b51e194](https://github.com/cysp/terraform-provider-contentful/commit/b51e194177c53eb488e7862c6aee1e0b1efc5d47))
* **deps:** bump actions/setup-go from 6.2.0 to 6.3.0 ([8d8892b](https://github.com/cysp/terraform-provider-contentful/commit/8d8892b9b3de5899ed39e5d5bddad7c3a0c9254c))
* **deps:** bump actions/setup-go from 6.3.0 to 6.4.0 ([9296882](https://github.com/cysp/terraform-provider-contentful/commit/929688250642cb36c49045bcffd4f4f79c4d6e71))
* **deps:** bump codecov/codecov-action from 5.5.2 to 5.5.3 ([5771568](https://github.com/cysp/terraform-provider-contentful/commit/5771568b14728637bf8ba4c62bfd4a4ae53c443f))
* **deps:** bump codecov/codecov-action from 5.5.3 to 6.0.0 ([86a3989](https://github.com/cysp/terraform-provider-contentful/commit/86a3989595d9e259d0a0d463bcffdb409ea89a68))
* **deps:** bump crazy-max/ghaction-import-gpg from 6.3.0 to 7.0.0 ([9eda47f](https://github.com/cysp/terraform-provider-contentful/commit/9eda47ffa7466dccb1083c18b0c8e03342a89b27))
* **deps:** bump github.com/hashicorp/terraform-plugin-docs ([aa8d75d](https://github.com/cysp/terraform-provider-contentful/commit/aa8d75d112680054273f8dc7bc3e77b479abc900))
* **deps:** bump github.com/hashicorp/terraform-plugin-framework ([334b677](https://github.com/cysp/terraform-provider-contentful/commit/334b677b7857c7a15c4be8a74c646007ec5f2db1))
* **deps:** bump github.com/hashicorp/terraform-plugin-framework ([3d62481](https://github.com/cysp/terraform-provider-contentful/commit/3d62481cc84d20c3115a3320f42ef0d07b8a1560))
* **deps:** bump github.com/hashicorp/terraform-plugin-go ([2a6d2a5](https://github.com/cysp/terraform-provider-contentful/commit/2a6d2a59a7f1f5f20c2d66856bd043867f24e4d6))
* **deps:** bump github.com/ogen-go/ogen from 1.17.0 to 1.19.0 ([dd7b6eb](https://github.com/cysp/terraform-provider-contentful/commit/dd7b6ebc816cb858bad3443c911911e70213a8c2))
* **deps:** bump github.com/ogen-go/ogen from 1.19.0 to 1.20.0 ([4341848](https://github.com/cysp/terraform-provider-contentful/commit/434184857e7d91a2176bfaaddc31dba7d0f9ed3e))
* **deps:** bump github.com/ogen-go/ogen from 1.20.0 to 1.20.1 ([2897c00](https://github.com/cysp/terraform-provider-contentful/commit/2897c00b79a3a05cc9cf71c5ffbf222431be8186))
* **deps:** bump github.com/ogen-go/ogen from 1.20.1 to 1.20.2 ([18c1c03](https://github.com/cysp/terraform-provider-contentful/commit/18c1c03b3159beed32536a8c6eecef7e97627e4b))
* **deps:** bump github.com/ogen-go/ogen from 1.20.2 to 1.20.3 ([8dc34a4](https://github.com/cysp/terraform-provider-contentful/commit/8dc34a4d39431e60a669a27a4b56178daac3b617))
* **deps:** bump go to 1.26 ([d340b65](https://github.com/cysp/terraform-provider-contentful/commit/d340b65a335d6c8a13a955445ef82b2fa79c1cba))
* **deps:** bump golang.org/x/sync from 0.19.0 to 0.20.0 ([ffd9baf](https://github.com/cysp/terraform-provider-contentful/commit/ffd9baf834216561bba1152ea96859f150b18478))
* **deps:** bump goreleaser/goreleaser-action from 6.4.0 to 7.0.0 ([1c203bb](https://github.com/cysp/terraform-provider-contentful/commit/1c203bbb1c6720a1859eb5138828a487b23fa3c5))
* **deps:** bump goreleaser/goreleaser-action from 7.0.0 to 7.1.0 ([1939c35](https://github.com/cysp/terraform-provider-contentful/commit/1939c3528ea4231c801a94e4639f05f70b34cbfe))
* **deps:** bump hashicorp/setup-terraform from 3.1.2 to 4.0.0 ([73be8ce](https://github.com/cysp/terraform-provider-contentful/commit/73be8ceabb1e09eb7594f6d38f369f43b7ef739b))
* **deps:** bump indirect dependencies ([5af8488](https://github.com/cysp/terraform-provider-contentful/commit/5af8488338ceb911544df9888ac1ee38a796a10f))
* **deps:** bump indirect dependencies ([72f1edb](https://github.com/cysp/terraform-provider-contentful/commit/72f1edb293175ba79be1dcba848f4d6eb6874023))
* **deps:** bump indirect dependencies ([9dd7b6f](https://github.com/cysp/terraform-provider-contentful/commit/9dd7b6f5b4d5e0b2f4c960510e354783384de3e1))
* **deps:** bump indirect dependencies ([3ea28c4](https://github.com/cysp/terraform-provider-contentful/commit/3ea28c47eba28cfe2bfa631cbf85f838da2cd898))
* **deps:** bump indirect dependencies ([ba9f8f8](https://github.com/cysp/terraform-provider-contentful/commit/ba9f8f871285ff841cecb8c840eb5a9593da1980))
* **deps:** bump indirect dependencies ([d25572a](https://github.com/cysp/terraform-provider-contentful/commit/d25572a79486d05bd9f183a04abd017f541fd16e))
* **deps:** bump indirect dependencies ([1f066ca](https://github.com/cysp/terraform-provider-contentful/commit/1f066ca2b1f0c112ebc8767f68387a580567ebc6))
* **deps:** bump indirect dependencies ([9726565](https://github.com/cysp/terraform-provider-contentful/commit/972656543ffe7f52b0a6add7d164dacaed5d87f5))
* **deps:** bump indirect dependencies ([762d666](https://github.com/cysp/terraform-provider-contentful/commit/762d666cbd5d48bb99c04abbd97fc59f7c5a1e22))
* **deps:** bump indirect dependencies ([d2281f2](https://github.com/cysp/terraform-provider-contentful/commit/d2281f27fa67761f50e1d44f5ad63434bb0038a1))
* **deps:** bump indirect dependencies ([addf921](https://github.com/cysp/terraform-provider-contentful/commit/addf921604565127a059a9b533b4444e75283a41))
* **deps:** bump indirect dependencies ([56bf2ed](https://github.com/cysp/terraform-provider-contentful/commit/56bf2ed810d61a1420b675ed2aaf6291183a64a1))
* **deps:** bump indirect dependencies ([7cfcb04](https://github.com/cysp/terraform-provider-contentful/commit/7cfcb04069239db64ed355aaa09179d9e7a94c77))
* **deps:** bump indirect dependencies ([0318a71](https://github.com/cysp/terraform-provider-contentful/commit/0318a71f920ec16a14793106aee777572685ba0f))
* **deps:** bump indirect dependencies ([898cd0c](https://github.com/cysp/terraform-provider-contentful/commit/898cd0c02ac23f238900b7c2fcd06ede054bd28d))
* **deps:** bump indirect dependencies ([511d304](https://github.com/cysp/terraform-provider-contentful/commit/511d30451eaec124adcfa71e11cedf134f87db32))
* **deps:** bump peter-evans/create-pull-request from 8.1.0 to 8.1.1 ([c2ccab2](https://github.com/cysp/terraform-provider-contentful/commit/c2ccab27a7a071ad32e1ae711b1467f949e817c7))
* **deps:** bump step-security/harden-runner from 2.16.0 to 2.16.1 ([8807d28](https://github.com/cysp/terraform-provider-contentful/commit/8807d28dd9ee90f49397fa53daa6f1e83bf3ad8e))
* **deps:** bump step-security/harden-runner from 2.16.1 to 2.18.0 ([57e0265](https://github.com/cysp/terraform-provider-contentful/commit/57e02654433764bcd9b244aaf5c2db93bb53f4d0))
* **deps:** bump step-security/harden-runner from 2.18.0 to 2.19.0 ([8176d57](https://github.com/cysp/terraform-provider-contentful/commit/8176d57f286d1133859978175a90ec17d38da304))
* **github/workflows:** allow queuing of testacc jobs ([0eee50f](https://github.com/cysp/terraform-provider-contentful/commit/0eee50f31e0bdb9cf60279244dbab7145da16554))
* **github/workflows:** bump golangci-lint to v2.9.0 ([55135e7](https://github.com/cysp/terraform-provider-contentful/commit/55135e70ce20342f38fc34c7c836c4c5d5d33d56))

## [0.0.52](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.51...v0.0.52) (2026-02-16)


### Features

* **provider/environment:** expose environment status ([60a33e6](https://github.com/cysp/terraform-provider-contentful/commit/60a33e6134acc8307e21ca87535057d4c4c88a66))
* **provider/environment:** introduce a data source which can be used to wait for an environment to be ready ([476dd3c](https://github.com/cysp/terraform-provider-contentful/commit/476dd3c45d6efbfb98e79c3335de8d56ce74e05a))


### Bug fixes

* **provider/app_signing_secret:** use correct log identifiers ([b510d4b](https://github.com/cysp/terraform-provider-contentful/commit/b510d4b5954eab155a3927f34aa24f0dfe581c06))


### Documentation

* create readme ([a3e183f](https://github.com/cysp/terraform-provider-contentful/commit/a3e183fcd590aeb69dc4d4aab49f5343557df4d8))
* update overview description ([2e55d30](https://github.com/cysp/terraform-provider-contentful/commit/2e55d30bbe464fdd082fab691d9b4e2f31d2c90a))


### Refactoring

* **contentful-management-go:** require environment statuses ([418051a](https://github.com/cysp/terraform-provider-contentful/commit/418051a9a4f14c0c51167f8ee2cab93032f4bec0))


### Maintenance

* **deps:** bump indirect dependencies ([b400cae](https://github.com/cysp/terraform-provider-contentful/commit/b400caeffdddca91413cfdc7db15fd8803854a13))
* **deps:** bump indirect dependencies ([9a89b08](https://github.com/cysp/terraform-provider-contentful/commit/9a89b087fcec4f6d0ed74948e049213fb73d05ea))
* **deps:** bump indirect dependencies ([ef9a0ee](https://github.com/cysp/terraform-provider-contentful/commit/ef9a0ee02d614bf0ae8ab4b94fbb450fcbbffd3c))
* **deps:** bump indirect dependencies ([61c2d90](https://github.com/cysp/terraform-provider-contentful/commit/61c2d90733155df8741d48ffb5ac0ef53ebfeaa3))
* **deps:** bump indirect dependencies ([4f24b9b](https://github.com/cysp/terraform-provider-contentful/commit/4f24b9b41062b67b6b093297833ef8e56f31819a))
* **deps:** bump indirect dependencies ([3e74fbc](https://github.com/cysp/terraform-provider-contentful/commit/3e74fbcbcbfb30c6ec28e41aa3da053099e8ff39))

## [0.0.51](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.50...v0.0.51) (2026-02-01)


### Bug fixes

* **provider/content-type:** preserve null metadata annotations ([a90a9d2](https://github.com/cysp/terraform-provider-contentful/commit/a90a9d207dfaeda57b13bcd2da9e156656ae5590))


### Tests

* **contentful-management-go:** refactor integration test to use local test server ([5774d25](https://github.com/cysp/terraform-provider-contentful/commit/5774d25acba150fdbfd3459f3af402090ae2acec))
* **provider/content-type:** test round-tripping content-type model ([e5138fb](https://github.com/cysp/terraform-provider-contentful/commit/e5138fb556771ced277b92cda9829605814b42b4))
* **provider:** extract useful test data generators ([ba8be4b](https://github.com/cysp/terraform-provider-contentful/commit/ba8be4bf449c71d3941d9f86026c27289fa94cec))
* **provider:** organise entry test data ([ec4fad6](https://github.com/cysp/terraform-provider-contentful/commit/ec4fad6b991bc61fffcab51e722cf1e2b6bac73a))


### Refactoring

* **contentful-management-go:** remove unused created-at and updated-at timestamp fields ([4036ad5](https://github.com/cysp/terraform-provider-contentful/commit/4036ad597c6ab6f1ac7fdaae24905887f18c0512))
* **provider:** prioritise injected configuration ([ef0b83f](https://github.com/cysp/terraform-provider-contentful/commit/ef0b83f4aae30bc84785a15c258ffb0bea7881af))


### Maintenance

* **deps:** bump actions/attest-build-provenance from 3.1.0 to 3.2.0 ([413d59f](https://github.com/cysp/terraform-provider-contentful/commit/413d59fb245450c96034865b2df482a4ba19af02))
* **deps:** bump actions/checkout from 6.0.1 to 6.0.2 ([b1e3e92](https://github.com/cysp/terraform-provider-contentful/commit/b1e3e9243cf4303184444ae1999e55e98c1cd1cc))
* **deps:** bump actions/setup-go from 6.1.0 to 6.2.0 ([7165c02](https://github.com/cysp/terraform-provider-contentful/commit/7165c025cc2e9ab68f08e161d95c76212332c435))
* **deps:** bump indirect dependencies ([a0a1d16](https://github.com/cysp/terraform-provider-contentful/commit/a0a1d16163d00b527e553a6516daf760d508aa4d))
* **deps:** bump indirect dependencies ([f5aa296](https://github.com/cysp/terraform-provider-contentful/commit/f5aa296c575d692da2bdedb9bc4b0ffd9f02b33d))
* **deps:** bump indirect dependencies ([a97a436](https://github.com/cysp/terraform-provider-contentful/commit/a97a4364ed578c1b429d0b62dfe3e56b44a2fed1))
* **deps:** bump indirect dependencies ([8f9adfe](https://github.com/cysp/terraform-provider-contentful/commit/8f9adfe3cc52e8036a460efe8808c93addeeeb88))
* **deps:** bump indirect dependencies ([647eb47](https://github.com/cysp/terraform-provider-contentful/commit/647eb4786ffbd943ef410175173aa3a5774514ed))
* **deps:** bump peter-evans/create-pull-request from 8.0.0 to 8.1.0 ([20ab164](https://github.com/cysp/terraform-provider-contentful/commit/20ab1644aab860e0836b2241a5dcc3a99e374778))
* **deps:** use go 1.25 ([9cbf246](https://github.com/cysp/terraform-provider-contentful/commit/9cbf246555453f1d641f87990d5e782669e9971d))
* **github/workflows:** bump golangci-lint to v2.7.2 ([dd07140](https://github.com/cysp/terraform-provider-contentful/commit/dd07140b2827f87faa11d9953d5f6c77b180499a))

## [0.0.50](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.49...v0.0.50) (2026-01-05)


### Features

* **contentful-management-go/testing:** remove special-cased nonexistent identifiers ([7731ce0](https://github.com/cysp/terraform-provider-contentful/commit/7731ce0d94e1396ad93fb4ae6d232d85055de98d))
* **contentful-management-go:** implement tag management ([a1349cf](https://github.com/cysp/terraform-provider-contentful/commit/a1349cf4cb27a64867f51c52bf38092ec8eed623))
* **provider/tag:** introduce tag resource ([0c6d10f](https://github.com/cysp/terraform-provider-contentful/commit/0c6d10fdac548c37a2f95aae308b47af5d16b1ef))


### Bug fixes

* **provider/entry:** correctly roundtrip entry metadata ([b5885f2](https://github.com/cysp/terraform-provider-contentful/commit/b5885f2b372b967a003e677d5134ecd7384b5f4f))


### Tests

* **provider/entry:** refactor model conversion to use existing utility ([091b990](https://github.com/cysp/terraform-provider-contentful/commit/091b990fb5c260c01ccdae223271b2b04c6a9039))
* **provider/entry:** refactor rapid generator ([566bbb1](https://github.com/cysp/terraform-provider-contentful/commit/566bbb14c1d9a3701b8d811a91f5aa23a85472fc))


### Refactoring

* **provider/entry:** introduce constructor for entry identity models ([dbb5beb](https://github.com/cysp/terraform-provider-contentful/commit/dbb5bebfb8b86dfbf51d61196084e785f863d236))
* **provider/typed:** allow the zero value for null and unknown lists and maps ([1c613f7](https://github.com/cysp/terraform-provider-contentful/commit/1c613f7e4638cf611d607bfe18836e32d93345ca))
* **provider:** simplify identity model creation for multipart ids ([2ec9a43](https://github.com/cysp/terraform-provider-contentful/commit/2ec9a431a9b44cdffd870cbe85fa87444adba7de))
* **provider:** simplify multipart identity model construction ([eed5c9b](https://github.com/cysp/terraform-provider-contentful/commit/eed5c9bb09960a68918acc2269d04a50c564fc9d))


### Maintenance

* **deps:** bump actions/attest-build-provenance from 3.0.0 to 3.1.0 ([fe01f0f](https://github.com/cysp/terraform-provider-contentful/commit/fe01f0f242f0e88397064e58a6e464bb823b7f6c))
* **deps:** bump indirect dependencies ([5bc0177](https://github.com/cysp/terraform-provider-contentful/commit/5bc0177edc8700e71858333066e492d7cf326c81))
* **deps:** bump indirect dependencies ([6b64497](https://github.com/cysp/terraform-provider-contentful/commit/6b6449764de37ec0cfde8008057fa5a6800ed7ef))
* **deps:** bump indirect dependencies ([3002c8d](https://github.com/cysp/terraform-provider-contentful/commit/3002c8d8ed42575efc956beff16acf1f582e1f09))
* **github/workflows:** limit acceptance test steps to only run acceptance tests ([eb9c012](https://github.com/cysp/terraform-provider-contentful/commit/eb9c012fa2766e4cf0cb9cdbd453eb638a5086ca))
* **github/workflows:** run integration tests using only the latest terraform version ([877fd0f](https://github.com/cysp/terraform-provider-contentful/commit/877fd0ffcbd3d161707489a3b7b696e3192aaf7b))
* **golangci-lint:** disable noglobals in test files ([67efd0b](https://github.com/cysp/terraform-provider-contentful/commit/67efd0bb0b2599798cdbc24db5a51c5ebf8b3629))

## [0.0.49](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.48...v0.0.49) (2025-12-16)


### Features

* **contentful-management-go/testing:** implement optimistic locking ([9104e9f](https://github.com/cysp/terraform-provider-contentful/commit/9104e9fee3a1d7e01d059c487359a933efbb2be8))


### Bug fixes

* **provider/editor_interface:** maintain per-space-environment version offsets on content type changes ([89f950f](https://github.com/cysp/terraform-provider-contentful/commit/89f950f0824642e2dbb78f7d1cf69e46aa7d7c95))


### Tests

* **provider/editor_interface:** test content type resource interaction ([5055193](https://github.com/cysp/terraform-provider-contentful/commit/50551931a4e96e46d008559cadce6d3d1b3a91cd))


### Refactoring

* **contentful-management-go:** move resource map types from testing to cmgo ([69b225c](https://github.com/cysp/terraform-provider-contentful/commit/69b225c01bd1232c80d1b07ad30ce98112200763))


### Maintenance

* **deps:** bump indirect dependencies ([b1f56f4](https://github.com/cysp/terraform-provider-contentful/commit/b1f56f425bd905c524f00ac2c6b10c8a864e4c2b))
* **deps:** bump indirect dependencies ([8a9a44c](https://github.com/cysp/terraform-provider-contentful/commit/8a9a44cf480db3a0125bf5ff179ef33e35f68abb))

## [0.0.48](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.47...v0.0.48) (2025-12-11)

**JSON in state** — Normalization can change the text of JSON strings and round large integers. Check outputs that compare encoded text. If exact numbers matter, use v0.0.63 or later and refresh before writing.


### Bug fixes

* **provider:** normalise json encoded values before saving into state ([a25a2b1](https://github.com/cysp/terraform-provider-contentful/commit/a25a2b1f6136e0df1d927d56d5e0530b08260b50))


### Maintenance

* **deps:** bump codecov/codecov-action from 5.5.1 to 5.5.2 ([89349a6](https://github.com/cysp/terraform-provider-contentful/commit/89349a64af7d017f579e48ebc3a3575846d61c9b))
* **deps:** bump indirect dependencies ([acd60e7](https://github.com/cysp/terraform-provider-contentful/commit/acd60e7337f3c10607b5a7d392f234c92db30a72))
* **deps:** bump indirect dependencies ([df53e11](https://github.com/cysp/terraform-provider-contentful/commit/df53e11c11f648fefe844377a39ba3eb905c1a37))
* **deps:** bump peter-evans/create-pull-request from 7.0.11 to 8.0.0 ([a644754](https://github.com/cysp/terraform-provider-contentful/commit/a64475473ce14128d003872c112ff9127524285f))
* **deps:** bump peter-evans/create-pull-request from 7.0.9 to 7.0.11 ([4013f64](https://github.com/cysp/terraform-provider-contentful/commit/4013f64bcb1b454ab0ed9791c81918f4b024af6b))

## [0.0.47](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.46...v0.0.47) (2025-12-07)


### Bug fixes

* **provider/resource_provider:** ensure identity is updated after resource update ([d821166](https://github.com/cysp/terraform-provider-contentful/commit/d82116633b3d8b15a29691fc03a540f2e23f1ce8))
* **provider/resource_type:** ensure identity is updated after resource update ([30c58a9](https://github.com/cysp/terraform-provider-contentful/commit/30c58a99b5498723bae42461fa05a41c196e6d85))


### Documentation

* **provider:** add example for entry list resource ([5870f2f](https://github.com/cysp/terraform-provider-contentful/commit/5870f2ff392413c4a3d3904513627e565d70ac3e))


### Refactoring

* **provider/role:** remove unnecessary error check ([0401be4](https://github.com/cysp/terraform-provider-contentful/commit/0401be414fc8c4ba4fef75ba0b1862882d19da24))
* **provider:** align naming of model variables to indicate their source ([58f81a2](https://github.com/cysp/terraform-provider-contentful/commit/58f81a2107623737dc930f6fb2be925cca10b005))


### Maintenance

* gitignore build product ([8787d73](https://github.com/cysp/terraform-provider-contentful/commit/8787d73aef5723cd46ccf22a44c7e67ae59c5c56))

## [0.0.46](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.45...v0.0.46) (2025-12-06)


### Features

* **contentful-management-go:** enable request options ([c48d24d](https://github.com/cysp/terraform-provider-contentful/commit/c48d24d4fea4dbdc8e5eacb6195b55c651766338))
* **provider/content_type:** implement list resource ([33d3343](https://github.com/cysp/terraform-provider-contentful/commit/33d3343f8d1545829b451449ddd08386d51e1bf4))
* **provider/entry:** implement taxonomy concept linking ([4ceb33b](https://github.com/cysp/terraform-provider-contentful/commit/4ceb33bb2cdf5dcf2dd793311b4388f70158a5e3))
* **provider/entry:** introduce list resource ([75a1b8a](https://github.com/cysp/terraform-provider-contentful/commit/75a1b8a73930e60a6c557b0505edd26638d58c97))


### Documentation

* **provider:** consistently use variables in examples ([0f5fbcc](https://github.com/cysp/terraform-provider-contentful/commit/0f5fbcce368ee0f01db147662bfa75a61a072030))
* **provider:** document team and team space membership resources ([ba4b449](https://github.com/cysp/terraform-provider-contentful/commit/ba4b449ffebc5082c6949645a4b9eb9c9242b08d))
* **provider:** include plannable resource import examples ([b7e653f](https://github.com/cysp/terraform-provider-contentful/commit/b7e653fce9d7d5142e872e235786878a58d3057a))
* **provider:** update to current templates ([980fed5](https://github.com/cysp/terraform-provider-contentful/commit/980fed51cbf230c5e9388cc09f222f7e6bda1c5d))


### Refactoring

* **contentful-management-go:** extract a named type for content type collection responses ([48ad164](https://github.com/cysp/terraform-provider-contentful/commit/48ad164311b711b61b4b49ce88648e00e7eddb7d))
* **contentful-management-go:** organise openapi route definitions ([5c4b70c](https://github.com/cysp/terraform-provider-contentful/commit/5c4b70ca2e6f745d1747e2d313f046636bf9a91a))
* **provider/content_type:** rename list resource implementation ([ee1e515](https://github.com/cysp/terraform-provider-contentful/commit/ee1e515be4f4b6fe6a0f0d04a031a938beba9463))
* **provider/content_type:** simplify response handling and diagnostics ([ae81f62](https://github.com/cysp/terraform-provider-contentful/commit/ae81f62c20eef4bc7c529472e9b3ea86125353d1))


### Maintenance

* **deps:** bump actions/checkout from 5.0.1 to 6.0.0 ([4c381bb](https://github.com/cysp/terraform-provider-contentful/commit/4c381bb2fd34b9d42702c8a5875a4701fcfa5b47))
* **deps:** bump actions/checkout from 6.0.0 to 6.0.1 ([21374e7](https://github.com/cysp/terraform-provider-contentful/commit/21374e7acbc1d105b4be1c121cfc88a46dcea8b4))
* **deps:** bump github.com/hashicorp/terraform-plugin-framework ([0707c16](https://github.com/cysp/terraform-provider-contentful/commit/0707c16ba292ff7d5c80ba0da3ea13d4014e5934))
* **deps:** bump github.com/hashicorp/terraform-plugin-testing ([ab00a78](https://github.com/cysp/terraform-provider-contentful/commit/ab00a784b197cbac2636061ff781490b36dd9373))
* **deps:** bump github.com/ogen-go/ogen from 1.16.0 to 1.17.0 ([f1d2cec](https://github.com/cysp/terraform-provider-contentful/commit/f1d2cec91350c700db4de68e9ca3fc1cb5f691fb))
* **deps:** bump golangci/golangci-lint-action from 9.0.0 to 9.1.0 ([ae36b9c](https://github.com/cysp/terraform-provider-contentful/commit/ae36b9c6e6c89011d00c03b733f9e693ed4cba28))
* **deps:** bump golangci/golangci-lint-action from 9.1.0 to 9.2.0 ([2c34073](https://github.com/cysp/terraform-provider-contentful/commit/2c34073576fe0371579055b1131b166815721eaa))
* **deps:** bump indirect dependencies ([d9b2dd7](https://github.com/cysp/terraform-provider-contentful/commit/d9b2dd7222c207eda0ddd784232900c1115c7ec0))
* **deps:** bump indirect dependencies ([5bb5679](https://github.com/cysp/terraform-provider-contentful/commit/5bb5679b15706773a209cd54ea4a9235aded04aa))
* **deps:** bump indirect dependencies ([a4eeaff](https://github.com/cysp/terraform-provider-contentful/commit/a4eeaff817757a8b8d287d3774c485cac9fd1298))
* **deps:** bump indirect dependencies ([e104728](https://github.com/cysp/terraform-provider-contentful/commit/e104728f69710fa508890b751972734c792a7ef0))
* **deps:** bump peter-evans/create-pull-request from 7.0.8 to 7.0.9 ([2f38697](https://github.com/cysp/terraform-provider-contentful/commit/2f38697bf4b51fa6fe4aa05be22f339e8b4bf253))
* **github/workflows:** test against terraform 1.14 ([899670a](https://github.com/cysp/terraform-provider-contentful/commit/899670a613cc2527bdcfa6d6fa0a152077c44115))
* **github/workflows:** use cyspbot to update indirect dependencies ([636b022](https://github.com/cysp/terraform-provider-contentful/commit/636b0226893971d79dbeedee8daf9bf6973f3940))

## [0.0.45](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.44...v0.0.45) (2025-11-20)

**Content Type fields** — Omitting `default_value` can now plan to remove an existing default. Configure the value you want to keep.


### Features

* **provider/content_type:** reduce diff noise of default field values ([57a624e](https://github.com/cysp/terraform-provider-contentful/commit/57a624e55b97a967ee630f50aea5ee6af74ca533))


### Maintenance

* **deps:** bump actions/checkout from 5.0.0 to 5.0.1 ([8eeefc8](https://github.com/cysp/terraform-provider-contentful/commit/8eeefc84fc3280faf55e778a664b84984e4d3f87))
* **deps:** bump actions/setup-go from 6.0.0 to 6.1.0 ([db7ed84](https://github.com/cysp/terraform-provider-contentful/commit/db7ed84a06f0e747173778a229173f95c936f767))
* **deps:** bump github.com/go-faster/jx from 1.1.0 to 1.2.0 ([8ea62ba](https://github.com/cysp/terraform-provider-contentful/commit/8ea62ba19df153781e96738d8b5bbba15f2d5335))
* **deps:** bump indirect dependencies ([3997b93](https://github.com/cysp/terraform-provider-contentful/commit/3997b935545021047c62d275062a7df20f72f887))

## [0.0.44](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.43...v0.0.44) (2025-11-17)


### ⚠ BREAKING CHANGES

* **Resource Providers and Resource Types** — The provider removes `contentful_app_definition_resource_provider` and `contentful_app_definition_resource_type`, including support for moving their state. If either remains in state, use v0.0.43 to complete the migration described under v0.0.37 before upgrading.

### Features

* **provider:** remove deprecated app definition resource provider and resource type ([b72c8c0](https://github.com/cysp/terraform-provider-contentful/commit/b72c8c05accfe0cf4493206376c73d43aa632782))


### Bug fixes

* **github/workflows/update-indirect-dependencies:** use go version from go.mod ([ee0696c](https://github.com/cysp/terraform-provider-contentful/commit/ee0696c27988d4cf9480c8a69ae4953b32b1a706))


### Refactoring

* **provider/app_definition:** rename internal resource type to remove duplication ([d6f0958](https://github.com/cysp/terraform-provider-contentful/commit/d6f095896e58615faa99c4c3d0bf6ee804beaf16))


### Maintenance

* **deps:** bump indirect dependencies ([08dc898](https://github.com/cysp/terraform-provider-contentful/commit/08dc898212e793c9e56413241714c88ec5394c9a))

## [0.0.43](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.42...v0.0.43) (2025-11-17)


### Features

* **contentful-management-go:** implement team management ([95a411b](https://github.com/cysp/terraform-provider-contentful/commit/95a411bf69739f8dbafd26b399b1b359a09dc849))
* **contentful-management-go:** implement team space membership management ([f18552c](https://github.com/cysp/terraform-provider-contentful/commit/f18552c387bef3efa32f7113eb9a746e1308e777))
* **provider:** introduce team resource ([b2106fb](https://github.com/cysp/terraform-provider-contentful/commit/b2106fb167e38618c02da180545b6927b29196cb))
* **provider:** introduce team space membership resource ([b8280a5](https://github.com/cysp/terraform-provider-contentful/commit/b8280a5222f505130190664bdc77a1b43173ca42))


### Bug fixes

* **provider/content_type_counter:** make concurrency safe ([78f9b15](https://github.com/cysp/terraform-provider-contentful/commit/78f9b15585aadf9bdc3b243d9fc635bd86f8b2cc))


### Tests

* **provider:** use mocked server for marketplace app definition test ([6cc10ba](https://github.com/cysp/terraform-provider-contentful/commit/6cc10baea08e7ae7977c848400bc4604b2c4931f))


### Refactoring

* **contentful-management-go:** create constructors for link and sys structs ([30d1b3d](https://github.com/cysp/terraform-provider-contentful/commit/30d1b3de911d0e9f70e22eb225bf6c7c1266c131))
* **contentful-management-go:** update casing of api key to match golang style ([aaea660](https://github.com/cysp/terraform-provider-contentful/commit/aaea6609482d93a48a3c5de45dededec5961a129))
* **provider/content_type_counter:** clarify member naming ([1df84db](https://github.com/cysp/terraform-provider-contentful/commit/1df84db47cb184f307b3e40efff8648a6123aaf3))

## [0.0.42](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.41...v0.0.42) (2025-11-15)


### Bug fixes

* address golangci-lint findings ([9e9d726](https://github.com/cysp/terraform-provider-contentful/commit/9e9d726c479dc9a3c46ce030939cd73ce7e5a76b))


### Documentation

* **provider:** add field descriptions ([cb418c6](https://github.com/cysp/terraform-provider-contentful/commit/cb418c69a5579b50271973ea1476eb50b4cc3d00))


### Refactoring

* **content-management-go:** improve schema consistency and simplification ([3d49239](https://github.com/cysp/terraform-provider-contentful/commit/3d49239aa1ea13116130b8f96ed3abdf0d0c70b8))


### Maintenance

* **deps:** bump github.com/hashicorp/terraform-plugin-log ([fe66759](https://github.com/cysp/terraform-provider-contentful/commit/fe6675913b7b132a8c819bbae12315f9de46af61))
* **deps:** bump go to v1.25.4 ([f5aa410](https://github.com/cysp/terraform-provider-contentful/commit/f5aa410bd60e093f974dfaf8c6c292d633c872b3))
* **deps:** bump golangci/golangci-lint-action from 8.0.0 to 9.0.0 ([1c8d109](https://github.com/cysp/terraform-provider-contentful/commit/1c8d109e03ba16d357dac0a726533435982764ee))
* **deps:** bump indirect dependencies ([bb1b73a](https://github.com/cysp/terraform-provider-contentful/commit/bb1b73a7260fcdf1b9f4c6a3238b5cffb79438b6))
* **deps:** bump indirect dependencies ([b98d385](https://github.com/cysp/terraform-provider-contentful/commit/b98d385bd27a76639141f8df9bd932819b4bed95))
* **deps:** bump indirect dependencies ([75be864](https://github.com/cysp/terraform-provider-contentful/commit/75be864bb6161193fb0ee58789f1abf85af68256))
* **deps:** bump indirect dependencies ([e2c624d](https://github.com/cysp/terraform-provider-contentful/commit/e2c624d5fdc88cdab852fc9570a67d4fa79b0d11))
* **github/workflows:** update golangci-lint to v2.6.2 ([fa0f759](https://github.com/cysp/terraform-provider-contentful/commit/fa0f7598fa23dcb04b03a8befcfe9c0baf4d991c))

## [0.0.41](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.40...v0.0.41) (2025-11-04)


### Features

* **contentful-management-go:** support environment and environment alias management ([72f87fd](https://github.com/cysp/terraform-provider-contentful/commit/72f87fdb54c075d39bbfaebf079473e5634742d1))
* **provider:** introduce environment alias resource ([a29f31b](https://github.com/cysp/terraform-provider-contentful/commit/a29f31ba1ab1ce5bf1f8662edbf1b7b3e74bfe3e))
* **provider:** introduce environment resource ([10b897f](https://github.com/cysp/terraform-provider-contentful/commit/10b897f23cbd8a30468dd3bb96a4ee4c7063a2e6))


### Documentation

* update configuration examples ([fab5651](https://github.com/cysp/terraform-provider-contentful/commit/fab56515f74d81fa12a64b5cd43599482d2323cf))


### Refactoring

* **contentful-management-go:** alphabetise paths in openapi definition ([01ab939](https://github.com/cysp/terraform-provider-contentful/commit/01ab9391ade18bb90319664305dfbc95014313a9))
* **contentful-management-go:** decompose composite sys schemas ([a2d4a5a](https://github.com/cysp/terraform-provider-contentful/commit/a2d4a5af3291275fd82fce0054b1aa3735f9b3cd))
* **contentful-management-go:** directly reference extracted schema components ([f3bd169](https://github.com/cysp/terraform-provider-contentful/commit/f3bd1694580af7095edac1d186603d2fbdc816bd))
* **contentful-management-go:** extract api-key schema fragments ([403defc](https://github.com/cysp/terraform-provider-contentful/commit/403defcd1a4aa709c774e3fb96bc3e9895e7849b))
* **contentful-management-go:** extract app-definition schema fragments ([1ff25b4](https://github.com/cysp/terraform-provider-contentful/commit/1ff25b496f0eb46de4872afc2655905461110d55))
* **contentful-management-go:** extract app-installation schema fragments ([1e7c1eb](https://github.com/cysp/terraform-provider-contentful/commit/1e7c1eb3e24280b99d23cfe88e7ac009df856c69))
* **contentful-management-go:** extract app-signing-secret schema fragments ([77f457a](https://github.com/cysp/terraform-provider-contentful/commit/77f457a2118a8e487df7944670719414e1e127ff))
* **contentful-management-go:** extract content-type schema fragments ([bec317d](https://github.com/cysp/terraform-provider-contentful/commit/bec317d23a04a86b7f893089bff6ca46c0d03600))
* **contentful-management-go:** extract editor-interface schema fragments ([3e20998](https://github.com/cysp/terraform-provider-contentful/commit/3e20998a71ee3c735ea6a9f34f4aa37bdf908c8c))
* **contentful-management-go:** extract entry schema fragments ([b54d119](https://github.com/cysp/terraform-provider-contentful/commit/b54d119cae976dad99f8c026597cff9acf16d68b))
* **contentful-management-go:** extract error schema fragments ([169f263](https://github.com/cysp/terraform-provider-contentful/commit/169f263b02ede2704ead61d615250937edfb36f0))
* **contentful-management-go:** extract extension schema fragments ([282820c](https://github.com/cysp/terraform-provider-contentful/commit/282820cba9dc25c41a77a6a2a55170a49dcb85a8))
* **contentful-management-go:** extract link schema components into separate files ([65eb687](https://github.com/cysp/terraform-provider-contentful/commit/65eb6874d6b26cba4a8459c456095df583963ed7))
* **contentful-management-go:** extract personal-access-token schema fragments", ([c962f52](https://github.com/cysp/terraform-provider-contentful/commit/c962f526ec2f7f782c5bcb8524dca36f0484ac03))
* **contentful-management-go:** extract preview-api-key schema fragments ([38a860b](https://github.com/cysp/terraform-provider-contentful/commit/38a860b03899dae926733f0b59726a90ae98303d))
* **contentful-management-go:** extract resource-provider schema fragments ([12bdddc](https://github.com/cysp/terraform-provider-contentful/commit/12bdddcaae168b954bfc5e115cb747eb8809ce54))
* **contentful-management-go:** extract resource-type schema fragments ([d51d00d](https://github.com/cysp/terraform-provider-contentful/commit/d51d00d97c2bd02329c26bd49483ce2cd16b122a))
* **contentful-management-go:** extract role schema fragments ([53ed59f](https://github.com/cysp/terraform-provider-contentful/commit/53ed59f39c6938d1872ea57255fef4fac868d721))
* **contentful-management-go:** extract space-enablement schema fragments ([18396cb](https://github.com/cysp/terraform-provider-contentful/commit/18396cbda0e98d2d3c0059c1fc7595e10b52b7d2))
* **contentful-management-go:** extract user schema fragments ([0891bd5](https://github.com/cysp/terraform-provider-contentful/commit/0891bd5b29ccfbfa7eee2815053928981ec6f6bb))
* **contentful-management-go:** extract webhook-definition schema fragments ([822dbeb](https://github.com/cysp/terraform-provider-contentful/commit/822dbeb263eede5bb1617f71c85afd071685090f))


### Maintenance

* **deps:** bump indirect dependencies ([7bca3ba](https://github.com/cysp/terraform-provider-contentful/commit/7bca3baea6c27cd75bafa4691f258bceb5ccfc47))
* **deps:** bump indirect dependencies ([3744f3e](https://github.com/cysp/terraform-provider-contentful/commit/3744f3e712f1a1f0026f504a48587187d2d70183))
* **deps:** bump indirect dependencies ([200ac6b](https://github.com/cysp/terraform-provider-contentful/commit/200ac6b4cd872ccd3dd297838ebc8497956761f5))

## [0.0.40](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.39...v0.0.40) (2025-10-29)


### Features

* **contentful-management-go:** implement content entry management ([8969012](https://github.com/cysp/terraform-provider-contentful/commit/89690124289dfe4834de874db8287869f2beb19e))
* **contentful-management-go:** implement content entry publishing ([2a4e899](https://github.com/cysp/terraform-provider-contentful/commit/2a4e899c8ba02dbb536b43531b0d027da5689b1c))
* **provider/entry:** publish entries ([7f07042](https://github.com/cysp/terraform-provider-contentful/commit/7f070425f15efca73b3586f629b107f22b2215d2))
* **provider/role:** replace roles if their space id is changed ([3888945](https://github.com/cysp/terraform-provider-contentful/commit/3888945b8fe05688f8abc498e7e17fa4ef4869eb))
* **provider/space_enablements:** replace space enablements if their space id is changed ([3c414b7](https://github.com/cysp/terraform-provider-contentful/commit/3c414b768fd14b05daf8d7b111df3236cbe4b5d7))
* **provider:** consistently use state for unknown resource identifiers ([d971372](https://github.com/cysp/terraform-provider-contentful/commit/d971372f727aec4c270af5a4e42bba0417092e7b))
* **provider:** introduce content entry resource ([d47bac5](https://github.com/cysp/terraform-provider-contentful/commit/d47bac54d3d88af924331c7223b14c460f8c5fef))
* **provider:** introduce typedmap element inspection and mutation by key ([71f65d9](https://github.com/cysp/terraform-provider-contentful/commit/71f65d9139d57f178c71bcf89eec7edb437e57d2))


### Maintenance

* **deps:** bump github.com/hashicorp/terraform-plugin-docs ([e32637e](https://github.com/cysp/terraform-provider-contentful/commit/e32637e21bfc11b7dfaca7b50fddc081d1bd0ee1))
* **deps:** bump github.com/hashicorp/terraform-plugin-framework-validators ([f721460](https://github.com/cysp/terraform-provider-contentful/commit/f721460a64b134ede5424f4e7462243594a94bd5))
* **deps:** bump github.com/ogen-go/ogen from 1.15.2 to 1.16.0 ([00ed7ff](https://github.com/cysp/terraform-provider-contentful/commit/00ed7ffc68eccb7338adbaeae78575641fd5bfd3))
* **deps:** bump indirect dependencies ([83a4bba](https://github.com/cysp/terraform-provider-contentful/commit/83a4bba957621a3044360d83103544fd5e2f3581))
* **deps:** bump indirect dependencies ([b373ef8](https://github.com/cysp/terraform-provider-contentful/commit/b373ef88b6ab4bcb5cfba83d8cdc679dd2fee309))
* **deps:** bump indirect dependencies ([68bbaca](https://github.com/cysp/terraform-provider-contentful/commit/68bbaca6132562cc8bbb01a08c09c9abddeb6ca3))
* **deps:** bump indirect dependencies ([5fba35d](https://github.com/cysp/terraform-provider-contentful/commit/5fba35de6b61c7adb87d33f1772eeb457ec959c9))
* **deps:** bump indirect dependencies ([033a748](https://github.com/cysp/terraform-provider-contentful/commit/033a748e0ad8a851ea514afd179743377c791b22))
* **deps:** bump indirect dependencies ([bd13756](https://github.com/cysp/terraform-provider-contentful/commit/bd1375641053c6c90dedf28f7eed112cf8081985))
* **github/workflows:** use custom github token for indirect dependency updates ([1a1cacb](https://github.com/cysp/terraform-provider-contentful/commit/1a1cacb20cc2f58b2c7e90dabaab6e640be33711))

## [0.0.39](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.38...v0.0.39) (2025-10-06)


### Features

* **provider:** introduce function for copying matching attributes between object types ([cb7c934](https://github.com/cysp/terraform-provider-contentful/commit/cb7c9344ae816b1296c71e6174d1f6999e3438e8))
* **provider:** populate resource identity during import ([795dce1](https://github.com/cysp/terraform-provider-contentful/commit/795dce113e733ac28c88616ee24de8589d4d6530))
* **provider:** set resource identities ([1efb5b1](https://github.com/cysp/terraform-provider-contentful/commit/1efb5b1d4b9bafc1f9a2428d4c7ae1db6366fa7e))
* **terraform-plugin-framework-reflection:** support fields in embedded structs ([638c69d](https://github.com/cysp/terraform-provider-contentful/commit/638c69d486a1950408bac4a9362f3d8a99f491e7))


### Refactoring

* **contentful-management-go:** change error facade from one-of to any-of ([ff96988](https://github.com/cysp/terraform-provider-contentful/commit/ff9698803c7d205528a9cf2b525d53d6bd743f67))
* **provider:** extract a general id identity model ([f5879e1](https://github.com/cysp/terraform-provider-contentful/commit/f5879e1927ce64c780265702a1f91123d44395b4))


### Maintenance

* **deps:** bump actions/setup-go from 5.5.0 to 6.0.0 ([1d9371b](https://github.com/cysp/terraform-provider-contentful/commit/1d9371b03f0a22bb91375753480b56c3f555f1bf))
* **deps:** bump codecov/codecov-action from 5.5.0 to 5.5.1 ([4a5a78c](https://github.com/cysp/terraform-provider-contentful/commit/4a5a78c5bf498594985d0988add69ec092c631a9))
* **deps:** bump github.com/hashicorp/terraform-plugin-docs ([520e60c](https://github.com/cysp/terraform-provider-contentful/commit/520e60cd95ee53ac5ef15626a36266e2d66c26a4))
* **deps:** bump github.com/hashicorp/terraform-plugin-framework ([5af0afb](https://github.com/cysp/terraform-provider-contentful/commit/5af0afb370b0dc2b1de82e054bd48995333d611d))
* **deps:** bump github.com/hashicorp/terraform-plugin-framework ([60a8c66](https://github.com/cysp/terraform-provider-contentful/commit/60a8c66ad2a2238cb7c0afc555c6976d71e5a24d))
* **deps:** bump github.com/ogen-go/ogen from 1.14.0 to 1.15.0 ([11b5026](https://github.com/cysp/terraform-provider-contentful/commit/11b502615983dcde5361d02045cb4c714501edc2))
* **deps:** bump github.com/ogen-go/ogen from 1.15.0 to 1.15.1 ([0536702](https://github.com/cysp/terraform-provider-contentful/commit/0536702fa1a59c4117db2c3f158d394298104d4a))
* **deps:** bump github.com/ogen-go/ogen from 1.15.1 to 1.15.2 ([46c7988](https://github.com/cysp/terraform-provider-contentful/commit/46c7988cf1e5e3ba28181b2489f0ce14d0b9f233))
* **deps:** bump indirect dependencies ([d1b076b](https://github.com/cysp/terraform-provider-contentful/commit/d1b076b8b80f1b22b976892105170fcb8910ae5d))
* **deps:** bump indirect dependencies ([5614f4f](https://github.com/cysp/terraform-provider-contentful/commit/5614f4fce3bbbde92da8c27cc4eb31945c997ccf))
* **deps:** bump indirect dependencies ([327ee59](https://github.com/cysp/terraform-provider-contentful/commit/327ee59d5ebb95321c524a204049b6f3a397a70c))
* **deps:** bump indirect dependencies ([0713460](https://github.com/cysp/terraform-provider-contentful/commit/07134605bed6f6860d4625f3096c3e6c04213f24))
* **deps:** bump indirect dependencies ([66474bd](https://github.com/cysp/terraform-provider-contentful/commit/66474bd6a38eb3661b18752e8db02453438624b7))
* **github/workflows:** test against terraform 1.13 ([ca03256](https://github.com/cysp/terraform-provider-contentful/commit/ca03256e5eca5ca5ce8bf108eb651991aafbcc8a))

## [0.0.38](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.37...v0.0.38) (2025-08-30)


### Documentation

* **resources/contentful_resource_type:** correct example resource configuration ([edbfd10](https://github.com/cysp/terraform-provider-contentful/commit/edbfd10415357dd313098b0f0ec8e5ef88b8a80e))

## [0.0.37](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.36...v0.0.37) (2025-08-30)

**Resource Providers and Resource Types** — Move `contentful_app_definition_resource_provider` to `contentful_resource_provider` and `contentful_app_definition_resource_type` to `contentful_resource_type`. For Resource Types, keep `resource_type_id` and remove the `resource_provider_id` argument.

Use `moved` blocks for the [Resource Provider](https://github.com/cysp/terraform-provider-contentful/blob/v0.0.37/internal/provider/testdata/TestAccResourceProviderResourceMovedFromAppDefinitionResourceProvider/2/main.tf) and [Resource Type](https://github.com/cysp/terraform-provider-contentful/blob/v0.0.37/internal/provider/testdata/TestAccResourceTypeResourceMovedFromAppDefinitionResourceType/2/main.tf). Review the plan for replacements and apply the moves before upgrading to v0.0.44.


### Features

* **provider/resource_resource_type:** remove unnecessary resource_provider_id argument ([a02e218](https://github.com/cysp/terraform-provider-contentful/commit/a02e218d800a525c90d2a5a7093eb166f6c1821b))


### Documentation

* **resources:** add missing resource examples ([0c3abdc](https://github.com/cysp/terraform-provider-contentful/commit/0c3abdc8fba039bad039c60b9920ee884c39143a))


### Refactoring

* **provider/resource_resource_provider:** rename from app_definition_resource_provider ([0af1e36](https://github.com/cysp/terraform-provider-contentful/commit/0af1e3670e03ac9e1e8f54c97926602b92883654))
* **provider/resource_resource_type:** rename from app_definition_resource_type ([b03876f](https://github.com/cysp/terraform-provider-contentful/commit/b03876f5998e59908c4428d8427ab5bb59dc79da))
* **provider:** consolidate model type testcases ([397b52d](https://github.com/cysp/terraform-provider-contentful/commit/397b52d661b33b137b9de9c84cfb426e37298893))

## [0.0.36](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.35...v0.0.36) (2025-08-30)


### Features

* **provider:** introduce generic typed model object ([282cd3b](https://github.com/cysp/terraform-provider-contentful/commit/282cd3b3fd6c65376276701220c89a9747d2e742))
* **terraform-plugin-framework-reflection:** detect excess attributes when setting attribute values ([12685df](https://github.com/cysp/terraform-provider-contentful/commit/12685df53e57a732c0a4b724b612accd6dd0f765))


### Refactoring

* **provider/content_type_metadata:** use generic typed model object ([f998ef7](https://github.com/cysp/terraform-provider-contentful/commit/f998ef72f3faad8cb34e045433bd62f5f177b6d1))
* **provider/content_type:** use generic typed model object ([4d6b77a](https://github.com/cysp/terraform-provider-contentful/commit/4d6b77a2068b82f67a53b83a3130efe8d69932f0))
* **provider/editor_interface:** use generic typed model object ([63253e1](https://github.com/cysp/terraform-provider-contentful/commit/63253e10f0f8b5037b7539220aae0a4ea96807ba))
* **provider/role:** use generic typed model object ([768a028](https://github.com/cysp/terraform-provider-contentful/commit/768a028dd579cbd5b33e84b12d096666aa8d799f))
* **provider/webhook:** use generic typed model object ([7c3f646](https://github.com/cysp/terraform-provider-contentful/commit/7c3f6469f7f85a5a8b48618fce93d32baeb05270))
* **provider:** dot-import provider in provider tests ([13025cd](https://github.com/cysp/terraform-provider-contentful/commit/13025cd59ebc2ec2a64bb882d61e08ef0c6da82b))
* **provider:** remove unnecessary context and diags from typed list constructors ([bb9fb99](https://github.com/cysp/terraform-provider-contentful/commit/bb9fb99198f40b57e16c1a25c2ad1e5ac780cde5))
* **provider:** remove unnecessary context and diags from typed map constructors ([fb432c7](https://github.com/cysp/terraform-provider-contentful/commit/fb432c7952a79bb74d7102af3ed617f72693724a))


### Maintenance

* **deps:** bump actions/attest-build-provenance from 2.4.0 to 3.0.0 ([ec777b2](https://github.com/cysp/terraform-provider-contentful/commit/ec777b27a7eb961de577fb6c8c9b6e41ae75d56d))
* remove now-dead code ([7bb0d9c](https://github.com/cysp/terraform-provider-contentful/commit/7bb0d9c0a474fb9645883cbe7dbb89ff5cd5b9e0))

## [0.0.35](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.34...v0.0.35) (2025-08-29)


### Features

* **provider:** introduce app signing secret resource ([79e9f6f](https://github.com/cysp/terraform-provider-contentful/commit/79e9f6f72c64f8e3e12291f8e9208fd2c1bc034e))


### Refactoring

* **contentful-management-go:** remove unnecessary special-cased nonexistent resource ids ([b40f210](https://github.com/cysp/terraform-provider-contentful/commit/b40f210fa41b44169ac1f4ef94da629967751e24))
* **contentful-management-go:** restore special-cased nonexistent resource ids ([90e64e1](https://github.com/cysp/terraform-provider-contentful/commit/90e64e1e6b1ffa82034bbbf99e3703071cc84a5f))


### Maintenance

* **deps:** bump actions/checkout from 4.2.2 to 5.0.0 ([229cf89](https://github.com/cysp/terraform-provider-contentful/commit/229cf897908cb98d5f312476bb5b998a600b8d80))
* **deps:** bump codecov/codecov-action from 5.4.3 to 5.5.0 ([5affba4](https://github.com/cysp/terraform-provider-contentful/commit/5affba4e5ac054ed682f91da7e513a71a3eddf60))
* **deps:** bump github.com/hashicorp/terraform-plugin-testing ([8e477ca](https://github.com/cysp/terraform-provider-contentful/commit/8e477ca7d41f694429ed797d048a26bf869ff1a2))
* **deps:** bump github.com/stretchr/testify from 1.10.0 to 1.11.0 ([b154b74](https://github.com/cysp/terraform-provider-contentful/commit/b154b7427e7c6dde9f401d8f5867b80582cda62d))
* **deps:** bump github.com/stretchr/testify from 1.11.0 to 1.11.1 ([d5600f2](https://github.com/cysp/terraform-provider-contentful/commit/d5600f264cb96b2a8f4b009e9c3fe76ee4fa1d98))
* **deps:** bump goreleaser/goreleaser-action from 6.3.0 to 6.4.0 ([1fe5a88](https://github.com/cysp/terraform-provider-contentful/commit/1fe5a88f28c74986df849275a84581d7e20403a2))
* **deps:** bump indirect dependencies ([18057f5](https://github.com/cysp/terraform-provider-contentful/commit/18057f59c4e0f2c456afbf4b4b98c0e774767e18))
* **deps:** bump indirect dependencies ([847973c](https://github.com/cysp/terraform-provider-contentful/commit/847973ca3805849b11a2f4caaf453ff9b8d2c92d))
* **deps:** bump indirect dependencies ([ed8578c](https://github.com/cysp/terraform-provider-contentful/commit/ed8578ca2824263cb3ba2c966407bbebeb8cebb6))
* **deps:** bump indirect dependencies ([f6117b9](https://github.com/cysp/terraform-provider-contentful/commit/f6117b9e87dee50e788ec63ac4215e0c85e05be3))
* **github/workflows:** pin actions to release commits ([da826b0](https://github.com/cysp/terraform-provider-contentful/commit/da826b02838a71d8b3115927e28dd91de0c69c8d))

## [0.0.34](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.33...v0.0.34) (2025-08-08)


### Features

* **provider:** introduce app definition datasource ([471cca2](https://github.com/cysp/terraform-provider-contentful/commit/471cca278933a5a095bf53abe4c278045706145f))
* **provider:** introduce marketplace app definition datasource ([f4d8c4d](https://github.com/cysp/terraform-provider-contentful/commit/f4d8c4d50ea1ae9b46d8c45df9c343220e2a9d34))


### Maintenance

* **deps:** bump indirect dependencies ([b75a941](https://github.com/cysp/terraform-provider-contentful/commit/b75a941f70db3fa41df9a46de77e80160f836f7b))

## [0.0.33](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.32...v0.0.33) (2025-08-07)


### Refactoring

* **contentful-management-go:** generate server handlers for test server ([7532e37](https://github.com/cysp/terraform-provider-contentful/commit/7532e37dfe94a8691dc63c63fcc24d412601434a))
* **contentful-management-go:** simplify error response handling for both json and contentful management json content types ([de80af0](https://github.com/cysp/terraform-provider-contentful/commit/de80af0e59d98641b72c1d14863a4b5433f2f9a3))
* **contentful-management-go:** update package name to contentfulmanagement ([f6ed19b](https://github.com/cysp/terraform-provider-contentful/commit/f6ed19bebf9b3b6fa501d1c96827cd9395a10c34))


### Maintenance

* **deps-dev:** bump golangci-lint to v2.3.0 ([5e5a0c4](https://github.com/cysp/terraform-provider-contentful/commit/5e5a0c4cf27dc133137db82fb7ab14b52c0a3bd3))
* **deps:** bump github.com/hashicorp/go-retryablehttp ([3176b11](https://github.com/cysp/terraform-provider-contentful/commit/3176b11541d8c640f759eb99ef09f8f644cb072d))
* **deps:** bump github.com/hashicorp/terraform-plugin-docs ([ae5731c](https://github.com/cysp/terraform-provider-contentful/commit/ae5731cc1122c4c433942000c403288a8f43cdcc))
* **deps:** bump github.com/hashicorp/terraform-plugin-framework ([7fdf462](https://github.com/cysp/terraform-provider-contentful/commit/7fdf462c25f8aa06060d07ffd86e0bb5f191520e))
* **deps:** bump indirect dependencies ([d9bcd59](https://github.com/cysp/terraform-provider-contentful/commit/d9bcd598eac07fe4fd2c9618ca883a125e5425da))
* **deps:** bump indirect dependencies ([bf90e9e](https://github.com/cysp/terraform-provider-contentful/commit/bf90e9ee8c3bbeb331ed38799103fbdc6e78097c))
* **deps:** bump indirect dependencies ([59647b2](https://github.com/cysp/terraform-provider-contentful/commit/59647b2bf188b52b4fba95905357cf8ade18c956))
* **deps:** bump indirect dependencies ([d9a42a9](https://github.com/cysp/terraform-provider-contentful/commit/d9a42a91a1419c9037230b1b6a3ef60fac32a2ab))
* **github/workflows:** introduce go dependency submission ([e40a632](https://github.com/cysp/terraform-provider-contentful/commit/e40a632d0a382788c7cfc15b472bb3fa8b9ba07b))

## [0.0.32](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.31...v0.0.32) (2025-06-19)


### ⚠ BREAKING CHANGES

* **App Definitions** — Each location field type in `contentful_app_definition` now takes a single `items` object. Replace a one-element list with its object and remove list indexing from references to `items`.

### Bug fixes

* **provider/resource_app_definition:** correct type of location field items to be a single object ([1ae7c4a](https://github.com/cysp/terraform-provider-contentful/commit/1ae7c4a21f825e824b35916007f8d3d2c8564b4b))

## [0.0.31](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.30...v0.0.31) (2025-06-19)


### Bug fixes

* **contentful-management-go:** allow arbitrary strings for app definition locations ([9ef30f3](https://github.com/cysp/terraform-provider-contentful/commit/9ef30f363252ec801a89f5035954be4befa4c150))

## [0.0.30](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.29...v0.0.30) (2025-06-15)


### Bug fixes

* **provider/resource_extension:** correct optionality of field type items ([240aa8e](https://github.com/cysp/terraform-provider-contentful/commit/240aa8e6b7de1961fff2b7081b510db5f2265f78))

## [0.0.29](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.28...v0.0.29) (2025-06-15)


### Features

* **contentful-management-go:** support ui extension management ([f2d1ad6](https://github.com/cysp/terraform-provider-contentful/commit/f2d1ad6dc72aab526fc53c282977175191a72011))
* **contentful-management-testserver:** support ui extensions ([20ddcff](https://github.com/cysp/terraform-provider-contentful/commit/20ddcffc0e372c58438951d38490dc09f21f2b75))
* **provider:** implement ui extension management ([f59f35b](https://github.com/cysp/terraform-provider-contentful/commit/f59f35b5e218e1f75c690466f336a46d4fbb078e))

## [0.0.28](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.27...v0.0.28) (2025-06-14)


### Features

* **provider:** implement resource identity ([58c48e1](https://github.com/cysp/terraform-provider-contentful/commit/58c48e15ca817091ba0070fb0904cd6cdd68b22c))


### Maintenance

* **github/workflows:** test with terraform 1.12 ([2d0eb9c](https://github.com/cysp/terraform-provider-contentful/commit/2d0eb9c23c7ad9ed72c231b8ce9038203aec0889))
* **provider:** correct filename of resource type schema ([4517638](https://github.com/cysp/terraform-provider-contentful/commit/4517638a75b4b2c7ef91faae11fe2063b60966fe))
* **provider:** extract schema definitions ([d714587](https://github.com/cysp/terraform-provider-contentful/commit/d7145874662a18ddec3b30bb98dc600a051080e1))
* **provider:** namespace data source and resource types ([db070c4](https://github.com/cysp/terraform-provider-contentful/commit/db070c425e907b817edd1d7487e087f5f0e99a93))
* **provider:** rename model types to be agnostic to terraform concepts ([6d89a47](https://github.com/cysp/terraform-provider-contentful/commit/6d89a47e7e6a6ca832ec07a024d1c97a94b79cb7))

## [0.0.27](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.26...v0.0.27) (2025-06-14)


### Features

* **contentful-management-go:** support app definitions ([1c1db4e](https://github.com/cysp/terraform-provider-contentful/commit/1c1db4effc03923f3080d51086b87a52bdcd9441))
* **provider:** implement app definition management ([14aa799](https://github.com/cysp/terraform-provider-contentful/commit/14aa7993c3c56279cb8407a6e92620bca2769dc5))


### Bug fixes

* **contentful-management-testserver:** preserve nil values when converting maps and slices ([3765e29](https://github.com/cysp/terraform-provider-contentful/commit/3765e299a5076460048129fed782e2869c2f898e))


### Refactoring

* **provider:** introduce use-state-for-unknown plan modifier that preserves known nulls ([39aac3d](https://github.com/cysp/terraform-provider-contentful/commit/39aac3d3ec107fee428cd2503d3fede9d179f17f))


### Maintenance

* **deps:** bump actions/attest-build-provenance from 2.3.0 to 2.4.0 ([b6a57bf](https://github.com/cysp/terraform-provider-contentful/commit/b6a57bf98a61627f85f285bfec363d5536deb87a))
* **deps:** bump github.com/hashicorp/terraform-plugin-testing ([bd7e667](https://github.com/cysp/terraform-provider-contentful/commit/bd7e667d46f2b3bf59df893fe81a39216148abce))
* **deps:** bump indirect dependencies ([ca7e2bf](https://github.com/cysp/terraform-provider-contentful/commit/ca7e2bfad83616ea69f328662e0cecd5df30477e))
* **deps:** bump indirect dependencies ([cb8ffe2](https://github.com/cysp/terraform-provider-contentful/commit/cb8ffe2fb1472d4cf7eee2c74eac0f94db67059e))

## [0.0.26](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.25...v0.0.26) (2025-06-10)


### Features

* **provider:** extract detailed error reasons ([734b66c](https://github.com/cysp/terraform-provider-contentful/commit/734b66c97b9b29e5a794e075107c007475808a9b))


### Bug fixes

* **provider/personal_access_token:** preserve existing known token values ([6828d73](https://github.com/cysp/terraform-provider-contentful/commit/6828d73eb147e6e9e0464e5526f82cf73d40314d))


### Maintenance

* **deps:** bump indirect dependencies ([41a05de](https://github.com/cysp/terraform-provider-contentful/commit/41a05def9abd27f90ef9d6c42179b10c50f8b68d))

## [0.0.25](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.24...v0.0.25) (2025-06-07)


### Features

* **contentful-management-go:** allow json or management response content types for error responses ([a4ccbac](https://github.com/cysp/terraform-provider-contentful/commit/a4ccbac03b8cb1279602bee9e3462cd024bc9fcf))
* **provider:** extract error messages from contentful management error responses ([48b23e4](https://github.com/cysp/terraform-provider-contentful/commit/48b23e4d9b9a71cd2fd4a288d92a5241b141d6fc))


### Maintenance

* **deps:** bump github.com/ogen-go/ogen from 1.13.0 to 1.14.0 ([7bbe5e8](https://github.com/cysp/terraform-provider-contentful/commit/7bbe5e86ac6b51c29a15786c6873186ecfab5e0d))
* **deps:** bump indirect dependencies ([2ecdfec](https://github.com/cysp/terraform-provider-contentful/commit/2ecdfecaf26f946bdd8695ca84c32fb28792cbb7))
* **deps:** bump indirect dependencies ([a511bc6](https://github.com/cysp/terraform-provider-contentful/commit/a511bc6cf2ac02b93a8a383cca8f9c260d9e23b7))
* **provider:** treat mocked acceptance tests as acceptance tests ([1e42765](https://github.com/cysp/terraform-provider-contentful/commit/1e42765b26f0867f1337c3eb0ed98a3c1214746f))

## [0.0.24](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.23...v0.0.24) (2025-06-01)


### Features

* **contentful-management-go:** implement content type metadata ([7bd2fe0](https://github.com/cysp/terraform-provider-contentful/commit/7bd2fe01d9cdf48a61daf2f43f66fd0e2a737d55))
* **provider/content_type:** model content type metadata ([0e55aa2](https://github.com/cysp/terraform-provider-contentful/commit/0e55aa25aad24fb9758e2bdbe0d6904534b23818))
* **provider:** extract detailed validation failure error messages ([2628518](https://github.com/cysp/terraform-provider-contentful/commit/26285184ef0ba8d3ed6521e4a30b045670ced3ff))


### Refactoring

* **contentful-management-go:** use shared parameter definitions ([183bb2b](https://github.com/cysp/terraform-provider-contentful/commit/183bb2b2c0c441c1576eba5217e23438a6c9358c))
* **provider/app_definition_resource_provider:** recreate entire model on each refresh ([96efc7e](https://github.com/cysp/terraform-provider-contentful/commit/96efc7ea2988549f25beeedfa283bf6350924936))
* **provider/app_definition_resource_type:** recreate entire model on each refresh ([3e84466](https://github.com/cysp/terraform-provider-contentful/commit/3e8446638e349d6517a5424244866c49a0d48ca6))
* **provider/app_installation:** recreate entire model on each refresh ([b51424f](https://github.com/cysp/terraform-provider-contentful/commit/b51424f53b20075499534e7b5674049fd7e8498f))
* **provider/content_type:** recreate entire model on each refresh ([a8b2e43](https://github.com/cysp/terraform-provider-contentful/commit/a8b2e43fa05c0a2e08d337260ced1e4e8bf67a82))
* **provider/delivery_api_key:** recreate entire model on each refresh ([177fcd4](https://github.com/cysp/terraform-provider-contentful/commit/177fcd430e14e6212db9f9922539aba6942edb54))
* **provider/editor_interface:** recreate entire model on each refresh ([8a5cc4c](https://github.com/cysp/terraform-provider-contentful/commit/8a5cc4ca82aed1ddb2421922645e5369297000a6))
* **provider/personal_access_token:** recreate entire model on each refresh ([868cc79](https://github.com/cysp/terraform-provider-contentful/commit/868cc790ff357c4b3a31cfcf4db754ab685be77e))
* **provider/preview_api_key:** recreate entire model on each refresh ([0ee46be](https://github.com/cysp/terraform-provider-contentful/commit/0ee46be7a712da4954c59bcbd6108c6b450682eb))
* **provider/role:** recreate entire model on each refresh ([20d52a9](https://github.com/cysp/terraform-provider-contentful/commit/20d52a9a71acf2673ab6e68d513462dbe5bbf4cf))
* **provider/space_enablements:** recreate entire model on each refresh ([79fe91c](https://github.com/cysp/terraform-provider-contentful/commit/79fe91c8ae14d36f62ac6d2e0a8c6cb4a59892ee))
* **provider/webhook:** recreate entire model on each refresh ([7e376fc](https://github.com/cysp/terraform-provider-contentful/commit/7e376fcf82096ec578d4cfe8aa196169ed48d3d1))
* simplify 2xx response decoding ([63a5831](https://github.com/cysp/terraform-provider-contentful/commit/63a5831eaf998e6b1b3c49390a18747cff98b313))


### Maintenance

* **deps:** bump actions/setup-go from 5.4.0 to 5.5.0 ([a575305](https://github.com/cysp/terraform-provider-contentful/commit/a575305ce5108d07a97f6101d365343b52239baf))
* **deps:** bump codecov/codecov-action from 5.4.2 to 5.4.3 ([0cc0b32](https://github.com/cysp/terraform-provider-contentful/commit/0cc0b32b9e3d2d4e127e87d8b9de7bf7b097f857))
* **deps:** bump github.com/hashicorp/terraform-plugin-framework ([ceb2a4b](https://github.com/cysp/terraform-provider-contentful/commit/ceb2a4b1b5525e428164d314c0915083c4a38bd7))
* **deps:** bump github.com/hashicorp/terraform-plugin-framework-validators ([9392d1f](https://github.com/cysp/terraform-provider-contentful/commit/9392d1fbb2f1206fbab930b7221993d4b398c1de))
* **deps:** bump github.com/hashicorp/terraform-plugin-go ([25258b6](https://github.com/cysp/terraform-provider-contentful/commit/25258b6c48ad8bf72848d3c529c18d319a25bca2))
* **deps:** bump github.com/hashicorp/terraform-plugin-go ([d668f85](https://github.com/cysp/terraform-provider-contentful/commit/d668f853210f4c9564a3228b3bd80312e29904b4))
* **deps:** bump github.com/hashicorp/terraform-plugin-testing ([de2d597](https://github.com/cysp/terraform-provider-contentful/commit/de2d597601375ffdd7042bb268a5b423b9397d25))
* **deps:** bump github.com/hashicorp/terraform-plugin-testing ([1f64750](https://github.com/cysp/terraform-provider-contentful/commit/1f647502d7b74b528b7f565098a8428514956a53))
* **deps:** bump github.com/ogen-go/ogen from 1.12.0 to 1.13.0 ([95878bc](https://github.com/cysp/terraform-provider-contentful/commit/95878bc67e2cf236199cbf34d0b7d172cfb6e3f6))
* **github/workflows/golangci:** skip cache ([706288b](https://github.com/cysp/terraform-provider-contentful/commit/706288b4bcac05e383c5946c75659cec7aa73466))
* **github/workflows/update-indirect-dependencies:** ignore errors when updating modules ([a011f6f](https://github.com/cysp/terraform-provider-contentful/commit/a011f6f9d53197ac1d6fe96c76de81a03e848f31))
* **github/workflows:** introduce scheduled action to update indirect dependencies ([b32bb50](https://github.com/cysp/terraform-provider-contentful/commit/b32bb504f7868924594be777632569b4732f9bbb))

## [0.0.23](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.22...v0.0.23) (2025-05-08)


### Features

* **provider:** manage app resource provider definitions ([c4b6171](https://github.com/cysp/terraform-provider-contentful/commit/c4b6171f52bd7b2855ed020a2cd369ea177fd94e))
* **provider:** manage app resource type definitions ([2ddd20f](https://github.com/cysp/terraform-provider-contentful/commit/2ddd20fc48509c9e1be3281f1f3e9daa8843ef8b))


### Maintenance

* **deps:** bump actions/attest-build-provenance from 2.2.3 to 2.3.0 ([05f5647](https://github.com/cysp/terraform-provider-contentful/commit/05f56478e738dd59faf721855a3f34ac727477f7))
* **deps:** bump golangci/golangci-lint-action from 7.0.0 to 8.0.0 ([d1fb4c9](https://github.com/cysp/terraform-provider-contentful/commit/d1fb4c9e71d9fde457ac7af74722171663a76488))

## [0.0.22](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.21...v0.0.22) (2025-05-06)


### Features

* **contentful-management-go:** support allowed_resources on content type fields ([5f9f215](https://github.com/cysp/terraform-provider-contentful/commit/5f9f215ff61a77843987701482f524291a8a63b0))
* **provider/content_type:** support cross-space and external resource links ([dbf1361](https://github.com/cysp/terraform-provider-contentful/commit/dbf13610db184de1bb36178a76eea1d6cca1698e))


### Style

* **provider/content_type_counter:** reorder unexported function after exported functions ([c940d8b](https://github.com/cysp/terraform-provider-contentful/commit/c940d8bb95b2a7ce05114f2acf98ced48651b9c6))


### Maintenance

* **github/workflows/golangci:** bump golangci-lint to v2.1.5 ([2b27356](https://github.com/cysp/terraform-provider-contentful/commit/2b27356a5bb5d0468f9885c2a363c7daabd1faab))
* **github/workflows/golangci:** enable golangci-lint-action cache ([32e70e6](https://github.com/cysp/terraform-provider-contentful/commit/32e70e6ded99009310509146fea59d382aface97))

## [0.0.21](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.20...v0.0.21) (2025-04-29)


### ⚠ BREAKING CHANGES

* **Editor Interfaces** — `contentful_editor_interface` now uses structured objects for [editor layouts](https://github.com/cysp/terraform-provider-contentful/blob/v0.0.21/docs/resources/editor_interface.md). Wrap each top-level group in `group` and supply its `items` list. Replace JSON-encoded items with `field` or `group` objects. For example, change `jsonencode({ fieldId = "title" })` to `{ field = { field_id = "title" } }`. Use `group_id` for nested group IDs.

  Terraform cannot upgrade earlier Editor Interface state automatically, even when `editor_layout` is omitted. Back up state and record each interface’s IDs. After updating the configuration, remove each old binding with `terraform state rm` and reimport the existing interface with `terraform import` using `space_id/environment_id/content_type_id`. Review a refreshed plan before applying.

### Features

* **provider/content_type:** use typed list values ([82f76df](https://github.com/cysp/terraform-provider-contentful/commit/82f76df8fb3f29b5095611ca89aad10fc0633977))
* **provider/editor_interface:** model editor layout structure ([6b039a6](https://github.com/cysp/terraform-provider-contentful/commit/6b039a6932b6d4be145b722406587bd7198309c0))
* **provider/editor_interface:** use typed list values ([e58663d](https://github.com/cysp/terraform-provider-contentful/commit/e58663d00fe16d3e7f996b9ce35aacf2d76e7f36))
* **provider/personal_access_token:** use typed list value for scopes ([eded25c](https://github.com/cysp/terraform-provider-contentful/commit/eded25cdf8695b3917d61951f4e3e4259cf2ac49))
* **provider/role:** use typed list values ([5377090](https://github.com/cysp/terraform-provider-contentful/commit/53770907efedd46885e9db44814be55f0d25ec9a))
* **provider/role:** use typed map values ([ed1689c](https://github.com/cysp/terraform-provider-contentful/commit/ed1689cf2ee5682a43b0158a4368470a65494671))
* **provider/webhook:** use typed list values ([f46313d](https://github.com/cysp/terraform-provider-contentful/commit/f46313df0032f29f21528a1b3ef6380937e864e7))
* **provider/webhook:** use typed map values ([01a9a3e](https://github.com/cysp/terraform-provider-contentful/commit/01a9a3e81cbf83f08806d2076e79063b9a7a0458))
* **provider:** implement generic typed list value type ([fd5144d](https://github.com/cysp/terraform-provider-contentful/commit/fd5144d24202d43ed9a55b410cbd5b7ba1897273))
* **provider:** implement generic typed map value type ([ec96a53](https://github.com/cysp/terraform-provider-contentful/commit/ec96a53c60e8efdfb460d42a140018ae966d7f0a))
* **provider:** use typed list values for api key environment lists ([9139576](https://github.com/cysp/terraform-provider-contentful/commit/913957624a14251ac8dc0dd5f712b9a568aafe8d))


### Bug fixes

* **provider/typedlist:** correctly handle conversion of null and unknown list values ([c367d60](https://github.com/cysp/terraform-provider-contentful/commit/c367d601ea7253061d8788726408deb1ed0921a9))


### Tests

* **provider:** test to-object-value, value-from-object roundtrips ([bb3dd2d](https://github.com/cysp/terraform-provider-contentful/commit/bb3dd2d9177e3c29e91827dde4bb444bedee85f7))


### Refactoring

* **provider:** replace basetypes with types equivalents ([ba9d447](https://github.com/cysp/terraform-provider-contentful/commit/ba9d447d8cf12da4912d83700c4e20af153e5a96))


### Maintenance

* **deps:** bump codecov/codecov-action from 5.4.0 to 5.4.2 ([57cc758](https://github.com/cysp/terraform-provider-contentful/commit/57cc75820f2b6ac1bdc92808569412e20fee37bb))
* **deps:** bump crazy-max/ghaction-import-gpg from 6.2.0 to 6.3.0 ([8f035c4](https://github.com/cysp/terraform-provider-contentful/commit/8f035c4bf6c013ea0e153467bfa3f221f2926f33))
* **deps:** bump github.com/ogen-go/ogen from 1.10.1 to 1.12.0 ([75b0df5](https://github.com/cysp/terraform-provider-contentful/commit/75b0df519c66043d6c3220000295b96f7343bc7d))
* **deps:** bump golang.org/x/net from 0.37.0 to 0.38.0 ([70d8f96](https://github.com/cysp/terraform-provider-contentful/commit/70d8f96543cf421c06646b410516ae9117bd4483))
* **deps:** bump goreleaser/goreleaser-action from 6.2.1 to 6.3.0 ([82696af](https://github.com/cysp/terraform-provider-contentful/commit/82696af551a7e35182775217c1d5d264623c6a3e))
* **deps:** bump indirect dependencies ([92062bb](https://github.com/cysp/terraform-provider-contentful/commit/92062bbc1c8e4c98b96605dd1ed3c9f8623f0ecb))
* **github/workflows/test:** test with terraform 1.11 ([cb7980a](https://github.com/cysp/terraform-provider-contentful/commit/cb7980a1c3bb98fcd7d90ca9058ad67f43ff0bd4))

## [0.0.20](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.19...v0.0.20) (2025-03-28)


### Features

* **contentful-management-go:** support space enablements ([5905e13](https://github.com/cysp/terraform-provider-contentful/commit/5905e132349def19bb95769dbca775c6bcaa4b35))
* **provider:** implement management of space enablements ([554ece4](https://github.com/cysp/terraform-provider-contentful/commit/554ece4bd3b679fab99b0c86c9d0735b9a4bd175))


### Style

* format yaml files ([39d9c79](https://github.com/cysp/terraform-provider-contentful/commit/39d9c79e0dbc061c87df39ff3b230fdfd6638e71))


### Maintenance

* **deps:** bump actions/setup-go from 5.3.0 to 5.4.0 ([657a3fc](https://github.com/cysp/terraform-provider-contentful/commit/657a3fcc446b19769fd01431ab098e5966abeb62))
* **deps:** bump github.com/hashicorp/terraform-plugin-testing ([4e4bf69](https://github.com/cysp/terraform-provider-contentful/commit/4e4bf695bebeb5295446ea962c329904518323f9))
* **deps:** bump golangci/golangci-lint-action from 6.5.1 to 6.5.2 ([4f6e9e6](https://github.com/cysp/terraform-provider-contentful/commit/4f6e9e625e92ba0a17f2b7bffbe2c4f8028ca464))
* **deps:** bump golangci/golangci-lint-action from 6.5.2 to 7.0.0 ([7eba0b3](https://github.com/cysp/terraform-provider-contentful/commit/7eba0b30a98bf0057598fbc3bd81116478d91dda))

## [0.0.19](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.18...v0.0.19) (2025-03-17)


### Features

* **provider/webhook:** respect identifiers in responses and synthesise a standard resource id attribute ([9856716](https://github.com/cysp/terraform-provider-contentful/commit/985671627ca12a3d965a96f4dfc2045338b1968e))
* **provider:** remove hand-rolled panicking must functions ([90a25cd](https://github.com/cysp/terraform-provider-contentful/commit/90a25cd5e98f5c714600c43d5b02ad8e86b8df0c))
* **terraform-plugin-framework-reflection:** return error on unexpected value state ([4d1fd58](https://github.com/cysp/terraform-provider-contentful/commit/4d1fd5836980974b14a60ad48f57e48bf325062f))


### Bug fixes

* **provider/content_type:** use correct custom type for field items ([1db609d](https://github.com/cysp/terraform-provider-contentful/commit/1db609db85a7ee313deb4d011ba12882b3de5d82))
* **provider/webhook:** use correct custom value types ([e7a152d](https://github.com/cysp/terraform-provider-contentful/commit/e7a152d32d32732e5a956a43fa21f829b860ba97))
* **provider:** implement string function for all value types ([d5a5af4](https://github.com/cysp/terraform-provider-contentful/commit/d5a5af4e7b018ee225094ac81987ba2ff775c308))


### Documentation

* **webhook:** provide example resource configuration ([ad8b2a6](https://github.com/cysp/terraform-provider-contentful/commit/ad8b2a68b210af324115d1921b28aeaa70c5958e))


### Tests

* **terraform-plugin-framework-reflection:** assert behaviour given invalid value type ([3ba7acb](https://github.com/cysp/terraform-provider-contentful/commit/3ba7acb3bdbd307256590209d34224178e4747d2))


### Refactoring

* **provider/content_type_field_items:** derive object attr types from schema attributes ([c5d606e](https://github.com/cysp/terraform-provider-contentful/commit/c5d606eee755826769da74bd29dd80e2c00d2e29))
* **provider:** derive object attr types from schema attributes ([3bd5e76](https://github.com/cysp/terraform-provider-contentful/commit/3bd5e76a27dcc2038a433d37902f647fabd12f26))
* **provider:** extract values-equal function ([81909cb](https://github.com/cysp/terraform-provider-contentful/commit/81909cbac416405966bbf28e32267dbb6883c33c))
* **provider:** move set-attributes-in-value to separate package ([19c799e](https://github.com/cysp/terraform-provider-contentful/commit/19c799e52ad7d436862adc7b98f2f5907268d8f3))
* **provider:** move value-attributes-equal to separate package ([16a10ac](https://github.com/cysp/terraform-provider-contentful/commit/16a10acb3011d77e237347173d7bb34e4cb97328))
* **provider:** move value-to-object-value to separate package ([fcf8885](https://github.com/cysp/terraform-provider-contentful/commit/fcf88851fa4430b53c984b316bd8e628ab1768de))
* **provider:** move value-to-terraform-value to separate package ([7d5ffe2](https://github.com/cysp/terraform-provider-contentful/commit/7d5ffe26a7a3a5de627a8d6071d0b8510848344f))


### Style

* **provider:** condense custom value type implementations ([88d297e](https://github.com/cysp/terraform-provider-contentful/commit/88d297e23b4d0177bc55d6293aedb6f1cff0f9f0))


### Maintenance

* **deps:** bump github.com/ogen-go/ogen from 1.10.0 to 1.10.1 ([7fa2529](https://github.com/cysp/terraform-provider-contentful/commit/7fa2529053861f458fd3d37142afab37ed8bb0a2))
* **deps:** bump go to 1.24.1 ([3613cd4](https://github.com/cysp/terraform-provider-contentful/commit/3613cd42e8214b8854a8d669bf5b039ed5886d5c))
* **deps:** bump golangci/golangci-lint-action from 6.5.0 to 6.5.1 ([d00d76b](https://github.com/cysp/terraform-provider-contentful/commit/d00d76b190d357f5618ec3d59dab624d32e42dc6))
* **deps:** bump indirect dependencies ([8320ab6](https://github.com/cysp/terraform-provider-contentful/commit/8320ab6fe2350fa4aabc31fac2200d5886427eb8))
* **provider/content_type:** remove unused to-object-value-must function ([48dc921](https://github.com/cysp/terraform-provider-contentful/commit/48dc921fdceb0fd80ee0b47a9214f412da1d7a2d))
* **provider:** remove unused value-type functions from type implementations ([9e8be94](https://github.com/cysp/terraform-provider-contentful/commit/9e8be94e272e7a82ab67eaa860863a1a005f2f02))

## [0.0.18](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.17...v0.0.18) (2025-03-11)


### Features

* **contentful-management-go:** handle app definition links in app installation resource responses ([e869dda](https://github.com/cysp/terraform-provider-contentful/commit/e869dda039d62f9a0b47f7aa80df9b34fa7f1ce1))
* **contentful-management-go:** handle content type links in editor interface resource responses ([9c654cf](https://github.com/cysp/terraform-provider-contentful/commit/9c654cf6c1502f27e13aaae2c849249fcd70d511))
* **contentful-management-go:** handle space and environment identifiers in resource responses ([703bc2e](https://github.com/cysp/terraform-provider-contentful/commit/703bc2ec7605acc1e1b8c4ee3442612874c74f6d))
* **contentful-management-go:** implement a test server ([94cc35f](https://github.com/cysp/terraform-provider-contentful/commit/94cc35f48b17b1432aa812e67f18c04d11ba047d))
* **contentful-management-testserver:** test user handler ([9b7178a](https://github.com/cysp/terraform-provider-contentful/commit/9b7178a8d0242fe3270b91e6f30faa826e1f5b93))
* **provider/app_installation:** respect identifiers in responses ([67b8c38](https://github.com/cysp/terraform-provider-contentful/commit/67b8c38752aba120f76b8f04b039bd553ad43391))
* **provider/app_installation:** synthesise a standard resource id attribute ([c90459b](https://github.com/cysp/terraform-provider-contentful/commit/c90459becc93db625910d56ea8d1cb62ddbcf11b))
* **provider/content_type:** respect identifiers in responses and synthesise a standard resource id attribute ([c60d419](https://github.com/cysp/terraform-provider-contentful/commit/c60d41949c04c0fb219fe3490da53e44819bb5bd))
* **provider/delivery_api_key:** respect identifiers in responses ([f3601f1](https://github.com/cysp/terraform-provider-contentful/commit/f3601f1fac5a9e346bd5eb9d2ec5c1000e3408fb))
* **provider/delivery_api_key:** synthesise a standard resource id attribute ([2986e35](https://github.com/cysp/terraform-provider-contentful/commit/2986e3502b2c6ac4c7df6527ec1d33840534457b))
* **provider/editor_interface:** respect identifiers in responses and synthesise a standard resource id attribute ([f67c061](https://github.com/cysp/terraform-provider-contentful/commit/f67c061bf372b6ca3b02e344379b59560de1bbc4))
* **provider/preview_api_key:** respect identifiers in responses ([b45b594](https://github.com/cysp/terraform-provider-contentful/commit/b45b594106ab413b3ab78dadafdce052acfefaa8))
* **provider/role_model:** respect identifiers in responses and synthesise a standard resource id attribute ([8315c32](https://github.com/cysp/terraform-provider-contentful/commit/8315c327dcba157937920f9b44f3f53ebb815bd4))
* **provider:** accept server url and access token as provider options ([a6c0cc3](https://github.com/cysp/terraform-provider-contentful/commit/a6c0cc310d7abc89775a46b701c8eee653a967a0))
* **provider:** allow injection of http client ([3a04efd](https://github.com/cysp/terraform-provider-contentful/commit/3a04efdd72d587f9e321e1361724340f3dd16ba2))
* **provider:** introduce mockability of resource tests ([5fbc1d2](https://github.com/cysp/terraform-provider-contentful/commit/5fbc1d2cb0075765f73fcc073655aa533126c533))
* **provider:** use hand-rolled provider model type, remove tfplugingen ([6b22d65](https://github.com/cysp/terraform-provider-contentful/commit/6b22d65e0817f7fa621ad4d178dd190bcf3b7951))


### Bug fixes

* **contentful-management-go:** correct nullability of content_type.description ([8ac03a7](https://github.com/cysp/terraform-provider-contentful/commit/8ac03a788c78f4f876608ff5f7041ee900cbb32b))


### Tests

* **provider/app_installation:** simplify test module variables ([9e79b40](https://github.com/cysp/terraform-provider-contentful/commit/9e79b408f6144e10b276d9eac8584fc166faff85))
* **provider/attr_values:** correctly implement invalid attr type ([2237e0c](https://github.com/cysp/terraform-provider-contentful/commit/2237e0ccd0c551e3983401bcb7afc0e7f4bc1652))
* **provider/delivery_api_key:** clean up after introduction of synthesised id attribute ([79b83c1](https://github.com/cysp/terraform-provider-contentful/commit/79b83c17c5f1956fb57d0860c10bf1d5063b8377))
* **provider/role:** implement mocked role resource test ([4f68a37](https://github.com/cysp/terraform-provider-contentful/commit/4f68a378bfdb1382271a2ba6727c3f58fb2f7fb5))
* **provider/role:** test deleting a deleted resource ([2869e35](https://github.com/cysp/terraform-provider-contentful/commit/2869e35ab4ef3d2da2495d19a7a5ec0bcf932d35))
* **provider:** consolidate model type equals tests ([56e36d4](https://github.com/cysp/terraform-provider-contentful/commit/56e36d43005526ad0a3fe1b736c1884e44dbda47))
* **provider:** consolidate model value from terraform value tests ([28a96c3](https://github.com/cysp/terraform-provider-contentful/commit/28a96c3ed359a37ed8dfddf44bb1cb5d94ae67a7))
* **provider:** implement mocked resource tests ([062287f](https://github.com/cysp/terraform-provider-contentful/commit/062287fdd19f0d638159598b1648a555967da3c4))


### Refactoring

* **contentful-management-go:** simplify base-sys-with-space-environment ([f434b2a](https://github.com/cysp/terraform-provider-contentful/commit/f434b2a246fd66705fcc2bf9d1da466968442134))
* **contentful-management-go:** simplify request payload types ([48afda0](https://github.com/cysp/terraform-provider-contentful/commit/48afda023bc72618472a080b53cda1a0caec809d))
* **provider/app_installation_resource:** extract test input files ([8695324](https://github.com/cysp/terraform-provider-contentful/commit/8695324dfe289778b718d903ac188ae14bf04b77))
* **provider/app_installation:** use hand-rolled model type ([001ed88](https://github.com/cysp/terraform-provider-contentful/commit/001ed885640801d0382b130c7fd0e892ebf2afbe))
* **provider/content_type_resource:** extract test input files ([2e06f30](https://github.com/cysp/terraform-provider-contentful/commit/2e06f30da8957c365e5d9a2a7a4a8147421110c2))
* **provider/content_type:** use hand-rolled model types ([d35e5a4](https://github.com/cysp/terraform-provider-contentful/commit/d35e5a497f1af016408699a689ec3d7d0080365e))
* **provider/delivery_api_key_resource:** extract test input files ([0465532](https://github.com/cysp/terraform-provider-contentful/commit/04655320a400df1b45b626427abbbdd7e14bd524))
* **provider/delivery_api_key:** use hand-rolled model type ([0c392f9](https://github.com/cysp/terraform-provider-contentful/commit/0c392f9a32a9efa12c5efb9172f62a0d3f76ae8c))
* **provider/editor_interface_resource:** extract test input files ([0c4f241](https://github.com/cysp/terraform-provider-contentful/commit/0c4f241e3bd18c46239c95f282e2752a8babec79))
* **provider/editor_interface:** use hand-rolled model types ([44e852d](https://github.com/cysp/terraform-provider-contentful/commit/44e852d8227d8b86833d6d03a26f5a0db346cca2))
* **provider/personal_access_token_resource:** extract test input files ([41d55a9](https://github.com/cysp/terraform-provider-contentful/commit/41d55a9da864220b1aadc640e60a28b6e25d924e))
* **provider/personal_access_token:** use hand-rolled model type ([8e32a21](https://github.com/cysp/terraform-provider-contentful/commit/8e32a21a1286d08af8d061ec44fabae948dda7a2))
* **provider/preview_api_key_data_source:** extract test input files ([c18af74](https://github.com/cysp/terraform-provider-contentful/commit/c18af74e612a9df4666c9b5f07bc5ecdf6b3212e))
* **provider/preview_api_key:** use hand-rolled model type ([ae2ede1](https://github.com/cysp/terraform-provider-contentful/commit/ae2ede1eaa82776e2c0399200f303ff56e88e110))
* **provider/role_resource:** extract test input files ([02c68e3](https://github.com/cysp/terraform-provider-contentful/commit/02c68e332b8021c4f0a69e2739e5110570165dcb))
* **provider/role:** use hand-rolled resource model ([55f6f88](https://github.com/cysp/terraform-provider-contentful/commit/55f6f88f2f779a027a9766544923597c066ce33a))
* **provider/webhook_resource:** extract test input files ([f0ac95c](https://github.com/cysp/terraform-provider-contentful/commit/f0ac95c58ad155174dcbe53b3d0d04d7f0b955a2))
* **provider/webhook:** reorganise ([709e561](https://github.com/cysp/terraform-provider-contentful/commit/709e5619851f1d74403d80780b96327133dfd81f))
* **provider/webhook:** use hand-rolled header type ([6a9d27c](https://github.com/cysp/terraform-provider-contentful/commit/6a9d27cf2f606b53077e1e9bb33c642ef3d895b4))
* **provider/webhook:** use hand-rolled resource model ([7de437d](https://github.com/cysp/terraform-provider-contentful/commit/7de437dc689f076970005c89c7b447c7e3daa3ed))
* **provider/webhook:** use hand-rolled transformation type ([55b0236](https://github.com/cysp/terraform-provider-contentful/commit/55b0236ca582eb6f0bd4373841012ba3ccdc9420))
* **provider:** colocate model and schema definitions ([eb13d11](https://github.com/cysp/terraform-provider-contentful/commit/eb13d113ee571791140ae64a332e14d7f7d81bac))
* **provider:** derive terraform attribute types from object attribute types ([a3b2e6f](https://github.com/cysp/terraform-provider-contentful/commit/a3b2e6f63ab2b6e41b30266e286a6acbd3894636))
* **provider:** increase allowed cyclomatic complexity to 20 ([13e6b8f](https://github.com/cysp/terraform-provider-contentful/commit/13e6b8fe4a8c9429e3fead96d0946af6bff5c947))
* **provider:** reorganise provider instantiation ([988a274](https://github.com/cysp/terraform-provider-contentful/commit/988a274259cd562c2ad4e0c5204199f14045a523))
* **provider:** shorten contentful-management-go's import alias to cm ([e9facce](https://github.com/cysp/terraform-provider-contentful/commit/e9facced3b8b0b0394687519e93f6ecf5dae9716))
* **provider:** use reflection to compare model values ([22f32d2](https://github.com/cysp/terraform-provider-contentful/commit/22f32d28443f9d68f32f3640b969012ff6f02c28))
* **provider:** use reflection to construct model values ([97581b1](https://github.com/cysp/terraform-provider-contentful/commit/97581b1c14db1ea4969e8d328d76b4a87c9bcb4d))
* **provider:** use reflection to construct object values ([a76b794](https://github.com/cysp/terraform-provider-contentful/commit/a76b794dd6dedb36106e517fcb800e74662b5996))
* **provider:** use reflection to construct terraform values ([f33ccdb](https://github.com/cysp/terraform-provider-contentful/commit/f33ccdba71251af10bc867df1e926eda52cd85c2))


### Style

* **provider/app_installation:** align variable naming with fields type ([80d3e65](https://github.com/cysp/terraform-provider-contentful/commit/80d3e65bab024b1dbfc4b134bc859e84369403be))


### Maintenance

* **codecov:** align component and project coverage targets ([d5023b4](https://github.com/cysp/terraform-provider-contentful/commit/d5023b4f9d2cad61fe079508a46de939113f887b))
* **codecov:** include terraform codegenerated code ([b5b84ff](https://github.com/cysp/terraform-provider-contentful/commit/b5b84ffebdb0773c91600aa28b8c8f2266a4cd8d))
* **codecov:** update comment style ([6955e44](https://github.com/cysp/terraform-provider-contentful/commit/6955e44b996d31e2c3c0235b33797676727050d3))
* **contentful-management-testserver:** remove unused error response code ([538098b](https://github.com/cysp/terraform-provider-contentful/commit/538098b333acb988422f56f3dcbef9fa66ca01e5))
* **deps:** bump codecov/codecov-action from 5.3.1 to 5.4.0 ([2edd021](https://github.com/cysp/terraform-provider-contentful/commit/2edd021e4f399f0aee9ac67d56919eb2e0326266))
* **deps:** bump github.com/hashicorp/terraform-plugin-docs ([6199006](https://github.com/cysp/terraform-provider-contentful/commit/61990066493d2fb2564c49290159418999f72a6d))
* **deps:** bump github.com/hashicorp/terraform-plugin-framework ([ac1b564](https://github.com/cysp/terraform-provider-contentful/commit/ac1b564823160e1b6c5ce73e6ee3159bd46eb066))
* **deps:** bump github.com/hashicorp/terraform-plugin-framework ([7b45e67](https://github.com/cysp/terraform-provider-contentful/commit/7b45e675bbba6ebb18a3c8f48035b47786431b14))
* **deps:** bump go to 1.24 ([37826e8](https://github.com/cysp/terraform-provider-contentful/commit/37826e8bf50362f69532268347ff993d6302f148))
* **deps:** bump golangci/golangci-lint-action from 6.3.0 to 6.3.2 ([da3e2f9](https://github.com/cysp/terraform-provider-contentful/commit/da3e2f99f606a17d73a6bd8f059b9eab2f84f9e3))
* **deps:** bump golangci/golangci-lint-action from 6.3.2 to 6.3.3 ([b23f46b](https://github.com/cysp/terraform-provider-contentful/commit/b23f46b2334dfa5b68edb5910eeb521fa5cc3eff))
* **deps:** bump golangci/golangci-lint-action from 6.3.3 to 6.4.1 ([a8b3ec6](https://github.com/cysp/terraform-provider-contentful/commit/a8b3ec6a216b1e5d184273beef7041d3780e4bce))
* **deps:** bump golangci/golangci-lint-action from 6.4.1 to 6.5.0 ([1642941](https://github.com/cysp/terraform-provider-contentful/commit/164294162b5ee250717c69d13f22b82427cb4da6))
* **deps:** bump goreleaser/goreleaser-action from 6.1.0 to 6.2.1 ([8317b62](https://github.com/cysp/terraform-provider-contentful/commit/8317b62b2398723de9d715f11f139ee6b0996aee))
* **deps:** bump indirect dependencies ([29e5653](https://github.com/cysp/terraform-provider-contentful/commit/29e56539cf8357a28c795c9a3978be3b8456034c))
* **github/workflows/golangci:** bump golangci-lint to v1.64.6 ([e801f68](https://github.com/cysp/terraform-provider-contentful/commit/e801f6836d890eb9cf28514cf542ca6527f20102))
* **github/workflows/golangci:** report all issues ([5c64ded](https://github.com/cysp/terraform-provider-contentful/commit/5c64ded3534e3d625216ebc3e022a3e79a4a71d2))
* **github/workflows/golangci:** skip cache ([b89ea7c](https://github.com/cysp/terraform-provider-contentful/commit/b89ea7c6ff2acf05ee8dd5acf2f967a92c837723))
* **github/workflows:** bump golangci-lint to 1.64.4 ([55c0639](https://github.com/cysp/terraform-provider-contentful/commit/55c0639b5ae504194073b5e803fa4745845c50af))
* **github/workflows:** run mocked resource tests ([cc5c505](https://github.com/cysp/terraform-provider-contentful/commit/cc5c5051d15b5c1ae7ad839a8de41a031191e4f9))
* **github/workflows:** test against terraform 1.10 ([b006ff7](https://github.com/cysp/terraform-provider-contentful/commit/b006ff7cf97db5b6aa3ae3a302e4653af3cbf24b))
* **golangci:** update configuration ([0e4e447](https://github.com/cysp/terraform-provider-contentful/commit/0e4e4470511573edfa5426427c98c3d362e7c56c))
* **goreleaser:** update configuration for archives.formats ([d1f787d](https://github.com/cysp/terraform-provider-contentful/commit/d1f787df089232bb216b1258534457e5cd9d0749))
* **provider/webhook_resource_test:** update test webhook id ([5e96251](https://github.com/cysp/terraform-provider-contentful/commit/5e962517eae0cae54dd7a4e71b213c1cbfeba7e3))
* **provider:** ignore duplication amongst type definitions ([efcb2f2](https://github.com/cysp/terraform-provider-contentful/commit/efcb2f2d9a1002b50742e7bb841c917c5de08af2))
* **workflows/release:** attest built artifacts ([5a133fd](https://github.com/cysp/terraform-provider-contentful/commit/5a133fd232f4a0bd5ebed1e6e3c0bffaf5f44e89))

## [0.0.17](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.16...v0.0.17) (2025-02-09)


### Features

* introduce webhook resource ([c4f28b9](https://github.com/cysp/terraform-provider-contentful/commit/c4f28b94b43611b2777da25a1d49e913b82d2293))


### Tests

* **provider:** use jsoneq assertions where sensible ([55b84e7](https://github.com/cysp/terraform-provider-contentful/commit/55b84e7c23ecf777da0e0c8610edf39b457e3fd2))


### Maintenance

* **deps:** bump actions/setup-go from 5.2.0 to 5.3.0 ([93e8da5](https://github.com/cysp/terraform-provider-contentful/commit/93e8da5d4610c9eb79bfcd2d861a8b7f195305e5))
* **deps:** bump codecov/codecov-action from 5.1.2 to 5.2.0 ([c28d28f](https://github.com/cysp/terraform-provider-contentful/commit/c28d28f7daa95253b6a109aa9611188d4306f45d))
* **deps:** bump codecov/codecov-action from 5.2.0 to 5.3.0 ([4714a74](https://github.com/cysp/terraform-provider-contentful/commit/4714a74faccaf58936d9a43dcbe696c7cf56a7fe))
* **deps:** bump codecov/codecov-action from 5.3.0 to 5.3.1 ([d939bd2](https://github.com/cysp/terraform-provider-contentful/commit/d939bd2e01f75661b487fdc85fc589c15f20a9f1))
* **deps:** bump github.com/hashicorp/terraform-plugin-go ([2b1e481](https://github.com/cysp/terraform-provider-contentful/commit/2b1e4811eafb04e797dad4b40a8c44b2a28d15a5))
* **deps:** bump github.com/ogen-go/ogen from 1.8.1 to 1.9.0 ([bf9be09](https://github.com/cysp/terraform-provider-contentful/commit/bf9be097a963b880205643316b316c31161e9d13))
* **deps:** bump github.com/ogen-go/ogen from 1.9.0 to 1.10.0 ([2dad9a9](https://github.com/cysp/terraform-provider-contentful/commit/2dad9a922bc2b1cc90030881e7f4f973407f8a0b))
* **deps:** bump golangci/golangci-lint-action from 6.1.1 to 6.2.0 ([5c5970b](https://github.com/cysp/terraform-provider-contentful/commit/5c5970b557bea044f3661a689ec5246ef1cf1dcb))
* **deps:** bump golangci/golangci-lint-action from 6.2.0 to 6.3.0 ([bab738b](https://github.com/cysp/terraform-provider-contentful/commit/bab738b3e0864787489eaac43c814593b1e62907))
* **deps:** bump indirect dependencies ([0210528](https://github.com/cysp/terraform-provider-contentful/commit/0210528d7f2301fb96248ec82f6728d6b6c98022))
* **deps:** bump indirect dependencies ([e54d573](https://github.com/cysp/terraform-provider-contentful/commit/e54d573251b412d49f4ae9ecd6709c239c2964ab))
* **deps:** bump indirect dependencies ([9f0ea0c](https://github.com/cysp/terraform-provider-contentful/commit/9f0ea0c9fe52f1fe6db9b8155d74df83523b91b6))
* **github/workflows:** setup terraform before generating code ([e52476e](https://github.com/cysp/terraform-provider-contentful/commit/e52476e500894533fbe0a40a315210128b09be75))
* **golangci:** remove deprecated linters ([593879f](https://github.com/cysp/terraform-provider-contentful/commit/593879f3b2de635ffdccf4fe4fc80cbcacaa5cf8))

## [0.0.16](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.15...v0.0.16) (2024-12-21)

**Editor Interfaces** — Omitting `controls`, `sidebar` or their widget settings can now plan to remove existing values. Configure the values you want to keep before applying.


### Features

* **provider/content_type:** introduce default argument values ([a5859c8](https://github.com/cysp/terraform-provider-contentful/commit/a5859c8b3dab5e2b9b8a59b4161dd82a89c7c397))
* **provider/delivery_api_key:** preserve state value for access token ([c03388e](https://github.com/cysp/terraform-provider-contentful/commit/c03388ea5dd5e2ad07eca6bacec78609b3d0ed4a))
* **provider/delivery_api_key:** preserve state value for environments ([0f1674b](https://github.com/cysp/terraform-provider-contentful/commit/0f1674b5d7d4da543a82fc19b8dde402491d4a1f))
* **provider/delivery_api_key:** preserve state value for preview api key id ([64ce828](https://github.com/cysp/terraform-provider-contentful/commit/64ce82895fabc7e1db2f8b287df5cac26eeeff5a))
* **provider/editor_interface:** implement editor layouts and groups ([6b614ee](https://github.com/cysp/terraform-provider-contentful/commit/6b614eed8ebb5cf89531404b3c1c53877a75c45c))
* **provider/editor_interface:** reduce computed arguments ([a3107dc](https://github.com/cysp/terraform-provider-contentful/commit/a3107dcdc01cbb0bacceb5f000aeecaae6c9dc4a))


### Tests

* **provider/preview_api_key:** test reading a nonexistent api key ([fe79b46](https://github.com/cysp/terraform-provider-contentful/commit/fe79b46a4327324950d497ef39fb48fe586f265c))


### Refactoring

* **contentful-management-go:** hoist parameter declarations ([85d39ae](https://github.com/cysp/terraform-provider-contentful/commit/85d39aedd2b38b7586b4443952d582275ed876d2))


### Maintenance

* **codecov:** configure components ([7aa0c48](https://github.com/cysp/terraform-provider-contentful/commit/7aa0c48875c878df8faa7e755a2a46fd011d26cc))
* **deps:** bump actions/setup-go from 5.1.0 to 5.2.0 ([172ccd1](https://github.com/cysp/terraform-provider-contentful/commit/172ccd1a5c01801a0520ec3d1d3fb441e17aefa4))
* **deps:** bump codecov/codecov-action from 4.6.0 to 5.0.2 ([0bb0753](https://github.com/cysp/terraform-provider-contentful/commit/0bb0753775c36e002b3850188487f13e11e5c2ff))
* **deps:** bump codecov/codecov-action from 5.0.2 to 5.0.7 ([a5f45f0](https://github.com/cysp/terraform-provider-contentful/commit/a5f45f0f671f4513f1afcb7762c041c80f61b633))
* **deps:** bump codecov/codecov-action from 5.0.7 to 5.1.1 ([6337ee4](https://github.com/cysp/terraform-provider-contentful/commit/6337ee4e1b2febe1b686c6dc445aa3c36603a7eb))
* **deps:** bump codecov/codecov-action from 5.1.1 to 5.1.2 ([5335181](https://github.com/cysp/terraform-provider-contentful/commit/5335181ac27acc3e4b752bbef3658cf4f631afaa))
* **deps:** bump github.com/hashicorp/terraform-plugin-docs ([8c6d6b6](https://github.com/cysp/terraform-provider-contentful/commit/8c6d6b6e3775b30e93ccb7cd8df54fed97a00540))
* **deps:** bump github.com/hashicorp/terraform-plugin-testing ([0b38497](https://github.com/cysp/terraform-provider-contentful/commit/0b38497c1dd3c77b9a4eaf910076d81350a022c6))
* **deps:** bump github.com/ogen-go/ogen from 1.6.0 to 1.8.1 ([a18069f](https://github.com/cysp/terraform-provider-contentful/commit/a18069f60f6f720edb7d943d21139cc8a76fe57e))
* **deps:** bump github.com/stretchr/testify from 1.9.0 to 1.10.0 ([92bbaa9](https://github.com/cysp/terraform-provider-contentful/commit/92bbaa973f332276b3b1b77f4713392577241607))
* **deps:** bump golang.org/x/crypto from 0.29.0 to 0.31.0 ([dd25c05](https://github.com/cysp/terraform-provider-contentful/commit/dd25c0596cc44015ad767dbb2e715949f0bffc5a))
* **deps:** bump indirect dependencies ([4944b6d](https://github.com/cysp/terraform-provider-contentful/commit/4944b6d96601256d42ab9bbcccf340a3bbff152f))
* **deps:** bump indirect dependencies ([a50f794](https://github.com/cysp/terraform-provider-contentful/commit/a50f79460d6338b193ce62dab9820e30f7d69569))
* **deps:** bump indirect dependencies ([c852118](https://github.com/cysp/terraform-provider-contentful/commit/c852118547753517b62f57b548dddf1c9dc17809))

## [0.0.15](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.14...v0.0.15) (2024-11-10)


### Features

* **contentful-management-go:** implement role management ([013c01d](https://github.com/cysp/terraform-provider-contentful/commit/013c01df160ab884db97162d2f24ce48d7b640c6))
* make opaque json fragment fields more opaque ([b1b89a3](https://github.com/cysp/terraform-provider-contentful/commit/b1b89a30bf3c6ee831719bac8084c26536ad1778))
* **provider:** implement role management ([8910673](https://github.com/cysp/terraform-provider-contentful/commit/8910673c417845d6f3ef1c3af90653b4fb6db298))


### Tests

* **contentful-management-go:** increase coverage of optnilstring utility ([68d22ca](https://github.com/cysp/terraform-provider-contentful/commit/68d22caca1c75747d32d987ed9969e9da56ac782))
* **provider/environment_links:** improve coverage ([62052a9](https://github.com/cysp/terraform-provider-contentful/commit/62052a92487a0baba31cbbd80a516b4f80afd8c2))


### Maintenance

* **deps:** bump github.com/hashicorp/terraform-plugin-docs ([1da397a](https://github.com/cysp/terraform-provider-contentful/commit/1da397a1e718dac152e79578516a1792aab2dcfc))
* **deps:** bump github.com/hashicorp/terraform-plugin-framework ([1525443](https://github.com/cysp/terraform-provider-contentful/commit/152544358b666934e69135d29be7bd454bc6ebef))
* **deps:** bump github.com/ogen-go/ogen from 1.5.0 to 1.6.0 ([38cb19b](https://github.com/cysp/terraform-provider-contentful/commit/38cb19b8358c3e41725b9a97f79ce5b9e73ddb1e))
* **deps:** bump goreleaser/goreleaser-action from 6.0.0 to 6.1.0 ([c30ceba](https://github.com/cysp/terraform-provider-contentful/commit/c30ceba42a50d2f898eb72ee6589a577df945e09))
* **deps:** bump indirect dependencies ([bd71211](https://github.com/cysp/terraform-provider-contentful/commit/bd71211af5544e5a65f41e6845094d84d98116cb))

## [0.0.14](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.13...v0.0.14) (2024-10-31)


### ⚠ BREAKING CHANGES

* **Delivery API keys** — `preview_api_key_id` is now read-only. Remove it from `contentful_delivery_api_key` arguments and reference the value returned by Contentful.

### Features

* **provider:** add missing resource deletion request logging ([4dc5c9c](https://github.com/cysp/terraform-provider-contentful/commit/4dc5c9c4a53790ae0e668d7c0f19e32566e3026e))


### Bug fixes

* **provider/delivery_api_key_resource:** mark preview_api_key_id as read-only ([6ee746f](https://github.com/cysp/terraform-provider-contentful/commit/6ee746f615e5dd9e84c0002794ea6b951d18cff1))


### Maintenance

* **deps:** bump crazy-max/ghaction-import-gpg from 6.1.0 to 6.2.0 ([4a72bf6](https://github.com/cysp/terraform-provider-contentful/commit/4a72bf62968aaf37cee2ee7c62bdf6160e0b778e))
* **deps:** bump github.com/hashicorp/terraform-plugin-go ([0a0543e](https://github.com/cysp/terraform-provider-contentful/commit/0a0543e2a387abd315339b247dcebd8b07b20446))

## [0.0.13](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.12...v0.0.13) (2024-10-26)


### Documentation

* **resources/personal_access_token:** add example resource definition and import ([8de4226](https://github.com/cysp/terraform-provider-contentful/commit/8de4226ad91588179633a2f513a31dacacdda952))

## [0.0.12](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.11...v0.0.12) (2024-10-26)


### Features

* **contentful-management-go:** support personal access tokens ([4aae71f](https://github.com/cysp/terraform-provider-contentful/commit/4aae71fea56bf301e2ccdc1f6f4d783315b3c92c))
* **provider:** implement personal access token management ([e073256](https://github.com/cysp/terraform-provider-contentful/commit/e073256163423d94413882fc3f5c8c49819a9b4d))


### Refactoring

* name delivery api key operation ids more semantically ([f1445db](https://github.com/cysp/terraform-provider-contentful/commit/f1445db9884ef2554f624df86c40e5dac6a6f8ba))


### Style

* **specification:** reorder for renamed delivery api key resource ([5fe8340](https://github.com/cysp/terraform-provider-contentful/commit/5fe83406563001e9485fb74e447c0759e2834b42))


### Maintenance

* **deps:** bump actions/checkout from 4.2.1 to 4.2.2 ([a51b923](https://github.com/cysp/terraform-provider-contentful/commit/a51b9237b35f3eef284a4784cb56b19141f5b4ca))
* **deps:** bump actions/setup-go from 5.0.2 to 5.1.0 ([c82dd26](https://github.com/cysp/terraform-provider-contentful/commit/c82dd265771855b94769cf621daa3b0a81e5ec15))
* **deps:** bump github.com/ogen-go/ogen from 1.4.1 to 1.5.0 ([12eae34](https://github.com/cysp/terraform-provider-contentful/commit/12eae34d9349b435c3aef60a33aef44ffa503787))
* **deps:** bump indirect dependencies ([e058fd7](https://github.com/cysp/terraform-provider-contentful/commit/e058fd7a10958f50e995e43432230ea735800783))

## [0.0.11](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.10...v0.0.11) (2024-10-14)


### Documentation

* **provider:** document provider and entities ([28fe0cb](https://github.com/cysp/terraform-provider-contentful/commit/28fe0cbaeb51eb70c723be332c65e1623b8f1746))

## [0.0.10](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.9...v0.0.10) (2024-10-12)


### Features

* **contentful-management-go:** support api key management ([6f531f7](https://github.com/cysp/terraform-provider-contentful/commit/6f531f71851706ded7dcdb3c702cb66eda96740c))
* **provider:** introduce api key management ([c56f794](https://github.com/cysp/terraform-provider-contentful/commit/c56f7949372d3eacdea0bc780120d8001d5dfea2))


### Tests

* **provider:** test importing a non-existent delivery api key ([c06ef1c](https://github.com/cysp/terraform-provider-contentful/commit/c06ef1c59ff6e0279d692924e7cfe1bc2c19a608))


### Maintenance

* **codecov:** configure coverage thresholds ([7674a53](https://github.com/cysp/terraform-provider-contentful/commit/7674a5322e9919ffb749d261cf9cda45fa02cb15))
* **deps:** bump actions/checkout from 4.2.0 to 4.2.1 ([4f27017](https://github.com/cysp/terraform-provider-contentful/commit/4f27017cf793368c9994c23245ef36ad40ca0937))
* **deps:** bump codecov/codecov-action from 4.5.0 to 4.6.0 ([8a4bba2](https://github.com/cysp/terraform-provider-contentful/commit/8a4bba2916b509eac19670ecc840e39eef48f40e))
* **deps:** bump golangci/golangci-lint-action from 6.1.0 to 6.1.1 ([52e4441](https://github.com/cysp/terraform-provider-contentful/commit/52e444132796351ca87fb6a86c53377294a9180c))

## [0.0.9](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.8...v0.0.9) (2024-09-29)


### Features

* **provider/app_installation:** allow acceptance of marketplace app terms and conditions ([2a3d956](https://github.com/cysp/terraform-provider-contentful/commit/2a3d956e693ef5f815242599b78b63aa3ea72704))


### Maintenance

* **deps:** bump actions/checkout from 4.1.7 to 4.2.0 ([8e8e164](https://github.com/cysp/terraform-provider-contentful/commit/8e8e16446971e7cd859c8e6ccf41979b97fea876))
* **deps:** bump github.com/hashicorp/terraform-plugin-codegen-framework ([9238b3c](https://github.com/cysp/terraform-provider-contentful/commit/9238b3c88f58a463af50c3624643989b5f30b7f2))
* **deps:** bump github.com/hashicorp/terraform-plugin-framework ([41bfd30](https://github.com/cysp/terraform-provider-contentful/commit/41bfd30a6f4e7dafac529f3de425e43f9b33f7d8))
* **deps:** bump github.com/hashicorp/terraform-plugin-framework-jsontypes ([9b29d25](https://github.com/cysp/terraform-provider-contentful/commit/9b29d25294cc8c33345120085981b49bf67beb2f))
* **deps:** bump github.com/hashicorp/terraform-plugin-go ([0a90166](https://github.com/cysp/terraform-provider-contentful/commit/0a901662d75a949f04dc267c3f49ed1e6dcda591))
* **deps:** bump github.com/ogen-go/ogen from 1.2.2 to 1.3.0 ([89be916](https://github.com/cysp/terraform-provider-contentful/commit/89be916d494735ed94da52d2ed827541bcfe031c))
* **deps:** bump github.com/ogen-go/ogen from 1.3.0 to 1.4.1 ([9f55363](https://github.com/cysp/terraform-provider-contentful/commit/9f5536308cef5042b3c3137d58f859a220f343e8))
* **deps:** bump go to 1.23.1 ([4ddf59b](https://github.com/cysp/terraform-provider-contentful/commit/4ddf59b210c0329b6e428b833d90af67e512baf3))
* **deps:** bump golangci to 1.61.0 ([f1ff632](https://github.com/cysp/terraform-provider-contentful/commit/f1ff63200a6737a0574afa26b5bf580467befd06))
* **deps:** bump hashicorp/setup-terraform from 3.1.1 to 3.1.2 ([1ef45d1](https://github.com/cysp/terraform-provider-contentful/commit/1ef45d14f32bd3aa9c02fedb51a1dfd55c807f7e))
* **deps:** bump indirect dependencies ([0c979eb](https://github.com/cysp/terraform-provider-contentful/commit/0c979eb0343aadf1ff54dcd4cbee3fdab135c09e))
* **deps:** bump indirect dependencies ([9a122e7](https://github.com/cysp/terraform-provider-contentful/commit/9a122e7f3231b4f1d8fc3e9626cbce425c70e75b))
* **deps:** bump indirect dependencies ([315336d](https://github.com/cysp/terraform-provider-contentful/commit/315336d3f3746793e8c75b795cdabbad1d10d296))

## [0.0.8](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.7...v0.0.8) (2024-08-12)


### Features

* **provider:** mark provider access token as a sensitive value ([a2ea215](https://github.com/cysp/terraform-provider-contentful/commit/a2ea21533ed5beef87368ac37eb2f979eda1ec39))


### Bug fixes

* **provider/app_installation:** use correct resource name in logs ([ac3be2f](https://github.com/cysp/terraform-provider-contentful/commit/ac3be2f0329a26832f54ca24fcd1de370950e984))
* **provider/content_type:** check for errors creating request body ([db7627f](https://github.com/cysp/terraform-provider-contentful/commit/db7627f6ec354a6a09561f48709418d708b811cf))
* **provider/editor_interface:** check for errors creating request body ([eea912c](https://github.com/cysp/terraform-provider-contentful/commit/eea912cde3b78c9f60a90f8fe405356d59dc5671))


### Refactoring

* **provider:** move importstate utility to provider package ([4bd650e](https://github.com/cysp/terraform-provider-contentful/commit/4bd650ebd6a6a897642cda9f0432d783449a7757))
* **provider:** reorganise generated code into provider package ([100ff48](https://github.com/cysp/terraform-provider-contentful/commit/100ff48dde7471ab45e57257d5dce53bee67bc2a))
* **provider:** reorganise private provider data utility into provider package ([c81bda5](https://github.com/cysp/terraform-provider-contentful/commit/c81bda5fcdca67a0961a77d612e4f20345bdb795))
* **provider:** reorganise provider implementation ([fda5bf5](https://github.com/cysp/terraform-provider-contentful/commit/fda5bf5d9e68d6dfae41421e1a1d73aa9111553a))
* **provider:** reorganise provider data utility into provider package ([db90fec](https://github.com/cysp/terraform-provider-contentful/commit/db90fec6784ab54ae5a43ca02c092eb0bca2b8d2))


### Maintenance

* **deps:** bump github.com/hashicorp/terraform-plugin-framework ([202d063](https://github.com/cysp/terraform-provider-contentful/commit/202d06304745d103eafef2c70053efaf359a9938))
* **deps:** bump github.com/hashicorp/terraform-plugin-testing ([ff1d98d](https://github.com/cysp/terraform-provider-contentful/commit/ff1d98deff931e3cf8621f6d6c5fa3f7741bd9c7))
* **deps:** bump transitive dependencies ([0104782](https://github.com/cysp/terraform-provider-contentful/commit/0104782dead407f6722db9db3eff6caa3956d97e))

## [0.0.7](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.6...v0.0.7) (2024-08-07)


### Features

* **contentful-management-go:** allow content type descriptions to be nullable in responses ([6046f5f](https://github.com/cysp/terraform-provider-contentful/commit/6046f5f3ebdeb2a0f5cf42937d9950a2fd45e3b6))
* **contentful-management-go:** allow content type display fields to be nullable in responses ([4da240f](https://github.com/cysp/terraform-provider-contentful/commit/4da240fcf47fdbea2815e0186db8d65512931ac4))


### Refactoring

* **contentful-management-go:** reorganise util code ([f56321e](https://github.com/cysp/terraform-provider-contentful/commit/f56321e3cfb8dc5f74fdbcec437f20db9b9e177c))
* **provider:** consistently return diags from response decoding functions ([fbeacac](https://github.com/cysp/terraform-provider-contentful/commit/fbeacacea672228c9c77bb4f3eb4cc8bb032f29d))

## [0.0.6](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.5...v0.0.6) (2024-07-31)


### Features

* **provider:** keep track of content-type update counts, use them as offsets to editor-interface versions ([c6ca8f7](https://github.com/cysp/terraform-provider-contentful/commit/c6ca8f73cf9063e42cb86467f419944d49492033))

## [0.0.5](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.4...v0.0.5) (2024-07-31)


### Features

* **contentful-management-go:** decode arbitrary error details ([cbb2af1](https://github.com/cysp/terraform-provider-contentful/commit/cbb2af121f49589f66cecbf34e335610698ad657))
* **contentful-management-go:** introduce content type management endpoints ([d8bd8bf](https://github.com/cysp/terraform-provider-contentful/commit/d8bd8bf41a9c4f598f2f6f0d56e0b216e6b08113))
* **provider/util/jx:** escape string values ([54d12dd](https://github.com/cysp/terraform-provider-contentful/commit/54d12dd653bc0594899248523139e55af2a0afbe))
* **provider:** introduce content type resource ([28638c8](https://github.com/cysp/terraform-provider-contentful/commit/28638c860873afdd396c8e18a2e8c481040dc114))
* **provider:** use retryablehttp client ([3bfe79c](https://github.com/cysp/terraform-provider-contentful/commit/3bfe79c562e9c084a239f3ff6b17eee522d40363))


### Refactoring

* **contentful-management-go:** inject user agent by wrapping http client ([5d8eeb5](https://github.com/cysp/terraform-provider-contentful/commit/5d8eeb5cad36c440036185be29cf6557f9bc7232))
* **provider/app_installation_resource:** combine request error handling codepaths ([7a6c991](https://github.com/cysp/terraform-provider-contentful/commit/7a6c99139fbf3f86f0bb4c15d916f6d7dd88e8ae))
* **provider/content_type_resource:** combine request error handling codepaths ([e05e820](https://github.com/cysp/terraform-provider-contentful/commit/e05e8202655d146a35f44661232c4a516a4ac0cb))
* **provider/editor_interface_resource:** combine request error handling codepaths ([46f16ad](https://github.com/cysp/terraform-provider-contentful/commit/46f16ad1bbbc028b8500ba613065054bcec46830))
* **provider/util:** support storing any json marshallable value in provider private data ([53f3ad1](https://github.com/cysp/terraform-provider-contentful/commit/53f3ad17c775259efba3a94cf8195ecf299f06b6))
* **provider:** standardise model conversion implementations ([30a11ca](https://github.com/cysp/terraform-provider-contentful/commit/30a11ca47445a46e4cc9a62ff592b0647a59ed0d))


### Maintenance

* **deps:** bump golangci/golangci-lint-action from 6.0.1 to 6.1.0 ([e50a6d5](https://github.com/cysp/terraform-provider-contentful/commit/e50a6d51136e75165d0e0d586c81f3020a7b4714))
* **golangci:** bump to 1.59.1 ([5044486](https://github.com/cysp/terraform-provider-contentful/commit/50444868fd4cd479aef708950ff6948508876f64))

## [0.0.4](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.3...v0.0.4) (2024-07-23)


### Features

* **contentful-management-go:** make error message optional ([dbe8f5a](https://github.com/cysp/terraform-provider-contentful/commit/dbe8f5a23aac108a8c289e886b3549ad30f96de9))
* **contentful-management-go:** mark editor interface controls and sidebar nullable ([4ce5092](https://github.com/cysp/terraform-provider-contentful/commit/4ce509291955f0e2955174c5313e91c53b3b6c60))
* **provider/resource_editor_interface:** remove empty default controls and sidebar ([a039757](https://github.com/cysp/terraform-provider-contentful/commit/a039757c4a630e78c4203fd71cd9fe3c9f13d00d))
* **provider:** introduce diagnostic logging of requests and responses ([7670b61](https://github.com/cysp/terraform-provider-contentful/commit/7670b61184332506094a707ee843a312da8f743e))


### Bug fixes

* **provider/resource_editor_interface:** remove empty default control and sidebar item settings ([4150449](https://github.com/cysp/terraform-provider-contentful/commit/41504496ac3fcfbc3bb821918aecda2a6e4c0d25))


### Tests

* **provider/util/contentful_management:** use more realistic error detail test input ([17a97eb](https://github.com/cysp/terraform-provider-contentful/commit/17a97eba05ffb5c4b30606d6ff63d6a6aa66e943))


### Refactoring

* **contentful-management-go:** tidy base sys hierarchy ([e3236ae](https://github.com/cysp/terraform-provider-contentful/commit/e3236aec396ba2215800a60a43987b30fc1a8dae))
* **provider:** consistently use error detail utility ([3b681fc](https://github.com/cysp/terraform-provider-contentful/commit/3b681fc05b6a727e39a55f97eb75be0efb6e04a3))


### Maintenance

* **deps:** bump indirect dependencies ([203ad3a](https://github.com/cysp/terraform-provider-contentful/commit/203ad3ab16718f69904dc2ed4f61d0a89c8d85e0))
* **deps:** churn ([d9c82aa](https://github.com/cysp/terraform-provider-contentful/commit/d9c82aa643d89c2f77da4a0111d7baf5b3175e94))

## [0.0.3](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.2...v0.0.3) (2024-07-16)


### Features

* **provider:** introduce editor_interface resource ([04ef8ef](https://github.com/cysp/terraform-provider-contentful/commit/04ef8efff65fafa2c90a5d420726dedf37fa634b))


### Tests

* **provider/app_installation_model:** test body creation with invalid parameters ([373436d](https://github.com/cysp/terraform-provider-contentful/commit/373436d66bd2be9a0eb2411016a8043ccf4a22ee))
* **provider/app_installation_resource:** test importing nonexistent app installation ([1fc9431](https://github.com/cysp/terraform-provider-contentful/commit/1fc943142f926ab4ed2e1ee8138d4adf6cd6944c))


### Maintenance

* **codecov:** ignore all generated files ([4df8cb1](https://github.com/cysp/terraform-provider-contentful/commit/4df8cb1aab89bc380fb84afb700c7078574eb738))
* **codecov:** ignore main.go ([58b02b7](https://github.com/cysp/terraform-provider-contentful/commit/58b02b70c1de57e870127066c531183640c43fe4))
* **provider/app_installation_resource:** delete commented-out test assertion ([14cb98d](https://github.com/cysp/terraform-provider-contentful/commit/14cb98da19ae06a53ef777d2b9f9d83d84338a4c))

## [0.0.2](https://github.com/cysp/terraform-provider-contentful/compare/v0.0.1...v0.0.2) (2024-07-12)


### Features

* **provider/util:** introduce utility for storing integers in private resource data ([1bc7a7a](https://github.com/cysp/terraform-provider-contentful/commit/1bc7a7a092a12cf81a8e40d1d448931d7ddca51e))


### Bug fixes

* **provider/app_installation:** implement stable encoding of parameters object ([a3e8c17](https://github.com/cysp/terraform-provider-contentful/commit/a3e8c17924eeb816ed07e82ec7db3161b0b7d91f))


### Maintenance

* **deps:** bump actions/setup-go from 5.0.1 to 5.0.2 ([e206535](https://github.com/cysp/terraform-provider-contentful/commit/e206535baf2fa282a0bb01cfb90eae40f941ad98))
* **deps:** bump github.com/hashicorp/terraform-plugin-framework ([3bb86fe](https://github.com/cysp/terraform-provider-contentful/commit/3bb86fefc882f6df54804b1c410c557d59a657a7))
* **deps:** bump github.com/hashicorp/terraform-plugin-testing ([b9de3c3](https://github.com/cysp/terraform-provider-contentful/commit/b9de3c30bf6e17e528c20c48919fa7abadcc064d))

## 0.0.1 (2024-07-06)


### Features

* **contentful-management-go:** introduce client for contentful management api ([7ca41df](https://github.com/cysp/terraform-provider-contentful/commit/7ca41dffaaa7afdd002b50cae4d77390758c60ed))
* introduce contentful provider ([0b9cf45](https://github.com/cysp/terraform-provider-contentful/commit/0b9cf45570d6a3ac1c1cfc4982d6d56251c36665))
* **provider/util:** introduce utility for extracting an error detail message from an api response ([efd9722](https://github.com/cysp/terraform-provider-contentful/commit/efd9722ea51cb5aabacd102cd46d66c9ac0b5522))
* **provider:** configure contentful management client as provider data ([075b531](https://github.com/cysp/terraform-provider-contentful/commit/075b5313b92536258ce6c6862e9ad12ec341f7ce))
* **provider:** introduce app_installation resource ([dedc899](https://github.com/cysp/terraform-provider-contentful/commit/dedc899291f418e565856a55769b266643a30281))


### Maintenance

* create repository ([25aebf7](https://github.com/cysp/terraform-provider-contentful/commit/25aebf7a56e8c5f4ef27aefab2bdf800879731b4))
* **deps:** bump indirect dependencies ([da393d0](https://github.com/cysp/terraform-provider-contentful/commit/da393d041a914c0d8cb4e969b61d2c9f6c173c19))
* **github/workflows:** configure release workflow ([921b71b](https://github.com/cysp/terraform-provider-contentful/commit/921b71b84fd6113dde3a259b8401dba3c1eff547))
* go mod init ([e173199](https://github.com/cysp/terraform-provider-contentful/commit/e173199a139bf35190f4fdc467a26d63a277346d))
* license under mpl 2.0 ([cd4db04](https://github.com/cysp/terraform-provider-contentful/commit/cd4db0472c7406f9381f1344c48a5b6165d17c84))
* **test:** collect coverage from all packages ([f882d35](https://github.com/cysp/terraform-provider-contentful/commit/f882d35076afa82dc837d576d930ad144d946183))
