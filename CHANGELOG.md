# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.3.1](https://github.com/deploymenttheory/go-sdk-msteams/compare/v0.3.0...v0.3.1) (2026-12-14)


### Bug Fixes

* **sdk:** read back resources after empty create responses ([faf40ef](https://github.com/deploymenttheory/go-sdk-msteams/commit/faf40ef276d949a3782dc81716450965f1ca5b37))

## [0.3.0](https://github.com/deploymenttheory/go-sdk-msteams/compare/v0.2.0...v0.3.0) (2026-12-11)


### Features

* **refactor:** adopt Resty v3 and request builders ([#391](https://github.com/deploymenttheory/go-sdk-msteams/issues/391)) ([1c97633](https://github.com/deploymenttheory/go-sdk-msteams/commit/1c976334d67c09a694d09a24833b6eb615ad50d0))


### Bug Fixes

* **ci:** update Release Please authentication and retry failures ([#392](https://github.com/deploymenttheory/go-sdk-msteams/issues/392)) ([ce505d3](https://github.com/deploymenttheory/go-sdk-msteams/commit/ce505d39063ee016cc4b070d4a3a1e62fc7f2e40))

## [0.2.0](https://github.com/deploymenttheory/go-sdk-msteams/compare/v0.1.0...v0.2.0) (2026-12-10)


### Features

* **ci:** automate weekly PowerShell API comparisons ([#385](https://github.com/deploymenttheory/go-sdk-msteams/issues/385)) ([9ca22fc](https://github.com/deploymenttheory/go-sdk-msteams/commit/9ca22fc7d093f7063e00f1f7e42f7fbc5e1e4a3a))

## [0.1.0](https://github.com/deploymenttheory/go-sdk-msteams/compare/v0.0.1...v0.1.0) (2026-12-08)


### Features

* add bounded call queue inventory traversal ([#367](https://github.com/deploymenttheory/go-sdk-msteams/issues/367)) ([0c38960](https://github.com/deploymenttheory/go-sdk-msteams/commit/0c38960648188034a81c39fce5cfd351cf9ddc1c))
* **calling:** add bounded auto-attendant inventory traversal ([#376](https://github.com/deploymenttheory/go-sdk-msteams/issues/376)) ([24995ea](https://github.com/deploymenttheory/go-sdk-msteams/commit/24995ea4ffd8a4f8614f28515fd9369c6cc5e62f))
* expose typed unified app manifest metadata ([#373](https://github.com/deploymenttheory/go-sdk-msteams/issues/373)) ([10ccc4d](https://github.com/deploymenttheory/go-sdk-msteams/commit/10ccc4d1aba4d97ce12ce20ffc5697f7f5b7665d))
* **extensions:** support explicit app-version submissions ([#379](https://github.com/deploymenttheory/go-sdk-msteams/issues/379)) ([c99e7bd](https://github.com/deploymenttheory/go-sdk-msteams/commit/c99e7bda092b3239be09f1c0c32af573ad7e3c49))
* **pol:** implement BYOD and desks policy management parity ([#336](https://github.com/deploymenttheory/go-sdk-msteams/issues/336)) ([e0929fa](https://github.com/deploymenttheory/go-sdk-msteams/commit/e0929fab21223937769755dee980b99e8f536fb4)), closes [#158](https://github.com/deploymenttheory/go-sdk-msteams/issues/158)
* **pol:** implement first party meeting template configuration management parity ([#327](https://github.com/deploymenttheory/go-sdk-msteams/issues/327)) ([fb04fe2](https://github.com/deploymenttheory/go-sdk-msteams/commit/fb04fe2b841c55ff41fcd728d37ec608031629c1)), closes [#121](https://github.com/deploymenttheory/go-sdk-msteams/issues/121)
* **pol:** implement guest calling configuration management parity ([#325](https://github.com/deploymenttheory/go-sdk-msteams/issues/325)) ([68fc812](https://github.com/deploymenttheory/go-sdk-msteams/commit/68fc812b0def0556c4cd63c6d988d44df283b843)), closes [#122](https://github.com/deploymenttheory/go-sdk-msteams/issues/122)
* **pol:** implement guest meeting configuration management parity ([#328](https://github.com/deploymenttheory/go-sdk-msteams/issues/328)) ([bb56e7b](https://github.com/deploymenttheory/go-sdk-msteams/commit/bb56e7ba2d00715027a5db4f489f9f7ef6e2a9da)), closes [#123](https://github.com/deploymenttheory/go-sdk-msteams/issues/123)
* **pol:** implement guest messaging configuration management parity ([#329](https://github.com/deploymenttheory/go-sdk-msteams/issues/329)) ([27e3d3c](https://github.com/deploymenttheory/go-sdk-msteams/commit/27e3d3c49800d442aad564be665dc30343611d41))
* **pol:** implement IP phone policy management parity ([#337](https://github.com/deploymenttheory/go-sdk-msteams/issues/337)) ([098f8c2](https://github.com/deploymenttheory/go-sdk-msteams/commit/098f8c269fa507fa2424d3f78305c9cd8e7ad730)), closes [#159](https://github.com/deploymenttheory/go-sdk-msteams/issues/159)
* **pol:** implement media connectivity policy management parity ([#333](https://github.com/deploymenttheory/go-sdk-msteams/issues/333)) ([d76b7d2](https://github.com/deploymenttheory/go-sdk-msteams/commit/d76b7d228e85bb6e6cc83e390897de99abca8852)), closes [#125](https://github.com/deploymenttheory/go-sdk-msteams/issues/125)
* **pol:** implement media logging policy management parity ([#334](https://github.com/deploymenttheory/go-sdk-msteams/issues/334)) ([af84f00](https://github.com/deploymenttheory/go-sdk-msteams/commit/af84f00a22fc088c343deb0c6b53ffbe61c810c4))
* **pol:** implement meeting broadcast configuration management parity ([#330](https://github.com/deploymenttheory/go-sdk-msteams/issues/330)) ([3148cc9](https://github.com/deploymenttheory/go-sdk-msteams/commit/3148cc9cd669618042f732188f3c1a79de365f20)), closes [#127](https://github.com/deploymenttheory/go-sdk-msteams/issues/127)
* **pol:** implement meeting broadcast policy management parity ([#335](https://github.com/deploymenttheory/go-sdk-msteams/issues/335)) ([7c050d8](https://github.com/deploymenttheory/go-sdk-msteams/commit/7c050d877b9919e2512fb0bbeab9479d25697f49)), closes [#128](https://github.com/deploymenttheory/go-sdk-msteams/issues/128)
* **pol:** implement meeting configuration management parity ([#332](https://github.com/deploymenttheory/go-sdk-msteams/issues/332)) ([f6568a7](https://github.com/deploymenttheory/go-sdk-msteams/commit/f6568a76e0ffda65d45e56584a8440edac6127c5))
* **pol:** implement Teams AI policy management parity ([#338](https://github.com/deploymenttheory/go-sdk-msteams/issues/338)) ([2f15ca8](https://github.com/deploymenttheory/go-sdk-msteams/commit/2f15ca8ca89ae019890071dd8e5e1984bb19bf1b)), closes [#157](https://github.com/deploymenttheory/go-sdk-msteams/issues/157)
* **pol:** implement tenant migration configuration management parity ([#331](https://github.com/deploymenttheory/go-sdk-msteams/issues/331)) ([03197b9](https://github.com/deploymenttheory/go-sdk-msteams/commit/03197b9b98815476f000d8d81da450b4d70cc8d0)), closes [#160](https://github.com/deploymenttheory/go-sdk-msteams/issues/160)
* **pol:** implement work location detection policy management parity ([#339](https://github.com/deploymenttheory/go-sdk-msteams/issues/339)) ([c482e41](https://github.com/deploymenttheory/go-sdk-msteams/commit/c482e416e0cc6d23e644eb942383fcf0b77f2d3e))
* progress policy, calling, extension and acceptance workflows ([#366](https://github.com/deploymenttheory/go-sdk-msteams/issues/366)) ([e4c3121](https://github.com/deploymenttheory/go-sdk-msteams/commit/e4c3121259a72d62fb17a03b16c1d72aa8d34cb0))


### Bug Fixes

* **calling:** report failed workflow outcomes in examples ([#374](https://github.com/deploymenttheory/go-sdk-msteams/issues/374)) ([58b5a35](https://github.com/deploymenttheory/go-sdk-msteams/commit/58b5a3537db5546a2fc795d5c501aea9ecaedfb8))
* **ci:** enable release-please publishing and manual recovery ([#382](https://github.com/deploymenttheory/go-sdk-msteams/issues/382)) ([d6c6776](https://github.com/deploymenttheory/go-sdk-msteams/commit/d6c67768ab6b9a6f48be26296316afd1a0a26a28))
* **ci:** load package exports before lint analysis ([#359](https://github.com/deploymenttheory/go-sdk-msteams/issues/359)) ([39bdb6a](https://github.com/deploymenttheory/go-sdk-msteams/commit/39bdb6a22da8e700050c9e53715807697c405cbc))
* **core:** preserve directory reads and staged operation receipts ([#341](https://github.com/deploymenttheory/go-sdk-msteams/issues/341)) ([c4008db](https://github.com/deploymenttheory/go-sdk-msteams/commit/c4008db26e727b3fdfbdea2d6323b71c474b5263))
* do not replay ambiguous call template updates ([#368](https://github.com/deploymenttheory/go-sdk-msteams/issues/368)) ([ea8d672](https://github.com/deploymenttheory/go-sdk-msteams/commit/ea8d6727ecf4b906469900f12025474d888be7af))
* **ext90:** preserve tenant wire fields and Modern request identity ([#360](https://github.com/deploymenttheory/go-sdk-msteams/issues/360)) ([185ad5c](https://github.com/deploymenttheory/go-sdk-msteams/commit/185ad5c7db97360613ccd52f395e771be204ad7b))
* **ext90:** qualify AI and group search offline contracts ([#357](https://github.com/deploymenttheory/go-sdk-msteams/issues/357)) ([a83db24](https://github.com/deploymenttheory/go-sdk-msteams/commit/a83db240ab8b05b04f7b1eecaf1a30804e8a131f))
* **pol:** complete compiled configuration read conversions ([#356](https://github.com/deploymenttheory/go-sdk-msteams/issues/356)) ([daf5bd0](https://github.com/deploymenttheory/go-sdk-msteams/commit/daf5bd01160d2faa0d8804748fa738941ca77e93))
* **pol:** enforce configuration binding and qualify compiled contracts ([#355](https://github.com/deploymenttheory/go-sdk-msteams/issues/355)) ([d8e8aa0](https://github.com/deploymenttheory/go-sdk-msteams/commit/d8e8aa06d94f517d0e66514d25d35e7b10743b89))
* **pol:** validate filters and qualify integrated policy contracts ([#347](https://github.com/deploymenttheory/go-sdk-msteams/issues/347)) ([09af6f8](https://github.com/deploymenttheory/go-sdk-msteams/commit/09af6f86d59d7af0564c31811b7923b6ba693dc0))
* reject null voicemail assignment operation success ([#369](https://github.com/deploymenttheory/go-sdk-msteams/issues/369)) ([4f5670e](https://github.com/deploymenttheory/go-sdk-msteams/commit/4f5670e24384e49e131e38295c6c22dba23ff2fb))
* tidy up ([1bf712f](https://github.com/deploymenttheory/go-sdk-msteams/commit/1bf712f31d69d0b294b848f1bbb9c47172d49359))

## 1.0.0 (2026-11-23)


### Features

* **auth:** add managed identity and CI workload federation ([#214](https://github.com/deploymenttheory/go-sdk-msteams/issues/214)) ([ee3d2de](https://github.com/deploymenttheory/go-sdk-msteams/commit/ee3d2de597c7a7be88166bf73118170defdf19de))
* **auth:** add portable certificate and client-secret authentication ([#209](https://github.com/deploymenttheory/go-sdk-msteams/issues/209)) ([da821be](https://github.com/deploymenttheory/go-sdk-msteams/commit/da821bed6d3ac981fe9468c07b0b57b35e5816d8))
* **auth:** implement delegated login and Azure credential integration ([#212](https://github.com/deploymenttheory/go-sdk-msteams/issues/212)) ([32b4486](https://github.com/deploymenttheory/go-sdk-msteams/commit/32b4486747a0f2f68411f9da8f10aab7fa31fb63))
* **auth:** implement resource-aware supplied tokens and refresh coordination ([#207](https://github.com/deploymenttheory/go-sdk-msteams/issues/207)) ([99a6043](https://github.com/deploymenttheory/go-sdk-msteams/commit/99a6043f87005f7d61337f178a7426c7e8840227))
* **auth:** map PowerShell connection and environment helpers to SDK sessions ([#218](https://github.com/deploymenttheory/go-sdk-msteams/issues/218)) ([11fea7e](https://github.com/deploymenttheory/go-sdk-msteams/commit/11fea7eba82529f662b4acbea060af32c347bea9))
* **auth:** report command capabilities and operation access failures ([#216](https://github.com/deploymenttheory/go-sdk-msteams/issues/216)) ([641499f](https://github.com/deploymenttheory/go-sdk-msteams/commit/641499f9d6bdd3745e210202cbc60225cb64109e))
* **base:** add reproducible MicrosoftTeams baseline discovery ([#199](https://github.com/deploymenttheory/go-sdk-msteams/issues/199)) ([fbba04a](https://github.com/deploymenttheory/go-sdk-msteams/commit/fbba04aa86cdb112a02aa37c57bdfe594a962456))
* **base:** maintain the capability and verification coverage ledger ([#204](https://github.com/deploymenttheory/go-sdk-msteams/issues/204)) ([3df58a9](https://github.com/deploymenttheory/go-sdk-msteams/commit/3df58a9fda790e45dee67317a23a5ab43ef0e65e))
* CALL and EXT management parity (stacked families) ([#323](https://github.com/deploymenttheory/go-sdk-msteams/issues/323)) ([c277a57](https://github.com/deploymenttheory/go-sdk-msteams/commit/c277a579de02f60314ee94f42cae66cb4e895812))
* **ci:** support selective acceptance test skips ([8c49f72](https://github.com/deploymenttheory/go-sdk-msteams/commit/8c49f72a8a39a57a52b5e2d0ecc568538e331c9f))
* **core:** add beta team-operation status and resumable waits ([#242](https://github.com/deploymenttheory/go-sdk-msteams/issues/242)) ([ac7914a](https://github.com/deploymenttheory/go-sdk-msteams/commit/ac7914ad1a5a13ada8b1010806c029a6d4503c80))
* **core:** add deployment and migration services ([#245](https://github.com/deploymenttheory/go-sdk-msteams/issues/245)) ([ca41361](https://github.com/deploymenttheory/go-sdk-msteams/commit/ca41361b9c37c997d5bfc6569761eefc81417e8c))
* **core:** add shared-channel relationships and command compositions ([#243](https://github.com/deploymenttheory/go-sdk-msteams/issues/243)) ([b771b02](https://github.com/deploymenttheory/go-sdk-msteams/commit/b771b02d06632ed655c6f8929d34a7492e99eaeb))
* **core:** add targeting policies and hierarchy operations ([#244](https://github.com/deploymenttheory/go-sdk-msteams/issues/244)) ([1e040cd](https://github.com/deploymenttheory/go-sdk-msteams/commit/1e040cd5e06ad2f9af42d9b39657491cdeb0cc5c))
* **core:** implement channel CRUD and management compositions ([#240](https://github.com/deploymenttheory/go-sdk-msteams/issues/240)) ([ac15c2d](https://github.com/deploymenttheory/go-sdk-msteams/commit/ac15c2db20b1f5f5ef48ba0d908667924a9821d3))
* **core:** implement channel membership CRUD and user compositions ([#241](https://github.com/deploymenttheory/go-sdk-msteams/issues/241)) ([6ee7b06](https://github.com/deploymenttheory/go-sdk-msteams/commit/6ee7b06bb366d70b0a3dd938ba7fccfe448e4cc5))
* **core:** implement memberships and team user compositions ([#237](https://github.com/deploymenttheory/go-sdk-msteams/issues/237)) ([1f08eeb](https://github.com/deploymenttheory/go-sdk-msteams/commit/1f08eebf0faa9dac66c86a8b3d244915a23d2e27))
* **core:** implement team resources and management compositions ([#234](https://github.com/deploymenttheory/go-sdk-msteams/issues/234)) ([da05a19](https://github.com/deploymenttheory/go-sdk-msteams/commit/da05a19931a6fc8c62adfd3f3a44cf9b5db8887d))
* **core:** implement team template CRUD and local builders ([#233](https://github.com/deploymenttheory/go-sdk-msteams/issues/233)) ([bd7ac7d](https://github.com/deploymenttheory/go-sdk-msteams/commit/bd7ac7dd5a629d0942486efb085f41a2a5886518))
* **delta:** compare semantic contracts and map SDK impact ([#206](https://github.com/deploymenttheory/go-sdk-msteams/issues/206)) ([82490a5](https://github.com/deploymenttheory/go-sdk-msteams/commit/82490a524e5fec82d2c2d0f69720d6880560cae6))
* **fnd:** wire root client configuration and typed service composition ([#205](https://github.com/deploymenttheory/go-sdk-msteams/issues/205)) ([8220cb8](https://github.com/deploymenttheory/go-sdk-msteams/commit/8220cb8abb108b39b7b8d8d7f29bcd997732eda0))
* **http:** add backend-aware pagination and partial list results ([#215](https://github.com/deploymenttheory/go-sdk-msteams/issues/215)) ([f6da1ce](https://github.com/deploymenttheory/go-sdk-msteams/commit/f6da1ce14ecebe36189c1f882de64ee1de8ca9de))
* **http:** add bounded operation polling and propagation waits ([#217](https://github.com/deploymenttheory/go-sdk-msteams/issues/217)) ([ab98359](https://github.com/deploymenttheory/go-sdk-msteams/commit/ab983594035002f0a97b724b70849a77eea56ddb))
* **http:** add bounded stream transfers and partial batch outcomes ([#219](https://github.com/deploymenttheory/go-sdk-msteams/issues/219)) ([df32cf0](https://github.com/deploymenttheory/go-sdk-msteams/commit/df32cf0bcd05970841e7e2cf3f9f2e5a503248ea))
* **http:** add redacted logging, tracing and transport configuration ([#222](https://github.com/deploymenttheory/go-sdk-msteams/issues/222)) ([47a4d84](https://github.com/deploymenttheory/go-sdk-msteams/commit/47a4d847ddc9a27d6bea5b84f302c7c3a6351348))
* **http:** bound retries, token replacement and concurrency ([#213](https://github.com/deploymenttheory/go-sdk-msteams/issues/213)) ([53c4a1d](https://github.com/deploymenttheory/go-sdk-msteams/commit/53c4a1dfc29b6e13279e0a3242040dc933fc1711))
* **http:** implement backend routing and normalized errors ([#211](https://github.com/deploymenttheory/go-sdk-msteams/issues/211)) ([dc4f993](https://github.com/deploymenttheory/go-sdk-msteams/commit/dc4f993cfe3683fa16671023b8a9aae8f48e449e))
* **http:** validate resource-specific paging success status ([#236](https://github.com/deploymenttheory/go-sdk-msteams/issues/236)) ([ccce2fd](https://github.com/deploymenttheory/go-sdk-msteams/commit/ccce2fdc6286082b13a5cf9f4e3af1f96b74bb16))
* **pol:** add application meeting configuration operations ([#246](https://github.com/deploymenttheory/go-sdk-msteams/issues/246)) ([81930ad](https://github.com/deploymenttheory/go-sdk-msteams/commit/81930ada6c83161529e591260d46d45913e3d1a2))
* **pol:** add federation resource operations ([#247](https://github.com/deploymenttheory/go-sdk-msteams/issues/247)) ([5f7d301](https://github.com/deploymenttheory/go-sdk-msteams/commit/5f7d301950e41eed52f0191617dec7dec3b8151d))
* **pol:** add meeting template configuration and permission services ([ea2ea3a](https://github.com/deploymenttheory/go-sdk-msteams/commit/ea2ea3a0f2e32398cae0387ca4d89ddcd13a83dd))
* **pol:** add meeting template configuration and permission services ([f473b4c](https://github.com/deploymenttheory/go-sdk-msteams/commit/f473b4c52648c257306474de8b761014dfe061d0))
* **pol:** add meeting template configuration and permission services ([#286](https://github.com/deploymenttheory/go-sdk-msteams/issues/286)) ([ea2ea3a](https://github.com/deploymenttheory/go-sdk-msteams/commit/ea2ea3a0f2e32398cae0387ca4d89ddcd13a83dd))
* **pol:** add messaging and migration configuration services ([45a185e](https://github.com/deploymenttheory/go-sdk-msteams/commit/45a185ec3f99d840a06a5dce98bb12f9c95abf93))
* **pol:** add mobility and multi-tenant configuration services ([4847d24](https://github.com/deploymenttheory/go-sdk-msteams/commit/4847d24839cef9947c0f61995ea43e3438dd0ab1))
* **pol:** add native education assignments policy management ([#267](https://github.com/deploymenttheory/go-sdk-msteams/issues/267)) ([871a50c](https://github.com/deploymenttheory/go-sdk-msteams/commit/871a50c1edbf678986b4c2fb27a9eee2ad2fe19f))
* **pol:** add native enhanced encryption policy management ([#269](https://github.com/deploymenttheory/go-sdk-msteams/issues/269)) ([05324f8](https://github.com/deploymenttheory/go-sdk-msteams/commit/05324f810452c1be73ff60d97be07d4bb15a6086))
* **pol:** add native meeting and messaging policy services ([ea58968](https://github.com/deploymenttheory/go-sdk-msteams/commit/ea58968adfba610097019d13a5215482592e9b95))
* **pol:** add native meeting and messaging policy services ([2db6dc6](https://github.com/deploymenttheory/go-sdk-msteams/commit/2db6dc6b43dfa43f333d1e81013434e2666531c8))
* **pol:** add native meeting and messaging policy services ([#285](https://github.com/deploymenttheory/go-sdk-msteams/issues/285)) ([ea58968](https://github.com/deploymenttheory/go-sdk-msteams/commit/ea58968adfba610097019d13a5215482592e9b95))
* **pol:** add native Teams custom banner text CRUD ([#266](https://github.com/deploymenttheory/go-sdk-msteams/issues/266)) ([cbca0f6](https://github.com/deploymenttheory/go-sdk-msteams/commit/cbca0f6c4390554662bceefe894d633af5556cff))
* **pol:** add native Teams education configuration management ([#268](https://github.com/deploymenttheory/go-sdk-msteams/issues/268)) ([7e62f6d](https://github.com/deploymenttheory/go-sdk-msteams/commit/7e62f6df628bc0d6dd348e281310bd98d2b0ed82))
* **pol:** add native Teams events policy management ([#270](https://github.com/deploymenttheory/go-sdk-msteams/issues/270)) ([edf78bc](https://github.com/deploymenttheory/go-sdk-msteams/commit/edf78bc3cea45ef4473e3b9c2d5215bc07de11e8))
* **pol:** add native Teams feedback policy management ([#271](https://github.com/deploymenttheory/go-sdk-msteams/issues/271)) ([20f7a59](https://github.com/deploymenttheory/go-sdk-msteams/commit/20f7a592cb4fe48ef37961e92fb96d43796e2f50))
* **pol:** add native Teams files policy management ([#272](https://github.com/deploymenttheory/go-sdk-msteams/issues/272)) ([e913765](https://github.com/deploymenttheory/go-sdk-msteams/commit/e913765ca2af234ff2d0a6a314276c2cdf3791a7))
* **pol:** add network roaming and notification policy services ([c1235ef](https://github.com/deploymenttheory/go-sdk-msteams/commit/c1235ef87f917d1452ca3053fdf1980ee93a31cd))
* **pol:** add personal attendant and recording rollout policy services ([0839833](https://github.com/deploymenttheory/go-sdk-msteams/commit/083983358fc6c1f0615743a97d283a4a66c39db5))
* **pol:** add room video and shared calling policy services ([1848ba1](https://github.com/deploymenttheory/go-sdk-msteams/commit/1848ba16a9318715e039fbd6b1ca8af7be84516e))
* **pol:** add Shifts app and Shifts policy services ([#292](https://github.com/deploymenttheory/go-sdk-msteams/issues/292)) ([90f75c6](https://github.com/deploymenttheory/go-sdk-msteams/commit/90f75c6145d235fb06cf2734df9f560d184c61af))
* **pol:** implement application access policy CRUD and assignments ([#231](https://github.com/deploymenttheory/go-sdk-msteams/issues/231)) ([3cb4aac](https://github.com/deploymenttheory/go-sdk-msteams/commit/3cb4aac9e58b10a2895adbc312b4388ad9ec078f))
* **pol:** implement audio conferencing custom prompts ([#258](https://github.com/deploymenttheory/go-sdk-msteams/issues/258)) ([fb84fc9](https://github.com/deploymenttheory/go-sdk-msteams/commit/fb84fc9e1380e67060929534aaa73edec67243a0))
* **pol:** implement call hold CRUD and modern grants ([#260](https://github.com/deploymenttheory/go-sdk-msteams/issues/260)) ([f1bc75c](https://github.com/deploymenttheory/go-sdk-msteams/commit/f1bc75c3278f45348164a42a54edc5021170bf5e))
* **pol:** implement call park policy CRUD and grants ([#261](https://github.com/deploymenttheory/go-sdk-msteams/issues/261)) ([5a45c71](https://github.com/deploymenttheory/go-sdk-msteams/commit/5a45c71edd896b12c3df3aabd3e7534f42dff82c))
* **pol:** implement calling policy CRUD and assignments ([#262](https://github.com/deploymenttheory/go-sdk-msteams/issues/262)) ([ce909da](https://github.com/deploymenttheory/go-sdk-msteams/commit/ce909da59e6dfa5cb496ca5157e5b5c7f22c3094))
* **pol:** implement channels policy CRUD and modern grants ([#263](https://github.com/deploymenttheory/go-sdk-msteams/issues/263)) ([f87bcf7](https://github.com/deploymenttheory/go-sdk-msteams/commit/f87bcf70b05cb3a2261117a3e6fa42cfef96b052))
* **pol:** implement client configuration reads and updates ([#264](https://github.com/deploymenttheory/go-sdk-msteams/issues/264)) ([2af6cb1](https://github.com/deploymenttheory/go-sdk-msteams/commit/2af6cb11f0623e8475f87bf93150c5666d12d94e))
* **pol:** implement Cortana policy CRUD and grants ([#265](https://github.com/deploymenttheory/go-sdk-msteams/issues/265)) ([38dcbf7](https://github.com/deploymenttheory/go-sdk-msteams/commit/38dcbf75dc45d8289793fa7f461d12b41de0ac00))
* **pol:** implement messaging and migration configuration services ([e0ec021](https://github.com/deploymenttheory/go-sdk-msteams/commit/e0ec02154fb4baf063421267cac35f6fdfefc476))
* **pol:** implement messaging and migration configuration services ([#287](https://github.com/deploymenttheory/go-sdk-msteams/issues/287)) ([e0ec021](https://github.com/deploymenttheory/go-sdk-msteams/commit/e0ec02154fb4baf063421267cac35f6fdfefc476))
* **pol:** implement mobility and multi-tenant configuration services ([ad68c16](https://github.com/deploymenttheory/go-sdk-msteams/commit/ad68c1674fa7c83189a72cccc9816a6d07d5e140))
* **pol:** implement mobility and multi-tenant configuration services ([#288](https://github.com/deploymenttheory/go-sdk-msteams/issues/288)) ([ad68c16](https://github.com/deploymenttheory/go-sdk-msteams/commit/ad68c1674fa7c83189a72cccc9816a6d07d5e140))
* **pol:** implement native assignment migration operations ([#248](https://github.com/deploymenttheory/go-sdk-msteams/issues/248)) ([cb1cc1e](https://github.com/deploymenttheory/go-sdk-msteams/commit/cb1cc1e657489b2ed2adbe52efe403112aace3b6))
* **pol:** implement native meeting branding policies ([#249](https://github.com/deploymenttheory/go-sdk-msteams/issues/249)) ([25180f7](https://github.com/deploymenttheory/go-sdk-msteams/commit/25180f777e69a3c12a095c2c7acf5ce288df3442))
* **pol:** implement native online voicemail policies ([#250](https://github.com/deploymenttheory/go-sdk-msteams/issues/250)) ([06a6b3c](https://github.com/deploymenttheory/go-sdk-msteams/commit/06a6b3cfb1ba1cac58c22b8f7f6339648ba52197))
* **pol:** implement network roaming and notification policy services ([30bf50b](https://github.com/deploymenttheory/go-sdk-msteams/commit/30bf50b841eb1e57b5968d5e4472a8af2bfdfd06))
* **pol:** implement network roaming and notification policy services ([#289](https://github.com/deploymenttheory/go-sdk-msteams/issues/289)) ([30bf50b](https://github.com/deploymenttheory/go-sdk-msteams/commit/30bf50b841eb1e57b5968d5e4472a8af2bfdfd06))
* **pol:** implement personal attendant and recording rollout policies ([258156e](https://github.com/deploymenttheory/go-sdk-msteams/commit/258156e87fad82e120218aa7fc8842398185fa6b))
* **pol:** implement personal attendant and recording rollout policies ([#290](https://github.com/deploymenttheory/go-sdk-msteams/issues/290)) ([258156e](https://github.com/deploymenttheory/go-sdk-msteams/commit/258156e87fad82e120218aa7fc8842398185fa6b))
* **pol:** implement policy assignment services ([#252](https://github.com/deploymenttheory/go-sdk-msteams/issues/252)) ([65e8575](https://github.com/deploymenttheory/go-sdk-msteams/commit/65e857567b3b090d55e9766abee2f01c8b738d9b))
* **pol:** implement policy package services ([#253](https://github.com/deploymenttheory/go-sdk-msteams/issues/253)) ([c763c35](https://github.com/deploymenttheory/go-sdk-msteams/commit/c763c35b5c8117f132838d3549d7fe303b95a0a9))
* **pol:** implement privacy configuration service ([#254](https://github.com/deploymenttheory/go-sdk-msteams/issues/254)) ([b909e84](https://github.com/deploymenttheory/go-sdk-msteams/commit/b909e8433b37206aec87c74eac084062a6ebe802))
* **pol:** implement recording message CRUD and localization builders ([#255](https://github.com/deploymenttheory/go-sdk-msteams/issues/255)) ([e26657a](https://github.com/deploymenttheory/go-sdk-msteams/commit/e26657a68232de863acfb944cedfd55ccbaaba8d))
* **pol:** implement room video and shared calling policy services ([8e67def](https://github.com/deploymenttheory/go-sdk-msteams/commit/8e67def439d1796f23eed2b31a7041f10a22d293))
* **pol:** implement room video and shared calling policy services ([#291](https://github.com/deploymenttheory/go-sdk-msteams/issues/291)) ([8e67def](https://github.com/deploymenttheory/go-sdk-msteams/commit/8e67def439d1796f23eed2b31a7041f10a22d293))
* **pol:** implement Teams app permission policy CRUD and assignments ([#256](https://github.com/deploymenttheory/go-sdk-msteams/issues/256)) ([2ae9925](https://github.com/deploymenttheory/go-sdk-msteams/commit/2ae9925d3b04dba9f2cb7e1e4fe045e531fcc92a))
* **pol:** implement Teams app setup policy CRUD and assignments ([#257](https://github.com/deploymenttheory/go-sdk-msteams/issues/257)) ([8b65d6b](https://github.com/deploymenttheory/go-sdk-msteams/commit/8b65d6b1ce98a16e11cf1bbc257703cb8734a1ee))
* **pol:** implement Teams audio conferencing policies ([#259](https://github.com/deploymenttheory/go-sdk-msteams/issues/259)) ([f73e59e](https://github.com/deploymenttheory/go-sdk-msteams/commit/f73e59e797fffe87e86693395ca255f41612167d))
* **pol:** implement voicemail validation configuration ([#251](https://github.com/deploymenttheory/go-sdk-msteams/issues/251)) ([f6868d4](https://github.com/deploymenttheory/go-sdk-msteams/commit/f6868d42eda8bf0a935db3e35afc26dbceb9674e))


### Bug Fixes

* **acceptance:** replace captures with tenant response fixtures ([#273](https://github.com/deploymenttheory/go-sdk-msteams/issues/273)) ([1cd5ba7](https://github.com/deploymenttheory/go-sdk-msteams/commit/1cd5ba7cec2fbadce727272cf25262d87d7f9ffd))
* **acceptance:** verify PolicyRP access outcomes against PowerShell ([#274](https://github.com/deploymenttheory/go-sdk-msteams/issues/274)) ([edf0838](https://github.com/deploymenttheory/go-sdk-msteams/commit/edf083858f8be09794c10346cfc4ed1a5675973d))
* **ci:** report bounded acceptance failure reasons ([7a9fa43](https://github.com/deploymenttheory/go-sdk-msteams/commit/7a9fa4389ed479503eac8af89e7ce0eed69b68c2))
* **ci:** report checked-in acceptance assertion text ([dd51f11](https://github.com/deploymenttheory/go-sdk-msteams/commit/dd51f116aa1a9a7f02e5d36cef6f623e8eba5a51))
* **ci:** report checked-in acceptance assertion text ([4632273](https://github.com/deploymenttheory/go-sdk-msteams/commit/4632273b61a9255642818b1617bbb84961e9b6f0))
* **ci:** retain files oracle failure reason and stage ([84ecdac](https://github.com/deploymenttheory/go-sdk-msteams/commit/84ecdac71d4d2765ec26fb422130ca5b508df28d))
* **ci:** retain files oracle failure reason and stage ([6c69966](https://github.com/deploymenttheory/go-sdk-msteams/commit/6c69966b9e692760c1a4e21ccdf4f72e36e5c344))
* **ci:** retain queued tenant acceptance runs ([385fa91](https://github.com/deploymenttheory/go-sdk-msteams/commit/385fa91224574c30dfb206efdda9f3fed7db20a2))
* **ci:** serialize release-please branch updates ([#221](https://github.com/deploymenttheory/go-sdk-msteams/issues/221)) ([08ea119](https://github.com/deploymenttheory/go-sdk-msteams/commit/08ea11970f3f70cd6e0e6f353837082268e05f09))
* **sdk:** retain template errors and qualify owned template branding CRUD ([916f4d6](https://github.com/deploymenttheory/go-sdk-msteams/commit/916f4d6690fa2a509780bfa026b36efcdaad0089))
* **sdk:** retain template errors and qualify template and branding CRUD ([8db81f5](https://github.com/deploymenttheory/go-sdk-msteams/commit/8db81f5e2faedce061d27d21ec1ec65b0fd9afb7))
* **sdk:** retain template errors and qualify template and branding CRUD ([#284](https://github.com/deploymenttheory/go-sdk-msteams/issues/284)) ([8db81f5](https://github.com/deploymenttheory/go-sdk-msteams/commit/8db81f5e2faedce061d27d21ec1ec65b0fd9afb7))

## [Unreleased]

### Added

- Added xyz [@your_username](https://github.com/your_username)

### Fixed

- Fixed zyx [@your_username](https://github.com/your_username)

## [1.1.0] - 2021-06-23

### Added

- Added x [@your_username](https://github.com/your_username)

### Changed

- Changed y [@your_username](https://github.com/your_username)

## [1.0.0] - 2021-06-20

### Added

- Inititated y [@your_username](https://github.com/your_username)
- Inititated z [@your_username](https://github.com/your_username)
