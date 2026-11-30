# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0/).

## [0.2.0](https://github.com/temporalio/cloud-operator/compare/v0.1.0...v0.2.0) - 2026-11-30

### Features

- **serviceaccount:** resolve project refs and share resolved references ([`32e413b`](https://github.com/temporalio/cloud-operator/commit/32e413bab0a6406ebb5bf9b17c8fdbe0f998828b))
- **serviceaccount:** adopt existing service accounts ([`cf4b6f7`](https://github.com/temporalio/cloud-operator/commit/cf4b6f78b6e6ca34d5bbcd1cf8d08f8199fc5986))
- **project:** adopt existing projects by resource-id ([`4b68141`](https://github.com/temporalio/cloud-operator/commit/4b68141319ed6bebc967e9d6df4991f2ffd10c5e))
- **apikey:** run the api key controller and test it against temporal cloud ([`e08fe0b`](https://github.com/temporalio/cloud-operator/commit/e08fe0b5dca9a5791c267b5cf972ec933486cae5))
- **apikey:** delete api keys and keep the token secret on retain ([`168f83f`](https://github.com/temporalio/cloud-operator/commit/168f83fca6aed53c21de018af1ddca95021c333c))
- **apikey:** update mutable api key fields and add controller tests ([`638f878`](https://github.com/temporalio/cloud-operator/commit/638f8786ed4df72b52b301d2f9d1ee9f0dc35c82))
- **apikey:** create api keys and store their tokens in secrets ([`627d52f`](https://github.com/temporalio/cloud-operator/commit/627d52f9d31c768ec923cddd5548b4281d5d8319))
- **reference:** resolve service account refs to temporal cloud ids ([`2ab2fee`](https://github.com/temporalio/cloud-operator/commit/2ab2fee0da239f7cfc8b8a4d8f2856f40cbe7ad9))
- **api:** require api key spec.token and make spec optional ([`0161cbf`](https://github.com/temporalio/cloud-operator/commit/0161cbf3712a8f65e35e5284b0392e8625a37b53))
- **admission:** validate adoption annotations with admission policies ([#64](https://github.com/temporalio/cloud-operator/pull/64)) ([`4a68ad7`](https://github.com/temporalio/cloud-operator/commit/4a68ad7cb322753442d5d1c31c691ed13d3ddc39))
- add project crd + proto helpers and unit tests ([`454a797`](https://github.com/temporalio/cloud-operator/commit/454a7975da00ee48d9c9eb5210b2b76ca7853d1f))
- **crd:** feat(crd): add service account CRD ([`3a5b7d3`](https://github.com/temporalio/cloud-operator/commit/3a5b7d3cd89b473301288d16e76ec39b8188b926))

### Bug Fixes

- **user:** build the User CR against the shared ref types ([`d972572`](https://github.com/temporalio/cloud-operator/commit/d9725727f30cbb1560d06bea665283ecb154fcc4))
- **namespace:** create the namespace specified in spec.project ([`83f4333`](https://github.com/temporalio/cloud-operator/commit/83f43331760bf86de2bde68952d1e164c89af541))
- remove periodic gh trigger ([`bb798cf`](https://github.com/temporalio/cloud-operator/commit/bb798cf0d15355fef3e6df0cf838ef530bab9c58))
- **crd:** updated display name doc string and account scoped access names ([`eb29842`](https://github.com/temporalio/cloud-operator/commit/eb29842ccd145ac6b69b14b3bd96952c81904127))

### Refactoring

- **adoption:** move the namespace adoption helpers into a shared package ([`8288abd`](https://github.com/temporalio/cloud-operator/commit/8288abd6e5a5d3c48fccef5280631db4f8ebfa08))
- **apikey:** use the shared deletion helpers ([`adfa697`](https://github.com/temporalio/cloud-operator/commit/adfa6975ff6690008643b7ebbaf25348c95a9ef6))
- make ObjectMeta non-optional ([`b77a2b5`](https://github.com/temporalio/cloud-operator/commit/b77a2b5876013fccba3a5f7ed1a318c0d43362c9))
- take the owner id from either the ref or the id ([`d546531`](https://github.com/temporalio/cloud-operator/commit/d546531a5c0da1def154aedd73d60f77d7050227))

### Documentation

- **changelog:** trim v0.1.0 entry ([`9e252cc`](https://github.com/temporalio/cloud-operator/commit/9e252ccc4dbc32914b6d85f49db1586f8bec370f))
- **changelog:** update for v0.1.0 [skip ci] ([`83e7583`](https://github.com/temporalio/cloud-operator/commit/83e758389142434e2a7378851f796cdbe4ec942c))

### Tests

- **e2e:** simplify the refs suite and check each resource directly ([`c93cf1d`](https://github.com/temporalio/cloud-operator/commit/c93cf1da564bee17ed2a4d6896a0c24ffeda788b))
- **e2e:** apply and delete dependent resources in one step ([`5649a06`](https://github.com/temporalio/cloud-operator/commit/5649a06db8688f21712a33ff06b56c1788ebb614))
- **e2e:** adopt a project, namespace and service account created outside the operator ([`5ef2fea`](https://github.com/temporalio/cloud-operator/commit/5ef2fead408dfd5cac07ec0e772ea21a771f210b))
- add end-to-end tests for namespaces against tcloud ([`9f80908`](https://github.com/temporalio/cloud-operator/commit/9f8090800c911dc206d01138616ce2af18037fcf))

### Build System

- **deps:** bump go.opentelemetry.io/otel/trace from 1.46.0 to 1.47.0 ([#83](https://github.com/temporalio/cloud-operator/pull/83)) ([`35997a1`](https://github.com/temporalio/cloud-operator/commit/35997a18af014eece2c43b5e33b22b8392757864))

### Continuous Integration

- require a linked issue on pull requests ([`8422de2`](https://github.com/temporalio/cloud-operator/commit/8422de2308859c57cdfb1c84e3f809120b65c818))
- test-cloud CI runner ([#88](https://github.com/temporalio/cloud-operator/pull/88)) ([`438d6e2`](https://github.com/temporalio/cloud-operator/commit/438d6e24fe95cbb746dd1a8d4c765bf3d91d1cc9))

### Chores

- add unit test conventions rule for coding agents ([#80](https://github.com/temporalio/cloud-operator/pull/80)) ([`33a3d8b`](https://github.com/temporalio/cloud-operator/commit/33a3d8bc2f8be493e80cd38ceee610fed68d8411))
- add comment conventions rule for coding agents ([#79](https://github.com/temporalio/cloud-operator/pull/79)) ([`1e84330`](https://github.com/temporalio/cloud-operator/commit/1e843307e93821743f34eeee7ec026abb70d532b))

### Other Changes

- adding a TODO from Tomba's review ([`4877570`](https://github.com/temporalio/cloud-operator/commit/48775704307e29a6e0af76fc2f2a91d4134bbee8))
- Add UserGroup adoption ([`8dfe127`](https://github.com/temporalio/cloud-operator/commit/8dfe127aa862df1170f25e5b7076af2c74ce873c))
- User adoption ([`9c74d2e`](https://github.com/temporalio/cloud-operator/commit/9c74d2ea3715af33ff98fae634889e5e8ee1a419))
- Use Cloud's default page size for GetUserGroupMembers ([`da43402`](https://github.com/temporalio/cloud-operator/commit/da43402ef4f01d0d2b9e7fa1f5393c338933afd6))
- Add UserGroup member tests ([`bd01de4`](https://github.com/temporalio/cloud-operator/commit/bd01de408df9cc135d6d50f7569a7ccc2982d952))
- Splitting a follow up fix ([`90adfa1`](https://github.com/temporalio/cloud-operator/commit/90adfa174c8cfe80a1bef52dd96821d1432e1aa2))
- UserGroup members ([`c7e9da9`](https://github.com/temporalio/cloud-operator/commit/c7e9da9b87ece27dc4bb790d0f6f35a828b5a0f4))
- Add UserGroup controller ([`d690687`](https://github.com/temporalio/cloud-operator/commit/d69068733a331c18d35be5bc30750e3e7a930f38))
- adding latest and sync ([`971d93e`](https://github.com/temporalio/cloud-operator/commit/971d93eac797cb697b45e8b22e79620f743a5051))
- UserGroup controller ([`09733d4`](https://github.com/temporalio/cloud-operator/commit/09733d46c7690dd0f456af520a6c11dc09be95e1))
- Fix main build after ResolvedReference rename ([`441a819`](https://github.com/temporalio/cloud-operator/commit/441a8195923dd6d921478fe02f2a5ee46c0f2eea))
- Fix UserGroupReferences after ResolvedReference rename ([`2f7bd40`](https://github.com/temporalio/cloud-operator/commit/2f7bd404a641ce36169dfd37c954b3a2ae2dbc61))
- Address review from Tomba ([`50c1924`](https://github.com/temporalio/cloud-operator/commit/50c1924b81fa2b4b5fbaa9cd5702ba680b6cf2a1))
- Add UserGroup CRD ([`71448a6`](https://github.com/temporalio/cloud-operator/commit/71448a659bb5912c24cb3635c710be02af2cb155))
- Add User controller ([`a4af638`](https://github.com/temporalio/cloud-operator/commit/a4af638960a565906601fc9b7d4b796ec7738b2c))
- Share deletion helpers across controllers and align namespace controller layout ([#86](https://github.com/temporalio/cloud-operator/pull/86)) ([`f7abb6e`](https://github.com/temporalio/cloud-operator/commit/f7abb6e9d17ac8befbbb6e27f535e05f1847a7e7))
- Add User CRD ([`0284349`](https://github.com/temporalio/cloud-operator/commit/0284349a6d76490a0e37ce3b5aa9adc0ef1bb90d))
- Add project controller implementation ([`5e11783`](https://github.com/temporalio/cloud-operator/commit/5e11783a3f152f7bf9156eafd0ead3a2cc6cf8a1))
- Remove +optional marker from Namespace ObjectMeta ([`cec2bcf`](https://github.com/temporalio/cloud-operator/commit/cec2bcf04c967a0a2f9a3fecfe8dde8e6003b3b3))
- Address review from Jay ([`915c952`](https://github.com/temporalio/cloud-operator/commit/915c952624b50af9d8e44394f03bf06c299354a7))
- add service account controller ([#72](https://github.com/temporalio/cloud-operator/pull/72)) ([`66eca48`](https://github.com/temporalio/cloud-operator/commit/66eca4828b4f1edb291b9623d3068383a8231464))
- Convert adoption reconcile tests to table tests ([`0722ff5`](https://github.com/temporalio/cloud-operator/commit/0722ff5a6fc2e9843971843c30d2387b3a536463))
- Refactor adoptNamespace tests into a table test ([`f1836db`](https://github.com/temporalio/cloud-operator/commit/f1836db0cb6ef08c23cdf578d3d0fa557518933c))
- Adopt existing Temporal Cloud Namespaces by resource-id ([`97b9673`](https://github.com/temporalio/cloud-operator/commit/97b96732de83c81fcbe96baa8fb8cc4c1c4dca32))
- add APIKey CRD and proto conversions ([`ec94270`](https://github.com/temporalio/cloud-operator/commit/ec94270865439aa90a8e0ee04eee157cf7ecbdc2))
- Fix the shared adoption helpers in pkg/resource/base ([#71](https://github.com/temporalio/cloud-operator/pull/71)) ([`a390514`](https://github.com/temporalio/cloud-operator/commit/a39051493d4cdc74031d33688482ca501f83b5ab))
- bump kube-temporal dependency to v0.8.0 ([`c657fd6`](https://github.com/temporalio/cloud-operator/commit/c657fd6bb751680a6f379f344a1cc2816896817f))
- refactor reconcilers for latest kube-temporal ([`586c9a2`](https://github.com/temporalio/cloud-operator/commit/586c9a2d9c4b7028de796811f2b7a68c9faaf825))
- Change Namespace.Spec.Project structure ([`80c5d18`](https://github.com/temporalio/cloud-operator/commit/80c5d18f84259d743311ccdfe05899d3b81de9f9))
- refactor the FromProto methods to return structs ([`5ce1615`](https://github.com/temporalio/cloud-operator/commit/5ce1615726292b567c66d5715c3f12c62b94e0ad))
- Refactor v1alpha1 api proto helpers, move namespace_test.go tests to v1alpha1_test package ([`7b9e66d`](https://github.com/temporalio/cloud-operator/commit/7b9e66da855e1a5990a8f96e339eda446b4e5586))
- Add adoption-policy annotation and AdoptionPolicy type ([`caaf8d6`](https://github.com/temporalio/cloud-operator/commit/caaf8d635c97dbf3b3c197ce5c0395ea4b89351a))
- update README to point to v0.1.0 ([`e0a14a1`](https://github.com/temporalio/cloud-operator/commit/e0a14a16e94e7c1f232dc93975892a64c5e52630))

## [0.1.0](https://github.com/temporalio/cloud-operator/releases/tag/v0.1.0) - 2026-10-30

### Features

- **crd:** show ID, state and region in kubectl get namespaces ([`ccb261f`](https://github.com/temporalio/cloud-operator/commit/ccb261fdcdb53d829a9c1173cf2cdadcead3d8b7))
- add secret and setup default cloud client ([`6ae9cf9`](https://github.com/temporalio/cloud-operator/commit/6ae9cf9efbc316d6799b89c2697218530049067c))
- **crd:** add shared Cloud resource types ([`7ab78a1`](https://github.com/temporalio/cloud-operator/commit/7ab78a199caa7a94a8b8716be19d102f65b411c5))
- **crd:** define Namespace spec and validation ([`9ca6e1b`](https://github.com/temporalio/cloud-operator/commit/9ca6e1b0a866a2cd78d61d982a70d800e28d5c5b))

### Bug Fixes

- ignore empty cloud blocks for fields unset in the namespace CR ([`e10c6ab`](https://github.com/temporalio/cloud-operator/commit/e10c6ab36ed398f56cb34631f68bc788bbaf9834))

### Refactoring

- **crd:** rename Namespace ProjectID field to Project ([`624b767`](https://github.com/temporalio/cloud-operator/commit/624b7679b1152215f3c69bcbf08df44cd032ce12))

### Documentation

- use placeholder account ID in example output ([`5be9c8b`](https://github.com/temporalio/cloud-operator/commit/5be9c8ba5a7e293bbca7505708831b1ecfb20002))
- address doc review comments ([`52f662b`](https://github.com/temporalio/cloud-operator/commit/52f662b6b73d47a987fb3d8576432815b3999b88))
- refactor README and install guide ([`6fd6cf5`](https://github.com/temporalio/cloud-operator/commit/6fd6cf5afa81f44644ff48b41e8a5d745ec0b052))
- **crd:** add proposal for CRD conventions ([`6b98125`](https://github.com/temporalio/cloud-operator/commit/6b981253fd3ad01c6c4e20c2a866345b75dd9f4c))

### Tests

- **e2e:** add Temporal Cloud e2e harness ([`4e164c7`](https://github.com/temporalio/cloud-operator/commit/4e164c7a8ebe1f9d98aaaa3463598c2009067597))
- **e2e:** add Temporal Cloud pre-flight check for e2e tests ([`8bb29e7`](https://github.com/temporalio/cloud-operator/commit/8bb29e77c717c5554c27038cb21f08f3a7501253))
- **e2e:** replace patched manifests with static fixtures ([`01a7021`](https://github.com/temporalio/cloud-operator/commit/01a70218c03cfdbef028a1705980ec6a14707cfa))

### Other Changes

- Publish images to Docker Hub on release ([`e46947d`](https://github.com/temporalio/cloud-operator/commit/e46947de192491cf518ddd10f6cd43ca38823eb2))
- updated docs for namespace lifecycle protection ([`adcc594`](https://github.com/temporalio/cloud-operator/commit/adcc5949c427c1cab95df954554e4a06b1b52285))
- updated install guide and a minor fix in main ([`fface5d`](https://github.com/temporalio/cloud-operator/commit/fface5d538771c91cb6119ef9c2bd971d8e94170))
- Turn off deletion protection in Temporal Cloud before deleting ([`02c02d3`](https://github.com/temporalio/cloud-operator/commit/02c02d3078573b7b733cabba6fe45a25eb8c7afd))
- Block delete when deletion protection is enabled ([`48bf442`](https://github.com/temporalio/cloud-operator/commit/48bf442a52c674d401f26428648d56af9084de82))
- Surface invalid deletion policy as Stalled and requeue; accept any case ([`94d2b66`](https://github.com/temporalio/cloud-operator/commit/94d2b66dc7a23f4ecc4fb212083ca5c8e1e590b3))
- gofmt fake server namespace.go ([`d10f12f`](https://github.com/temporalio/cloud-operator/commit/d10f12f66c694992e829c43cc9aff6c9f350deb9))
- Address review: use kube-temporal v0.6.0, deletion policy type, delete tests ([`e1109dc`](https://github.com/temporalio/cloud-operator/commit/e1109dc04b35c914c4352be3bc4324f04fdb6fa3))
- Add deletion policy field and decision logic ([`b86360d`](https://github.com/temporalio/cloud-operator/commit/b86360d3fabfe2b1b5e1b436904aab7315ec3bc1))
- Add separate GetNamespace assertion helper ([`537121a`](https://github.com/temporalio/cloud-operator/commit/537121a8933133f174635701b5dcc397c965203b))
- introduce a fake Temporal Cloud server ([`aa26079`](https://github.com/temporalio/cloud-operator/commit/aa260794b655e83717397b3b24d2ac43383598c4))
- Add implementation and helpers for ResourceSetLatest and ResourceSync ([`6c40758`](https://github.com/temporalio/cloud-operator/commit/6c4075859d595bf344b1754102871e3a6f3adf57))
- rename resource-operator to cloud-operator ([`1af3dd7`](https://github.com/temporalio/cloud-operator/commit/1af3dd77204cf11bfc3f66232399b73580fbeaa0))
- integrate kube-temporal base reconciler library ([`e03d12a`](https://github.com/temporalio/cloud-operator/commit/e03d12a14ce6c8585277bb4af0dcd51b5c1f414e))
- Temporal Cloud client/connection handling ([`af0e3d2`](https://github.com/temporalio/cloud-operator/commit/af0e3d23dac914b5c6a8ec577956b7eab0e22c0b))
- use kube-temporal@v0.2.0 with base controller ([`9316351`](https://github.com/temporalio/cloud-operator/commit/93163517feccd5f45fc526419a81b016143f302d))
- add api/cloud and get all tests succeeding ([`d1a4692`](https://github.com/temporalio/cloud-operator/commit/d1a4692dc1652a5a7dd1ae95114c0b257b3d36e8))
- update gdt test cases and kustomization files ([`032bd0c`](https://github.com/temporalio/cloud-operator/commit/032bd0c729547c120ef78c6c22247e18c065dccc))
- update Dockerfile for required go builder image ([`b24492a`](https://github.com/temporalio/cloud-operator/commit/b24492a3d7673cc13abb3d475a28d49eeb91666e))
- Bump google.golang.org/grpc from 1.82.1 to 1.83.2 ([`21851da`](https://github.com/temporalio/cloud-operator/commit/21851da240ea42311dac9ef8ebc2be06fb040bb5))
- Bump go.opentelemetry.io/otel/sdk from 1.44.0 to 1.45.0 ([`3da038c`](https://github.com/temporalio/cloud-operator/commit/3da038c7f4df69371d991b16bce5408cab13f8ca))
- Uplift temporalio/kube-temporal to v0.1.0 ([`5c99376`](https://github.com/temporalio/cloud-operator/commit/5c99376993c4b994d7aff670432214c5887687e0))
- add kustomize artifacts and update Makefiles ([`50d3e32`](https://github.com/temporalio/cloud-operator/commit/50d3e32206a2d0bedd07278b1202bbebc98bb982))
