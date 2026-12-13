# Changelog

Release Please maintains entries for releases prepared through a release PR.
Entries through 0.0.70 preserve the existing
[GitHub release notes](https://github.com/cysp/terraform-provider-contentful/releases);
dates are UTC publication dates.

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

## [0.0.70](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.70) (2026-10-21)

### What's Changed

* test(provider): encode Live Preview Variables response fixtures by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/772
* test(provider): use model responses and literal App Action request expectations by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/771
* docs(agents): clarify test and documentation review criteria by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/773
* test: encode JSON fixtures from Go objects by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/775
* test(provider): reject ignored import assertions by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/774
* fix(provider): retry rate-limited mutations consistently by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/776
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/756
* chore: update Go and streamline development tooling by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/781
* chore(deps): bump goreleaser/goreleaser-action from 7.2.3 to 7.3.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/779
* fix(deps): select indirect requirements from go.mod by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/782
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/777
* chore(deps): bump github.com/hashicorp/terraform-json from 0.28.0 to 0.29.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/778
* fix(provider): reconcile App Installation parameters and avoid timeout-only writes by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/780
* docs(agents): define a reusable change review process by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/783


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.69...v0.0.70

## [0.0.69](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.69) (2026-09-29)

### What's Changed

* chore(deps): bump codecov/codecov-action from 7.1.0 to 7.1.1 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/759
* chore(release): bump GoReleaser to 2.18.2 by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/762
* fix(provider)!: expose App Definition data source items as an object by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/763
* fix(provider): validate App Definition locations before writes by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/764
* feat(provider): allow specified App Action IDs on create by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/767
* feat(provider): add Role discovery data sources by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/765
* feat(provider): add Content Type discovery data sources by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/766
* docs(provider): correct Content Type discovery guidance by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/769


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.68...v0.0.69

## [0.0.68](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.68) (2026-09-22)

### What's Changed

* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/750
* feat(provider): manage locales and expose locale list resource by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/512
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/751
* chore(deps): bump codecov/codecov-action from 7.0.0 to 7.1.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/752
* test(provider): consolidate lifecycle and mutation recovery tests by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/757
* feat(provider): manage App Actions and expose discovery data sources by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/755
* test(provider): verify applied imports and Locale selection guards by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/760
* docs(provider): correct signing secret coverage reference by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/761


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.67...v0.0.68

## [0.0.67](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.67) (2026-09-14)

### What's Changed

* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/748
* feat(provider): add space webhook signing secrets by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/745
* feat(provider): add configuration discovery data sources by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/747
* feat(provider): add app event subscription resource by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/746
* chore(lint): check gofumpt separately in CI by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/749


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.66...v0.0.67

## [0.0.66](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.66) (2026-09-13)

### What's Changed

* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/738
* docs(research): add App Framework resource and API reference by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/739
* docs(research): organize durable Contentful API references by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/740
* docs(research): incorporate observed Contentful response contracts by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/742
* test: strengthen and standardize provider test coverage by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/744
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/741
* docs(provider): align documentation with behavior and reader tasks by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/743


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.65...v0.0.66

## [0.0.65](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.65) (2026-09-08)

### What's Changed

* ci(test): update Terraform minor version coverage by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/732
* feat(live-preview-variables): manage environment variables documents by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/734
* fix(provider): harden lifecycle updates, logging, and state upgrades by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/735
* docs: improve provider and contributor documentation by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/736
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/733


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.64...v0.0.65

## [0.0.64](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.64) (2026-09-06)

### What's Changed

* fix(provider): report cancelled environment readiness waits by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/712
* docs: explain environment readiness and timeouts by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/714
* ci(generate): make generation reproducible by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/713
* fix(personal-access-token): preserve token on timeout update by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/715
* docs(agents): align guidance with Sol and Astra by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/716
* refactor(contentful-management-go): remove unused nullable integer conversions by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/717
* refactor(contentful-management): collapse transport client wrappers by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/719
* refactor(provider): share provider data assignment policy by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/718
* test(provider): cover opaque JSON normalization contracts by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/720
* fix(editor-interface): account for first activation during recovery by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/728
* test(provider): standardise suite execution and conventions by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/729
* test(provider): verify import and lifecycle contracts by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/730
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/731
* docs: clarify provider behavior and repository workflows by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/721
* feat(preview-environment): manage content preview platforms by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/576


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.63...v0.0.64

## [0.0.63](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.63) (2026-09-04)

### What's Changed

* fix(provider): fail closed during configuration by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/588
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/611
* chore(deps): bump github.com/hashicorp/terraform-plugin-log from 0.10.0 to 0.11.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/612
* fix(app-installation): reject unresolved request values by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/599
* fix(list): reject unresolved configuration values by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/617
* fix(entry): reject unresolved request values by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/614
* fix(role): reject unresolved request values by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/615
* fix(app): reject unresolved request values by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/616
* fix(content-type): reject unresolved field request values by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/618
* fix(content-type): reject unresolved request unions by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/605
* refactor(provider): share request scalar conversion by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/606
* fix(team): reject unresolved request values by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/607
* fix(webhook): reject unresolved request values by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/608
* fix(editor-interface): reject unresolved request values by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/609
* fix(webhook): reject unresolved filter values by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/610
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/613
* chore(deps): bump actions/attest-build-provenance from 4.1.1 to 4.2.2 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/619
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/620
* chore(deps): bump chikachow/cyspbot-app-token-action from 0.0.10 to 0.0.12 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/622
* chore(deps): bump github.com/ogen-go/ogen from 1.23.0 to 1.24.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/621
* fix(provider): handle unknown values safely by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/579
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/626
* chore(deps): bump github.com/stretchr/testify from 1.11.1 to 1.12.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/627
* fix(webhook): validate filter operators during planning by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/624
* fix(provider): preserve opaque JSON number precision by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/623
* fix(provider): omit secret-bearing log payloads by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/495
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/630
* docs(agents): add repository-wide coding guidance by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/629
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/632
* chore(deps): bump github.com/stretchr/testify from 1.12.0 to 1.12.1 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/633
* fix(provider): reject unresolved mutation request values by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/631
* fix(taxonomy): preserve lifecycle ownership and remote drift by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/628
* fix(provider): harden content type activation and version locking by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/625
* fix(contentful-management-go): make test stores zero-value safe by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/634
* test(taxonomy): exclude rate-limited recorder attempts by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/642
* docs(provider): synchronize surface documentation by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/638
* fix(provider/app-signing-secret): align CMA semantics by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/635
* fix(contentful-management-go): align test server conformance by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/639
* fix(environment-status): stop polling failed environments by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/643
* fix(release): preserve clean artifact provenance by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/644
* fix(provider): avoid replaying ambiguous mutations by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/646
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/645
* fix(entry): harden publication lifecycle by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/640
* build(go): require Go 1.26.6 by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/655
* feat(cli): report provider build identity by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/662
* docs(provider): qualify Contentful 429 retry evidence by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/657
* docs(provider/app-signing-secret): disclose state persistence by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/658
* fix(space-enablement): align CMA fake behavior by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/656
* fix(entry): reject specified ID creation collisions by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/659
* fix(content-type): reject specified ID creation collisions by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/663
* docs(provider): document ambiguous generated-ID creation by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/661
* fix(content-type): activate only provider-authored drafts by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/664
* fix(entry): publish only newly written drafts by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/665
* fix(provider): align private version handling by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/666
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/667
* fix(entry): align destroy with CMA lifecycle by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/670
* ci(release): cordon signing secrets by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/660
* refactor(provider): resolve deferred cleanup findings by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/672
* fix(release): fail closed before publication by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/671
* fix(provider): recover exact publication versions by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/673
* ci(test): remove Contentful credentials from non-live tests by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/641
* fix(role): validate "all" permission values and policy actions by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/675
* refactor(provider): use Contentful version terminology by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/676
* refactor(provider): simplify normalized JSON naming by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/678
* refactor(extension): name configuration directly by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/679
* refactor(provider): align API key terminology by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/677
* fix(webhook): report unsupported response filter properties by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/680
* fix(provider): reconcile mutation responses with plans by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/674
* fix(extension): migrate legacy source state by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/683
* fix(provider): protect secret-capable values by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/684
* docs(readme): remove duplicate provider inventories by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/689
* refactor(provider): simplify resource identity handling by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/685
* refactor(provider): centralize resource timeout policy by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/690
* refactor(provider): simplify CMA response classification by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/686
* refactor(provider): remove unused scaffolding by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/687
* fix(provider): correct typed value equality by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/688
* docs(development): document development workflow by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/532
* fix(provider): improve configuration diagnostics by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/534
* fix(team): configure default description by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/552
* test(provider): guard private version representatives by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/691
* fix(entry): prevent updates from recreating deleted entries by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/692
* fix(webhook): report unsupported term response properties by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/693
* feat(provider): log CMA response retry decisions by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/694
* chore(lint): update golangci-lint by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/696
* docs(entry): repair destroy evidence links by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/697
* fix(webhook): preserve basic password state by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/695
* fix(entry): reject duplicate metadata links by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/698
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/682
* fix(webhook): require at least one topic by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/699
* fix(provider): reconcile complete mutation responses by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/700
* refactor(provider): consolidate request string policies by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/702
* refactor(provider): simplify infallible response projection by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/703
* refactor(provider): standardize identifier plan modifiers by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/704
* refactor(provider): simplify terminal lifecycle control flow by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/705
* fix(provider): clarify import diagnostics by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/708
* fix(provider): correct app definition text by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/707
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/706
* fix(provider): log delete operations by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/709
* fix(provider): log list operations by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/710
* fix(release): restore published release trigger by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/711


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.62...v0.0.63

## [0.0.62](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.62) (2026-08-02)

### What's Changed

* chore(deps): bump chikachow/cyspbot-app-token-action from 0.0.9 to 0.0.10 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/583
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/584
* chore(deps): bump actions/checkout from 7.0.0 to 7.0.1 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/585
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/586
* chore(deps): bump golangci/golangci-lint-action from 9.2.1 to 9.3.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/562
* refactor(schema): use framework state plan modifiers by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/591
* fix(schema): validate configurable collection children by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/595
* fix(entry): handle omitted response fields safely by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/592
* fix(provider): make multipart imports transactional by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/590
* fix(taxonomy): stop after conversion errors by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/593
* chore(deps): bump github.com/go-faster/errors from 0.7.1 to 0.8.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/596
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/587
* fix(provider): reject invalid request list elements by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/597
* refactor(webhook): consolidate response filter decoding by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/594
* fix(environment-status): publish converted state atomically by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/589
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/598


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.61...v0.0.62

## [0.0.61](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.61) (2026-07-20)

### What's Changed

* fix(ci): skip live acceptance without secrets by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/582
* feat(teams): add organization teams data source by @christophersjchow in https://github.com/cysp/terraform-provider-contentful/pull/580
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/578

### New Contributors

* @christophersjchow made their first contribution in https://github.com/cysp/terraform-provider-contentful/pull/580

**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.60...v0.0.61

## [0.0.60](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.60) (2026-07-19)

### What's Changed

* chore(deps): bump actions/setup-go from 6.5.0 to 7.0.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/577
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/574
* feat(app-key): manage caller-supplied Contentful app keys by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/565


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.59...v0.0.60

## [0.0.59](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.59) (2026-07-12)

### What's Changed

* test(provider): improve test coverage by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/559
* chore(deps): bump actions/attest-build-provenance from 4.1.0 to 4.1.1 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/560
* chore(deps): bump goreleaser/goreleaser-action from 7.2.2 to 7.2.3 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/561
* chore(deps): bump chikachow/cyspbot-app-token-action from 0.0.5 to 0.0.6 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/564
* chore(deps): bump chikachow/cyspbot-app-token-action from 0.0.6 to 0.0.8 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/566
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/563
* fix(contentful-management-go/testing): match content type lifecycle semantics by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/569
* chore(deps): bump chikachow/cyspbot-app-token-action from 0.0.8 to 0.0.9 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/570
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/568
* chore(deps): bump golang.org/x/sync from 0.21.0 to 0.22.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/567
* chore(deps): bump github.com/ogen-go/ogen from 1.22.0 to 1.23.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/571
* fix(provider): reconcile content type metadata plans by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/572
* feat(taxonomy): manage concepts and concept schemes by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/573


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.58...v0.0.59

## [0.0.58](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.58) (2026-06-28)

### What's Changed

* chore(deps): bump github.com/ogen-go/ogen from 1.20.3 to 1.22.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/547
* chore(deps): bump chikachow/cyspbot-app-token-action from 0.0.4 to 0.0.5 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/555
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/553
* chore(deps): bump actions/setup-go from 6.4.0 to 6.5.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/554
* refactor(contentful-management): normalize response content types by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/558
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/556


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.57...v0.0.58

## [0.0.57](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.57) (2026-06-20)

### What's Changed

* chore(deps): bump codecov/codecov-action from 6.0.1 to 7.0.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/546
* chore(deps): bump golang.org/x/sync from 0.20.0 to 0.21.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/545
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/544
* feat(contentful-management-go): accept application/json responses when getting teams by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/551
* chore(deps): bump actions/checkout from 6.0.3 to 7.0.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/549
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/548


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.56...v0.0.57

## [0.0.56](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.56) (2026-06-08)

### What's Changed

* chore(deps): bump hashicorp/setup-terraform from 4.0.0 to 4.0.1 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/513
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/511
* test(provider/entry): cover localised entry fields by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/514
* chore(deps): bump actions/create-github-app-token from 3.1.1 to 3.2.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/516
* chore(deps): bump step-security/harden-runner from 2.19.1 to 2.19.3 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/519
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/518
* chore(deps): bump codecov/codecov-action from 6.0.0 to 6.0.1 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/520
* chore(.github/workflows): use cyspbot-action for dependency updates by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/524
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/521
* chore(deps): bump github.com/go-git/go-git/v5 from 5.19.0 to 5.19.1 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/522
* chore(deps): bump goreleaser/goreleaser-action from 7.2.1 to 7.2.2 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/523
* chore(.github/workflows): remove step-security harden-runner by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/525
* chore(deps): bump golangci/golangci-lint-action from 9.2.0 to 9.2.1 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/527
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/526
* chore(github/workflows): update cyspbot action owner by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/530
* chore(github/workflows): update cyspbot app token action by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/531
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/529
* chore(deps): bump chikachow/cyspbot-app-token-action from 0.0.3 to 0.0.4 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/538
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/537
* ci(golangci): update lint binary by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/539
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/540
* chore(deps): bump actions/checkout from 6.0.2 to 6.0.3 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/543
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/541


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.55...v0.0.56

## [0.0.55](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.55) (2026-05-10)

### What's Changed

* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/502
* chore(deps): bump step-security/harden-runner from 2.19.0 to 2.19.1 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/503
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/504
* chore(lint): update golangci-lint by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/505
* fix(provider): paginate list resource results by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/499
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/506
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/507
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/509
* test(contentful-management-go/testing): use localised entry field values by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/510
* fix(provider): include null timeouts in list resources responses by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/508


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.54...v0.0.55

## [0.0.54](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.54) (2026-05-01)

### What's Changed

* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/492
* chore(deps): bump github.com/hashicorp/terraform-plugin-testing from 1.15.0 to 1.16.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/491
* chore(deps): bump goreleaser/goreleaser-action from 7.1.0 to 7.2.1 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/493
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/494
* fix(provider/preview_api_key): report failure to retrieve preview api keys by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/496
* chore(deps): bump pgregory.net/rapid from 1.2.0 to 1.3.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/500
* feat(provider): apply a small minimum duration to resource timeouts read from state by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/498
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/501


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.53...v0.0.54

## [0.0.53](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.53) (2026-04-24)

### What's Changed

* chore(deps): bump go to 1.26 by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/434
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/438
* chore(deps): bump github.com/ogen-go/ogen from 1.17.0 to 1.19.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/437
* chore(deps): bump goreleaser/goreleaser-action from 6.4.0 to 7.0.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/441
* chore(deps): bump hashicorp/setup-terraform from 3.1.2 to 4.0.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/442
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/440
* chore(deps): bump github.com/hashicorp/terraform-plugin-go from 0.29.0 to 0.30.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/444
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/445
* chore(deps): bump github.com/ogen-go/ogen from 1.19.0 to 1.20.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/443
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/448
* chore(deps): bump actions/attest-build-provenance from 3.2.0 to 4.1.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/449
* chore(deps): bump actions/setup-go from 6.2.0 to 6.3.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/446
* chore(deps): bump github.com/hashicorp/terraform-plugin-framework from 1.17.0 to 1.18.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/450
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/453
* chore(deps): bump github.com/ogen-go/ogen from 1.20.0 to 1.20.1 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/452
* chore(deps): bump crazy-max/ghaction-import-gpg from 6.3.0 to 7.0.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/451
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/454
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/455
* chore(deps): bump golang.org/x/sync from 0.19.0 to 0.20.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/457
* chore(deps): bump github.com/hashicorp/terraform-plugin-framework from 1.18.0 to 1.19.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/458
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/456
* chore(deps): bump actions/create-github-app-token from 2.2.1 to 3.0.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/462
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/461
* chore(deps): bump codecov/codecov-action from 5.5.2 to 5.5.3 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/464
* [StepSecurity] Apply security best practices by @stepsecurity-app[bot] in https://github.com/cysp/terraform-provider-contentful/pull/468
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/465
* chore(deps): bump codecov/codecov-action from 5.5.3 to 6.0.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/466
* chore(deps): bump github.com/ogen-go/ogen from 1.20.1 to 1.20.2 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/467
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/469
* chore(deps): bump actions/setup-go from 6.3.0 to 6.4.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/470
* chore(deps): bump step-security/harden-runner from 2.16.0 to 2.16.1 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/472
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/473
* chore(deps): bump github.com/ogen-go/ogen from 1.20.2 to 1.20.3 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/474
* chore(deps): bump step-security/harden-runner from 2.16.1 to 2.18.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/479
* chore(deps): bump actions/create-github-app-token from 3.0.0 to 3.1.1 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/476
* chore(deps): bump peter-evans/create-pull-request from 8.1.0 to 8.1.1 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/477
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/478
* chore(github/workflows): allow queuing of testacc jobs by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/484
* chore(deps): bump step-security/harden-runner from 2.18.0 to 2.19.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/481
* chore(deps): bump goreleaser/goreleaser-action from 7.0.0 to 7.1.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/483
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/480
* chore(deps): bump github.com/hashicorp/terraform-plugin-docs from 0.24.0 to 0.25.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/482
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/485
* feat(contentful-management-go/testing): implement rate limiting by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/486
* feat(contentful-management-go/testing): default to a 5/s rate limit in tests by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/487
* feat(provider): respect contentful rate limit headers by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/488
* feat(provider): implement timeouts by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/490
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/489
* test(provider): parallelise acceptance tests when mocked by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/439

### New Contributors

* @stepsecurity-app[bot] made their first contribution in https://github.com/cysp/terraform-provider-contentful/pull/468

**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.52...v0.0.53

## [0.0.52](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.52) (2026-02-16)

### What's Changed

* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/424
* docs: create readme by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/425
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/426
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/428
* fix(provider/app_signing_secret): use correct log identifiers by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/429
* feat(provider/environment): expose environment status by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/431
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/433
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/435
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/436
* feat(provider/environment): introduce a data source which can be used to wait for an environment to be ready by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/432


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.51...v0.0.52

## [0.0.51](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.51) (2026-02-01)

### What's Changed

* test(contentful-management-go): implement access token validation, refactor integration test to use local test server by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/409
* chore(deps): use go 1.25 by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/410
* chore(github/workflows): bump golangci-lint to v2.7.2 by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/411
* test(provider): organise entry test data by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/412
* fix(provider/content-type): preserve null metadata annotations, test round-tripping through request by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/413
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/408
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/414
* chore(deps): bump actions/setup-go from 6.1.0 to 6.2.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/416
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/415
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/417
* chore(deps): bump actions/checkout from 6.0.1 to 6.0.2 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/419
* chore(deps): bump peter-evans/create-pull-request from 8.0.0 to 8.1.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/418
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/420
* ref(contentful-management-go): remove unused created-at and updated-at timestamp fields by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/423
* chore(deps): bump actions/attest-build-provenance from 3.1.0 to 3.2.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/421


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.50...v0.0.51

## [0.0.50](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.50) (2026-01-05)

### What's Changed

* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/393
* ref(provider): simplify identity model creation for multipart ids by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/396
* chore(deps): bump actions/attest-build-provenance from 3.0.0 to 3.1.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/394
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/395
* ref(provider): simplify multipart identity model construction by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/398
* ref(provider/typed): allow the zero value for null and unknown lists and maps by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/400
* fix(provider): correctly roundtrip entry model metadata by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/397
* feat(contentful-management-go/testing): remove special-cased nonexistent identifiers by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/403
* feat(provider/tag): introduce tag resource by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/402
* test(provider/entry): refactor rapid generator, model conversion by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/404
* chore(golangci-lint): disable noglobals in test files by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/406
* chore(github/workflows): run integration tests on latest terraform, limit acceptance tests steps on only acceptance tests by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/407
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/405


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.49...v0.0.50

## [0.0.49](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.49) (2025-12-16)

### What's Changed

* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/389
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/390
* feat(contentful-management-go/testing): implement optimistic locking by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/391
* fix(provider/editor_interface): maintain per-space-environment version offsets on content type changes by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/392


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.48...v0.0.49

## [0.0.48](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.48) (2025-12-11)

### What's Changed

* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/375
* chore(deps): bump peter-evans/create-pull-request from 7.0.9 to 7.0.11 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/379
* fix(provider): normalise json encoded values before saving into state by @Copilot in https://github.com/cysp/terraform-provider-contentful/pull/383
* chore(deps): bump indirect dependencies by @cyspbot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/381
* chore(deps): bump codecov/codecov-action from 5.5.1 to 5.5.2 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/385
* chore(deps): bump peter-evans/create-pull-request from 7.0.11 to 8.0.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/386

### New Contributors

* @cyspbot[bot] made their first contribution in https://github.com/cysp/terraform-provider-contentful/pull/375

**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.47...v0.0.48

## [0.0.47](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.47) (2025-12-07)

### What's Changed

* ref(provider): align naming of model variables to indicate their source by @Copilot in https://github.com/cysp/terraform-provider-contentful/pull/377
* docs(provider): add example for entry list resource by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/378
* fix(provider): ensure resource identities are updated and remove unnecessary error check by @Copilot in https://github.com/cysp/terraform-provider-contentful/pull/376

### New Contributors

* @Copilot made their first contribution in https://github.com/cysp/terraform-provider-contentful/pull/377

**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.46...v0.0.47

## [0.0.46](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.46) (2025-12-06)

### What's Changed

* chore(deps): bump actions/checkout from 5.0.1 to 6.0.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/352
* chore(deps): bump peter-evans/create-pull-request from 7.0.8 to 7.0.9 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/354
* chore(deps): bump golangci/golangci-lint-action from 9.0.0 to 9.1.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/353
* chore(deps): bump indirect dependencies by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/355
* chore(deps): bump indirect dependencies by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/357
* chore(deps): bump indirect dependencies by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/358
* chore(github/workflows): test against terraform 1.14 by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/301
* chore(deps): bump github.com/ogen-go/ogen from 1.16.0 to 1.17.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/356
* chore(deps): bump actions/checkout from 6.0.0 to 6.0.1 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/365
* chore(deps): bump golangci/golangci-lint-action from 9.1.0 to 9.2.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/364
* chore(deps): bump indirect dependencies by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/363
* chore(deps): bump github.com/hashicorp/terraform-plugin-framework from 1.16.1 to 1.17.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/367
* chore(deps): bump github.com/hashicorp/terraform-plugin-testing from 1.13.3 to 1.14.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/366
* docs(provider): update to current templates, document team and space membership resources and plannable import by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/368
* feat(provider/content_type): implement list resource by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/299
* ref(contentful-management-go): extract a named type for content type collection responses by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/369
* ref(contentful-management-go): enable request options by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/370
* chore(github/workflows): use cyspbot to update indirect dependencies by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/371
* ref(provider/content_type): simplify response handling and diagnostics by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/374
* feat(provider/entry): introduce list resource by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/372
* feat(provider/entry): implement taxonomy concept linking by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/373


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.45...v0.0.46

## [0.0.45](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.45) (2025-11-20)

### What's Changed

* chore(deps): bump github.com/go-faster/jx from 1.1.0 to 1.2.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/348
* chore(deps): bump indirect dependencies by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/346
* chore(deps): bump actions/checkout from 5.0.0 to 5.0.1 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/347
* chore(deps): bump actions/setup-go from 6.0.0 to 6.1.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/350
* feat(provider/content_type): reduce diff noise of default field values by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/351


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.44...v0.0.45

## [0.0.44](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.44) (2025-11-17)

### What's Changed

* ref(provider/app_definition): rename internal resource type to remove duplication  by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/343
* feat(provider): remove deprecated app definition resource provider and resource type by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/342
* fix(github/workflows/update-indirect-dependencies): use go version from go.mod by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/344
* chore(deps): bump indirect dependencies by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/345


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.43...v0.0.44

## [0.0.43](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.43) (2025-11-17)

### What's Changed

* ref(contentful-management-go): create constructors for link and sys structs by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/337
* ref(contentful-management-go): update casing of api key to match golang style by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/338
* fix(provider/content_type_counter): make concurrency safe by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/339
* ref(provider/content_type_counter): clarify member naming by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/341
* feat(provider): implement team management by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/340


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.42...v0.0.43

## [0.0.42](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.42) (2025-11-15)

### What's Changed

* chore(deps): bump golangci/golangci-lint-action from 8.0.0 to 9.0.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/326
* chore(deps): bump indirect dependencies by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/325
* chore(deps): bump indirect dependencies by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/327
* chore(deps): bump indirect dependencies by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/328
* chore(deps): bump github.com/hashicorp/terraform-plugin-log from 0.9.0 to 0.10.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/330
* ref(content-management-go): improve schema consistency and simplification by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/332
* chore(deps): bump indirect dependencies by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/329
* docs(provider): add field descriptions by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/334
* chore(github/workflows): update golangci-lint to v2.6.2 by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/335
* chore(deps): bump go to v1.25.4 by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/336


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.41...v0.0.42

## [0.0.41](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.41) (2025-11-04)

### What's Changed

* chore(deps): bump indirect dependencies by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/319
* ref(contentful-management-go): extract schema components into separate files by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/320
* docs: update configuration examples by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/323
* chore(deps): bump indirect dependencies by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/321
* chore(deps): bump indirect dependencies by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/324
* feat(provider): introduce environment management by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/322


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.40...v0.0.41

## [0.0.40](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.40) (2025-10-29)

### What's Changed

* chore(deps): bump github.com/ogen-go/ogen from 1.15.2 to 1.16.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/306
* chore(deps): bump indirect dependencies by @github-actions[bot] in https://github.com/cysp/terraform-provider-contentful/pull/305
* chore(deps): bump github.com/hashicorp/terraform-plugin-framework-validators from 0.18.0 to 0.19.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/308
* chore(deps): bump indirect dependencies by @github-actions[bot] in https://github.com/cysp/terraform-provider-contentful/pull/307
* chore(deps): bump github.com/hashicorp/terraform-plugin-docs from 0.23.0 to 0.24.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/309
* chore(deps): bump indirect dependencies by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/310
* chore(deps): bump indirect dependencies by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/312
* feat(provider): consistently use state for unknown resource identifiers by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/313
* chore(deps): bump indirect dependencies by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/314
* chore(deps): bump indirect dependencies by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/315
* feat(provider): introduce element inspection and mutation by key by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/317
* feat(provider): introduce content entry resource by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/316
* feat(provider/entry): publish entries by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/318


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.39...v0.0.40

## [0.0.39](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.39) (2025-10-06)

### What's Changed

* chore(deps): bump codecov/codecov-action from 5.5.0 to 5.5.1 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/290
* chore(deps): bump actions/setup-go from 5.5.0 to 6.0.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/289
* chore(deps): bump indirect dependencies by @github-actions[bot] in https://github.com/cysp/terraform-provider-contentful/pull/287
* chore(deps): bump indirect dependencies by @github-actions[bot] in https://github.com/cysp/terraform-provider-contentful/pull/291
* chore(deps): bump indirect dependencies by @github-actions[bot] in https://github.com/cysp/terraform-provider-contentful/pull/292
* chore(deps): bump github.com/hashicorp/terraform-plugin-framework from 1.15.1 to 1.16.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/294
* chore(deps): bump github.com/hashicorp/terraform-plugin-docs from 0.22.0 to 0.23.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/296
* chore(deps): bump indirect dependencies by @github-actions[bot] in https://github.com/cysp/terraform-provider-contentful/pull/293
* chore(deps): bump github.com/ogen-go/ogen from 1.14.0 to 1.15.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/297
* chore(deps): bump github.com/ogen-go/ogen from 1.15.0 to 1.15.1 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/298
* chore(github/workflows): test against terraform 1.13 by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/300
* chore(deps): bump github.com/ogen-go/ogen from 1.15.1 to 1.15.2 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/304
* chore(deps): bump indirect dependencies by @github-actions[bot] in https://github.com/cysp/terraform-provider-contentful/pull/303
* feat(provider): set resource identities by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/302


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.38...v0.0.39

## [0.0.38](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.38) (2025-08-30)

### What's Changed

* docs(resources/contentful_resource_type): correct example resource configuration by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/288


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.37...v0.0.38

## [0.0.37](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.37) (2025-08-30)

### What's Changed

* ref(provider): consolidate model type testcases by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/284
* docs(resources): add missing resource examples by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/285
* ref(provider): rename app_definition_resource_provider and app_definition_resource_type to remove app_definition by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/286


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.36...v0.0.37

## [0.0.36](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.36) (2025-08-30)

### What's Changed

* ref(provider): dot-import provider in provider tests by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/283
* ref(provider): introduce generic typed model object by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/276
* chore(deps): bump actions/attest-build-provenance from 2.4.0 to 3.0.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/282


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.35...v0.0.36

## [0.0.35](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.35) (2025-08-29)

### What's Changed

* chore(deps): bump actions/checkout from 4.2.2 to 5.0.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/268
* chore(deps): bump goreleaser/goreleaser-action from 6.3.0 to 6.4.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/269
* chore(deps): bump indirect dependencies by @github-actions[bot] in https://github.com/cysp/terraform-provider-contentful/pull/267
* chore(github/workflows): pin actions to release commits by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/270
* chore(deps): bump github.com/hashicorp/terraform-plugin-testing from 1.13.2 to 1.13.3 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/271
* chore(deps): bump codecov/codecov-action from 5.4.3 to 5.5.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/273
* chore(deps): bump github.com/stretchr/testify from 1.10.0 to 1.11.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/274
* chore(deps): bump indirect dependencies by @github-actions[bot] in https://github.com/cysp/terraform-provider-contentful/pull/272
* chore(deps): bump indirect dependencies by @github-actions[bot] in https://github.com/cysp/terraform-provider-contentful/pull/275
* ref(contentful-management-go): remove unnecessary special-cased nonexistent resource ids by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/280
* ref(contentful-management-go): store app definitions in a global namespace by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/281
* feat(provider): introduce app signing secrets by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/279
* chore(deps): bump github.com/stretchr/testify from 1.11.0 to 1.11.1 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/277
* chore(deps): bump indirect dependencies by @github-actions[bot] in https://github.com/cysp/terraform-provider-contentful/pull/278


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.34...v0.0.35

## [0.0.34](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.34) (2025-08-08)

### What's Changed

* chore(deps): bump indirect dependencies by @github-actions[bot] in https://github.com/cysp/terraform-provider-contentful/pull/265
* feat(provider): introduce app definition datasource by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/21
* feat(provider): introduce marketplace app definition datasource by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/266


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.33...v0.0.34

## [0.0.33](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.33) (2025-08-07)

### What's Changed

* chore(deps): bump github.com/hashicorp/go-retryablehttp from 0.7.7 to 0.7.8 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/255
* chore(deps): bump indirect dependencies by @github-actions[bot] in https://github.com/cysp/terraform-provider-contentful/pull/256
* chore(deps): bump github.com/hashicorp/terraform-plugin-docs from 0.21.0 to 0.22.0 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/257
* chore(deps): bump indirect dependencies by @github-actions[bot] in https://github.com/cysp/terraform-provider-contentful/pull/258
* chore(deps): bump indirect dependencies by @github-actions[bot] in https://github.com/cysp/terraform-provider-contentful/pull/259
* chore(deps-dev): bump golangci-lint to v2.3.0 by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/261
* ref(contentful-management-go): simplify error response handling for both json and contentful management json content types by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/262
* chore(deps): bump github.com/hashicorp/terraform-plugin-framework from 1.15.0 to 1.15.1 by @dependabot[bot] in https://github.com/cysp/terraform-provider-contentful/pull/263
* ref(contentful-management-go): generate server handlers for test server by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/260
* chore(deps): bump indirect dependencies by @github-actions[bot] in https://github.com/cysp/terraform-provider-contentful/pull/264


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.32...v0.0.33

## [0.0.32](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.32) (2025-06-19)

### What's Changed

* fix(provider/resource_app_definition): correct type of location field items to be a single object by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/254


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.31...v0.0.32

## [0.0.31](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.31) (2025-06-19)

### What's Changed

* fix(contentful-management-go): allow arbitrary strings for app definition locations by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/253


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.30...v0.0.31

## [0.0.30](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.30) (2025-06-15)

### What's Changed

* fix(provider/resource_extension): correct optionality of field type items by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/252


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.29...v0.0.30

## [0.0.29](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.29) (2025-06-15)

### What's Changed

* feat(provider): implement ui extension management by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/213


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.28...v0.0.29

## [0.0.28](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.28) (2025-06-14)

### What's Changed

* chore(provider): extract schema definitions by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/250
* feat(provider): implement resource identity by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/251


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.27...v0.0.28

## [0.0.27](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.27) (2025-06-14)

### What's Changed

* chore(deps): bump indirect dependencies by @github-actions in https://github.com/cysp/terraform-provider-contentful/pull/241
* fix(contentful-management-testserver): preserve nil values when converting maps and slices by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/248
* ref(provider): introduce use-state-for-unknown plan modifier that preserves known nulls by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/247
* chore(deps): bump github.com/hashicorp/terraform-plugin-testing from 1.13.1 to 1.13.2 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/246
* chore(deps): bump indirect dependencies by @github-actions in https://github.com/cysp/terraform-provider-contentful/pull/243
* feat(provider): implement app definition management by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/244
* chore(deps): bump actions/attest-build-provenance from 2.3.0 to 2.4.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/245


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.26...v0.0.27

## [0.0.26](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.26) (2025-06-10)

### What's Changed

* chore(deps): bump indirect dependencies by @github-actions in https://github.com/cysp/terraform-provider-contentful/pull/239
* feat(provider): extract detailed error reasons by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/113
* fix(provider/personal_access_token): preserve existing known token values by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/242


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.25...v0.0.26

## [0.0.25](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.25) (2025-06-07)

### What's Changed

* chore(deps): bump indirect dependencies by @github-actions in https://github.com/cysp/terraform-provider-contentful/pull/234
* chore(provider): treat mocked acceptance tests as acceptance tests by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/236
* chore(deps): bump github.com/ogen-go/ogen from 1.13.0 to 1.14.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/238
* chore(deps): bump indirect dependencies by @github-actions in https://github.com/cysp/terraform-provider-contentful/pull/237
* feat(contentful-management-go): allow json or management response content types for errors by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/240

### New Contributors

* @github-actions made their first contribution in https://github.com/cysp/terraform-provider-contentful/pull/234

**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.24...v0.0.25

## [0.0.24](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.24) (2025-06-01)

### What's Changed

* chore(deps): bump actions/setup-go from 5.4.0 to 5.5.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/219
* ref: simplify 2xx response decoding by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/218
* chore(deps): bump github.com/hashicorp/terraform-plugin-framework-validators from 0.17.0 to 0.18.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/220
* chore(deps): bump codecov/codecov-action from 5.4.2 to 5.4.3 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/221
* chore(deps): bump github.com/hashicorp/terraform-plugin-go from 0.26.0 to 0.27.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/224
* chore(deps): bump github.com/hashicorp/terraform-plugin-framework from 1.14.1 to 1.15.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/222
* chore(deps): bump github.com/hashicorp/terraform-plugin-testing from 1.12.0 to 1.13.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/223
* chore(deps): bump github.com/ogen-go/ogen from 1.12.0 to 1.13.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/225
* chore(deps): bump github.com/hashicorp/terraform-plugin-go from 0.27.0 to 0.28.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/229
* chore(deps): bump github.com/hashicorp/terraform-plugin-testing from 1.13.0 to 1.13.1 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/228
* ref(provider): recreate entire resource models on each refresh by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/230
* feat(provider/content_type): model content type metadata by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/227
* chore(github/workflows): introduce scheduled action to update indirect dependencies by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/232
* chore(github/workflows/update-indirect-dependencies): ignore errors when updating modules by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/235
* feat(provider): extract detailed validation failure error messages by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/233


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.23...v0.0.24

## [0.0.23](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.23) (2025-05-08)

### What's Changed

* chore(deps): bump golangci/golangci-lint-action from 7.0.0 to 8.0.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/216
* feat(provider): manage app resource provider definitions by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/217
* chore(deps): bump actions/attest-build-provenance from 2.2.3 to 2.3.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/212


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.22...v0.0.23

## [0.0.22](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.22) (2025-05-06)

### What's Changed

* chore(github/workflows/golangci): bump golangci-lint to v2.1.5 by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/211
* feat(provider/content_type): support cross-space and external resource link fields by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/215


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.21...v0.0.22

## [0.0.21](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.21) (2025-04-29)

### What's Changed

* chore(deps): bump crazy-max/ghaction-import-gpg from 6.2.0 to 6.3.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/197
* chore(deps): bump goreleaser/goreleaser-action from 6.2.1 to 6.3.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/196
* chore(deps): bump codecov/codecov-action from 5.4.0 to 5.4.2 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/200
* chore(deps): bump golang.org/x/net from 0.37.0 to 0.38.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/201
* ref(provider): replace basetypes with types equivalents by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/202
* feat(provider): implement generic typed list value type by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/199
* chore(deps): bump github.com/ogen-go/ogen from 1.10.1 to 1.12.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/204
* feat(provider): implement generic typed map value type by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/205
* fix(provider/typedlist): correctly handle conversion of null and unknown list values by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/207
* chore(deps): bump indirect dependencies by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/208
* test(provider): test to-object-value, value-from-object roundtrips by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/209
* feat(provider/editor_interface): model editor layout structure by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/198
* chore(github/workflows/test): test with terraform 1.11 by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/210


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.20...v0.0.21

## [0.0.20](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.20) (2025-03-28)

### What's Changed

* chore(deps): bump golangci/golangci-lint-action from 6.5.1 to 6.5.2 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/190
* chore(deps): bump actions/setup-go from 5.3.0 to 5.4.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/191
* chore(deps): bump github.com/hashicorp/terraform-plugin-testing from 1.11.0 to 1.12.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/192
* chore(deps): bump golangci/golangci-lint-action from 6.5.2 to 7.0.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/193
* Support space enablements by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/195


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.19...v0.0.20

## [0.0.19](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.19) (2025-03-17)

### What's Changed

* chore(deps): bump github.com/ogen-go/ogen from 1.10.0 to 1.10.1 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/174
* chore(deps): bump go to 1.24.1 by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/175
* chore(deps): bump golangci/golangci-lint-action from 6.5.0 to 6.5.1 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/176
* ref(provider): derive object attr types from schema attributes by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/177
* chore(provider/content_type): remove unused to-object-value-must function by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/179
* ref(provider/content_type_field_items): derive object attr types from schema attributes by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/180
* ref(provider): introduce separate terraform-plugin-framework-reflection package by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/178
* fix(provider): implement string function for all value types by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/181
* feat(terraform-plugin-framework-reflection): make unexpected value state errors non-fatal by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/182
* doc(webhook): provide example resource configuration by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/183
* test(terraform-plugin-framework-reflection): assert behaviour given invalid value type by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/184
* chore(provider): remove unused value-type functions from type implementations by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/185
* feat(provider): remove hand-rolled panicking must functions by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/187
* feat(provider/webhook): respect identifiers in responses and synthesise a standard resource id attribute by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/188


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.18...v0.0.19

## [0.0.18](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.18) (2025-03-11)

### What's Changed

* chore(deps): bump golangci/golangci-lint-action from 6.3.0 to 6.3.2 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/130
* chore(deps): bump goreleaser/goreleaser-action from 6.1.0 to 6.2.1 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/131
* chore(deps): bump golangci/golangci-lint-action from 6.3.2 to 6.3.3 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/133
* chore(deps): bump go to 1.24 by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/132
* chore(github/workflows): test against terraform 1.10 by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/134
* chore(deps): bump golangci/golangci-lint-action from 6.3.3 to 6.4.1 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/135
* chore(codecov): update comment style by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/137
* ref(provider): reorganise provider instantiation to allow injection of http client by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/136
* ref(provider): shorten contentful-management-go's import alias to cm by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/139
* chore(deps): bump golangci/golangci-lint-action from 6.4.1 to 6.5.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/140
* chore(deps): bump github.com/hashicorp/terraform-plugin-framework from 1.13.0 to 1.14.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/142
* chore(codecov): include terraform codegenerated code by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/143
* ref(provider/webhook): use hand-rolled header type by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/141
* ref(provider/webhook): use hand-rolled transformation type by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/145
* ref(provider/webhook): use hand-rolled resource model by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/146
* ref(provider/webhook): reorganise by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/147
* chore(deps): bump github.com/hashicorp/terraform-plugin-framework from 1.14.0 to 1.14.1 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/144
* ref(provider): extract test input files by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/128
* chore(deps): bump codecov/codecov-action from 5.3.1 to 5.4.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/149
* chore(deps): bump github.com/hashicorp/terraform-plugin-docs from 0.20.1 to 0.21.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/150
* ref(contentful-management-go): simplify request payload types by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/151
* feat(contentful-management-go): decode space, environment, resource links by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/152
* ref(contentful-management-go): simplify base-sys-with-space-environment by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/153
* feat(provider): introduce mockability of resource tests by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/154
* test(provider/role): implement mocked role resource test by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/155
* ref(provider/role): use hand-rolled resource model by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/156
* ref(provider/app_installation): use hand-rolled model type by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/157
* ref(provider/personal_access_token): use hand-rolled model type by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/159
* ref(provider/delivery_api_key): use hand-rolled model type by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/158
* ref(provider/preview_api_key): use hand-rolled model type by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/160
* ref(provider/content_type): use hand-rolled model types by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/161
* feat(provider/content_type): respect identifiers in responses and synthesise a standard resource id attribute by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/163
* ref(provider): use reflection to construct model values by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/162
* test(provider/delivery_api_key): clean up after introduction of synthesised id attribute by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/166
* feat(provider/role_model): respect identifiers in responses and synthesise a standard resource id attribute by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/165
* ref(provider/editor_interface): use hand-rolled model types by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/164
* feat(provider): use hand-rolled provider model type, remove tfplugingen by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/168
* chore(goreleaser): update configuration for archives.formats by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/167
* ref(provider): colocate model and schema definitions by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/169
* ref(provider): derive terraform attribute types from object attribute types by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/170
* chore(github/workflows/golangci): report all issues, address them by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/171
* chore(github/workflows/golangci): bump golangci-lint to v1.64.6 by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/172
* chore(workflows/release): attest built artifacts by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/116
* chore(contentful-management-testserver): remove unused error response code, test user handler by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/173


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.17...v0.0.18

## [0.0.17](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.17) (2025-02-09)

### What's Changed

* Remove deprecated golangci linters, use jsoneq assertions where sensible by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/115
* chore(github/workflows): setup terraform before generating code by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/118
* chore(deps): bump golangci/golangci-lint-action from 6.1.1 to 6.2.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/117
* chore(deps): bump codecov/codecov-action from 5.1.2 to 5.2.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/121
* chore(deps): bump actions/setup-go from 5.2.0 to 5.3.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/119
* chore(deps): bump github.com/hashicorp/terraform-plugin-go from 0.25.0 to 0.26.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/120
* chore(deps): bump codecov/codecov-action from 5.2.0 to 5.3.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/122
* chore(deps): bump codecov/codecov-action from 5.3.0 to 5.3.1 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/123
* chore(deps): bump github.com/ogen-go/ogen from 1.8.1 to 1.9.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/124
* chore(deps): bump golangci/golangci-lint-action from 6.2.0 to 6.3.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/125
* chore(deps): bump indirect dependencies by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/126
* chore(deps): bump github.com/ogen-go/ogen from 1.9.0 to 1.10.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/127
* feat: introduce webhook management by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/114


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.16...v0.0.17

## [0.0.16](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.16) (2024-12-21)

### What's Changed

* test(provider/preview_api_key): test reading a nonexistent api key by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/90
* chore(deps): bump codecov/codecov-action from 4.6.0 to 5.0.2 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/92
* chore(deps): bump github.com/hashicorp/terraform-plugin-testing from 1.10.0 to 1.11.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/94
* chore(deps): bump codecov/codecov-action from 5.0.2 to 5.0.7 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/95
* chore(deps): bump github.com/stretchr/testify from 1.9.0 to 1.10.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/96
* chore(deps): bump github.com/hashicorp/terraform-plugin-docs from 0.20.0 to 0.20.1 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/97
* chore(deps): bump actions/setup-go from 5.1.0 to 5.2.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/102
* chore(deps): bump codecov/codecov-action from 5.0.7 to 5.1.1 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/101
* chore(deps): bump golang.org/x/crypto from 0.29.0 to 0.31.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/103
* chore(deps): bump github.com/ogen-go/ogen from 1.6.0 to 1.8.1 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/100
* chore(deps): bump indirect dependencies by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/104
* chore(deps): bump codecov/codecov-action from 5.1.1 to 5.1.2 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/107
* chore(deps): bump indirect dependencies by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/106
* ref(contentful-management-go): hoist parameter declarations by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/105
* chore(codecov): configure components by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/16
* feat(provider/content_type): introduce default argument values by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/109
* feat(provider/editor_interface): reduce computed arguments by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/110
* Implement editor interface layouts and groups by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/37
* feat(provider/delivery_api_key): preserve state values for stable attributes by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/111


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.15...v0.0.16

## [0.0.15](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.15) (2024-11-10)

### What's Changed

* chore(deps): bump github.com/ogen-go/ogen from 1.5.0 to 1.6.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/82
* chore(deps): bump github.com/hashicorp/terraform-plugin-framework from 1.12.0 to 1.13.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/83
* test(provider/environment_links): cover with unit tests by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/84
* chore(deps): bump github.com/hashicorp/terraform-plugin-docs from 0.19.4 to 0.20.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/86
* chore(deps): bump indirect dependencies by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/87
* chore(deps): bump goreleaser/goreleaser-action from 6.0.0 to 6.1.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/88
* feat: make opaque json fragment fields more opaque by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/89
* Implement role resource by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/85


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.14...v0.0.15

## [0.0.14](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.14) (2024-10-31)

### What's Changed

* chore(deps): bump crazy-max/ghaction-import-gpg from 6.1.0 to 6.2.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/76
* feat(provider): add missing resource deletion request logging by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/78
* chore(deps): bump github.com/hashicorp/terraform-plugin-go from 0.24.0 to 0.25.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/79
* fix(provider/delivery_api_key_resource): mark preview_api_key_id as read-only by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/80


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.13...v0.0.14

## [0.0.13](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.13) (2024-10-26)

### What's Changed

* docs(resources/personal_access_token): add example resource definition and import by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/75


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.12...v0.0.13

## [0.0.12](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.12) (2024-10-26)

### What's Changed

* chore(deps): bump actions/checkout from 4.2.1 to 4.2.2 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/70
* chore(deps): bump github.com/ogen-go/ogen from 1.4.1 to 1.5.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/69
* chore(deps): bump indirect dependencies by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/71
* chore(deps): bump actions/setup-go from 5.0.2 to 5.1.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/72
* ref: name delivery api key operation ids more semantically by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/73
* feat(provider): implement personal access token management by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/74


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.11...v0.0.12

## [0.0.11](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.11) (2024-10-14)

### What's Changed

* docs(provider): document provider and entities by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/68


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.10...v0.0.11

## [0.0.10](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.10) (2024-10-12)

### What's Changed

* chore(codecov): configure coverage thresholds by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/64
* chore(deps): bump golangci/golangci-lint-action from 6.1.0 to 6.1.1 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/66
* chore(deps): bump codecov/codecov-action from 4.5.0 to 4.6.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/65
* chore(deps): bump actions/checkout from 4.2.0 to 4.2.1 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/67
* feat(provider): introduce api key management by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/42


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.9...v0.0.10

## [0.0.9](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.9) (2024-09-29)

### What's Changed

* chore(deps): bump github.com/ogen-go/ogen from 1.2.2 to 1.3.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/49
* chore(deps): bump hashicorp/setup-terraform from 3.1.1 to 3.1.2 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/50
* chore(deps): bump github.com/ogen-go/ogen from 1.3.0 to 1.4.1 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/53
* chore(deps): bump golangci to 1.61.0 by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/55
* chore(deps): bump go to 1.23.1, bump indirect dependencies by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/54
* chore(deps): bump github.com/hashicorp/terraform-plugin-framework-jsontypes from 0.1.0 to 0.2.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/52
* chore(deps): bump github.com/hashicorp/terraform-plugin-go from 0.23.0 to 0.24.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/56
* chore(deps): bump github.com/hashicorp/terraform-plugin-framework from 1.11.0 to 1.12.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/57
* chore(deps): bump indirect dependencies by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/58
* chore(deps): bump actions/checkout from 4.1.7 to 4.2.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/63
* chore(deps): bump github.com/hashicorp/terraform-plugin-codegen-framework from 0.4.0 to 0.4.1 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/61
* chore(deps): bump indirect dependencies by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/59
* Support installation of Contentful Marketplace Apps by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/62


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.8...v0.0.9

## [0.0.8](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.8) (2024-08-12)

### What's Changed

* chore(deps): bump transitive dependencies by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/41
* chore(deps): bump github.com/hashicorp/terraform-plugin-testing from 1.9.0 to 1.10.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/43
* fix(provider/content_type): check for errors creating request body by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/45
* fix(provider/app_installation): use correct resource name in logs by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/46
* chore(deps): bump github.com/hashicorp/terraform-plugin-framework from 1.10.0 to 1.11.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/40
* ref(provider): reorganise generated code into provider package by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/47
* feat(provider): mark provider access token as a sensitive value by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/48


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.7...v0.0.8

## [0.0.7](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.7) (2024-08-07)

### What's Changed

* ref(contentful-management-go): reorganise util code by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/36
* ref(provider): consistently return diags from response decoding functions by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/35
* feat(contentful-management-go): allow content type descriptions to be nullable in responses by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/38
* feat(contentful-management-go): allow content type display fields to be nullable in responses by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/39


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.6...v0.0.7

## [0.0.6](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.6) (2024-07-31)

### What's Changed

* feat(provider): keep track of content-type update counts, use them as offsets to editor-interface versions by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/34


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.5...v0.0.6

## [0.0.5](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.5) (2024-07-31)

### What's Changed

* ref(provider): standardise model conversion implementations by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/27
* feat(provider): use retryablehttp client by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/28
* chore(deps): bump golangci/golangci-lint-action from 6.0.1 to 6.1.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/31
* feat(provider): introduce content type resource by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/20
* ref(provider/editor_interface_resource): combine request error handling codepaths by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/30
* ref(provider/app_installation_resource): combine request error handling codepaths by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/29
* feat(contentful-management-go): decode arbitrary error details by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/32
* feat(provider/util/jx): escape string values by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/33
* ref(provider/util): support storing any json marshallable value in provider private data by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/11


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.4...v0.0.5

## [0.0.4](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.4) (2024-07-23)

### What's Changed

* feat(contentful-management-go): make error message optional by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/22
* feat(provider): introduce diagnostic logging of requests and responses by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/23
* feat(contentful-management-go): mark editor interface controls and sidebar nullable, remove defaults by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/24
* ref(contentful-management-go): tidy base sys hierarchy by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/25
* chore(deps): bump indirect dependencies by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/26


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.3...v0.0.4

## [0.0.3](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.3) (2024-07-16)

### What's Changed

* chore(codecov): ignore all generate files by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/17
* test(provider/app_installation_model): test body creation with invalid parameters by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/15
* test(provider/app_installation_resource): test importing nonexistent app installation by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/14
* chore(codecov): ignore main.go by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/18
* chore(provider/app_installation_resource): delete commented-out test assertion by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/19
* feat(provider): introduce editor_interface resource by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/7


**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.2...v0.0.3

## [0.0.2](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.2) (2024-07-12)

### What's Changed

* chore(deps): bump github.com/hashicorp/terraform-plugin-framework from 1.9.0 to 1.10.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/9
* chore(deps): bump github.com/hashicorp/terraform-plugin-testing from 1.8.0 to 1.9.0 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/10
* feat(provider/util): introduce utility for storing integers in private resource data by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/8
* chore(deps): bump actions/setup-go from 5.0.1 to 5.0.2 by @dependabot in https://github.com/cysp/terraform-provider-contentful/pull/12
* fix(provider/app_installation): implement stable encoding of parameters object by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/13

### New Contributors

* @dependabot made their first contribution in https://github.com/cysp/terraform-provider-contentful/pull/9

**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/compare/v0.0.1...v0.0.2

## [0.0.1](https://github.com/cysp/terraform-provider-contentful/releases/tag/v0.0.1) (2024-07-06)

### What's Changed

* feat: introduce contentful provider by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/1
* chore(test): collect coverage from all packages by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/4
* feat(contentful-management-go): introduce client for contentful management api by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/3
* feat(provider): introduce app_installation resource by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/5
* chore(github/workflows): configure release workflow by @cysp in https://github.com/cysp/terraform-provider-contentful/pull/6

### New Contributors

* @cysp made their first contribution in https://github.com/cysp/terraform-provider-contentful/pull/1

**Full Changelog**: https://github.com/cysp/terraform-provider-contentful/commits/v0.0.1
