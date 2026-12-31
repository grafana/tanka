# Changelog

For releases from v0.24.0 to v0.28.3, you can find the changelog in the GitHub releases: https://github.com/grafana/tanka/releases

## [0.41.0](https://github.com/grafana/tanka/compare/v0.40.2...v0.41.0) (2026-12-31)


### 🎉 Features

* add --inject-label flag to apply, diff, show and export ([#2095](https://github.com/grafana/tanka/issues/2095)) ([8594055](https://github.com/grafana/tanka/commit/859405559b788aa9b1ff1dacc790a104e31674a1))
* **helm:** support Helm v4 ([#2376](https://github.com/grafana/tanka/issues/2376)) ([225bb96](https://github.com/grafana/tanka/commit/225bb966720b3e3931b9ac6b3350dd339cc9508e))
* **prune:** warn that pruning is not limited to the environment's namespace ([#2369](https://github.com/grafana/tanka/issues/2369)) ([473490e](https://github.com/grafana/tanka/commit/473490e996a5d23d8e17ca915f2acda6e707f0d7)), closes [#1129](https://github.com/grafana/tanka/issues/1129)
* set ext vars and top level arguments from environment variables ([#2370](https://github.com/grafana/tanka/issues/2370)) ([a6b0188](https://github.com/grafana/tanka/commit/a6b0188a0e47fbe54c1b2186660b172b488fea9a)), closes [#1851](https://github.com/grafana/tanka/issues/1851)


### 🐛 Bug Fixes

* **deps:** update docs ([#2353](https://github.com/grafana/tanka/issues/2353)) ([c607e80](https://github.com/grafana/tanka/commit/c607e8070cd91946cacae8ce33eaff3ac3d58749))
* **deps:** update OpenTelemetry and Helm to fix CVEs ([#2388](https://github.com/grafana/tanka/issues/2388)) ([8357c3d](https://github.com/grafana/tanka/commit/8357c3d45c870a700bd3237f89e14e3769511c5f))
* **diff:** honor targets in prune previews ([#2385](https://github.com/grafana/tanka/issues/2385)) ([dbc8521](https://github.com/grafana/tanka/commit/dbc852124a2e76d40205a9382d9b6fc62f86feb8))
* **docs:** bump vite to 8.4.6 ([#2393](https://github.com/grafana/tanka/issues/2393)) ([87b0458](https://github.com/grafana/tanka/commit/87b0458eeef533987f4bb7dc3ad3507ab73345cd))
* **helm:** use the resolved chart path and nameFormat in the template cache key ([#2394](https://github.com/grafana/tanka/issues/2394)) ([4ea8a68](https://github.com/grafana/tanka/commit/4ea8a688a9e32dd37fff3759f992b1490fe820a1))
* **security/unknown/acceptance-tests:** update go toolchain directive to v1.27.5 [security] ([#2378](https://github.com/grafana/tanka/issues/2378)) ([b7d5ad7](https://github.com/grafana/tanka/commit/b7d5ad705e7c4655f5b165066c8238020416ee81))
* **security/unknown/acceptance-tests:** update module golang.org/x/net to v0.64.0 [security] ([#2380](https://github.com/grafana/tanka/issues/2380)) ([5e9fd8c](https://github.com/grafana/tanka/commit/5e9fd8c6f8c3e9534bfdaffa8572c32da729cd3a))
* **security/unknown/:** update module golang.org/x/net to v0.64.0 [security] ([#2379](https://github.com/grafana/tanka/issues/2379)) ([95eb9db](https://github.com/grafana/tanka/commit/95eb9dbac1b3d831326081098a2c52c5b99ad359))
* **tool:** don't match importers across directories that share a name prefix ([#2366](https://github.com/grafana/tanka/issues/2366)) ([b519a4e](https://github.com/grafana/tanka/commit/b519a4ee636a48a0f50060feab24241f3891865b)), closes [#2350](https://github.com/grafana/tanka/issues/2350)


### 📝 Documentation

* **export:** say that -l selects environments, not resources ([#2367](https://github.com/grafana/tanka/issues/2367)) ([b99f033](https://github.com/grafana/tanka/commit/b99f0337ae06fce1f66da2e90dd226a2f816789a)), closes [#1336](https://github.com/grafana/tanka/issues/1336)


### 🔧 Miscellaneous Chores

* **deps:** update actions/setup-go action to v7.1.0 ([#2374](https://github.com/grafana/tanka/issues/2374)) ([ff09a27](https://github.com/grafana/tanka/commit/ff09a27ba376d521c7ad6f3eeba93695b2183292))
* **deps:** update actions/setup-node action to v7.1.0 ([#2357](https://github.com/grafana/tanka/issues/2357)) ([d7b4f0e](https://github.com/grafana/tanka/commit/d7b4f0e9ae53bb27a2e5e29c1f521a944b5fea41))
* **deps:** update ca trust base images [security] (patch) ([#2371](https://github.com/grafana/tanka/issues/2371)) ([aef295d](https://github.com/grafana/tanka/commit/aef295d27c5bca349a605514ecaeaa541d947f52))
* **deps:** update dependency kubectl to v1.35.12 ([#2352](https://github.com/grafana/tanka/issues/2352)) ([3533688](https://github.com/grafana/tanka/commit/35336882084a963a827667a36f028e74f92f365f))
* **deps:** update golang docker tag to v1.27.5 [security] ([#2382](https://github.com/grafana/tanka/issues/2382)) ([ac2d200](https://github.com/grafana/tanka/commit/ac2d20073f92d9ba2d14aff2f475a7b23ec4c451))

## [0.40.2](https://github.com/grafana/tanka/compare/v0.40.1...v0.40.2) (2026-11-11)


### 🐛 Bug Fixes

* **security/unknown/acceptance-tests:** update go toolchain directive to v1.27.4 [security] ([#2358](https://github.com/grafana/tanka/issues/2358)) ([b6c9ea8](https://github.com/grafana/tanka/commit/b6c9ea880c2662f937883158b56223668a82ae83))


### 🔧 Miscellaneous Chores

* **deps:** update golang:1.27.3 docker digest to 2920bb1 [security] ([#2347](https://github.com/grafana/tanka/issues/2347)) ([18d2a59](https://github.com/grafana/tanka/commit/18d2a59ca6abcbef2d1102621d3ca0a57e95908b))
* **deps:** update golang:1.27.3 docker digest to c292963 [security] ([#2355](https://github.com/grafana/tanka/issues/2355)) ([c3931d8](https://github.com/grafana/tanka/commit/c3931d88ed5f4c62d8c583836afc9a041f2ab21e))

## [0.40.1](https://github.com/grafana/tanka/compare/v0.40.0...v0.40.1) (2026-10-29)


### 🐛 Bug Fixes

* **deps:** bump undici and zod in docs lockfile ([#2346](https://github.com/grafana/tanka/issues/2346)) ([b773056](https://github.com/grafana/tanka/commit/b773056c4eb674cfee9c8fc76ce0633e72eccb34))
* **security/unknown/acceptance-tests:** update module golang.org/x/net to v0.62.0 [security] ([#2342](https://github.com/grafana/tanka/issues/2342)) ([10cee06](https://github.com/grafana/tanka/commit/10cee06002ec6cb30c02952488537465a4500a58))
* **security/unknown/dagger:** update module golang.org/x/net to v0.62.0 [security] ([#2343](https://github.com/grafana/tanka/issues/2343)) ([6732c99](https://github.com/grafana/tanka/commit/6732c99a38cc1ee200bf41311e4276dc7a4effd8))
* **security/unknown/:** update module golang.org/x/net to v0.62.0 [security] ([#2341](https://github.com/grafana/tanka/issues/2341)) ([6d3dfa2](https://github.com/grafana/tanka/commit/6d3dfa2bddf791a77e899c5f4fc7c735de94fc1d))


### 🔧 Miscellaneous Chores

* **deps:** update ca trust base images [security] ([#2336](https://github.com/grafana/tanka/issues/2336)) ([52647b6](https://github.com/grafana/tanka/commit/52647b6cea10390eaa0b98b4dd722c7faeda4fd8))
* **deps:** update docs ([#2332](https://github.com/grafana/tanka/issues/2332)) ([63e2729](https://github.com/grafana/tanka/commit/63e2729fe73d1f24d2dae32ace0c6590bf00c183))

## [0.40.0](https://github.com/grafana/tanka/compare/v0.39.5...v0.40.0) (2026-10-26)


### 🎉 Features

* **prune:** skip owner-controlled and explicitly ignored resources ([#2225](https://github.com/grafana/tanka/issues/2225)) ([cf89310](https://github.com/grafana/tanka/commit/cf89310b4a4f924fd9dadbd12f0967f7679e01d8))


### 🐛 Bug Fixes

* **deps:** update module github.com/vektah/gqlparser/v2 to v2.5.63 ([#2306](https://github.com/grafana/tanka/issues/2306)) ([e53c44f](https://github.com/grafana/tanka/commit/e53c44f3f75d1f86e4464da777238256a4953702))
* **helm:** skip OCI repos in RepoUpdate to prevent helm repo update failure ([a3aa427](https://github.com/grafana/tanka/commit/a3aa427b8a31fae1dc0c4595d33cec787e8939da))
* **helm:** skip OCI repositories in RepoUpdate ([#2055](https://github.com/grafana/tanka/issues/2055)) ([a3aa427](https://github.com/grafana/tanka/commit/a3aa427b8a31fae1dc0c4595d33cec787e8939da))


### 🔧 Miscellaneous Chores

* **deps:** update actions/download-artifact action to v8.0.2 ([#2327](https://github.com/grafana/tanka/issues/2327)) ([f2a4232](https://github.com/grafana/tanka/commit/f2a4232d04d769764de54e9d4659151dffc43c6f))
* **deps:** update actions/upload-artifact action to v7.0.2 ([#2328](https://github.com/grafana/tanka/issues/2328)) ([481940a](https://github.com/grafana/tanka/commit/481940a1c4df18cfdb67098747cab51724c0f9b6))
* **deps:** update ca trust base images [security] ([58d5e8d](https://github.com/grafana/tanka/commit/58d5e8d57e4aeeb2963ca320ab59850427ba6e82))
* **deps:** update ca trust base images [security] (patch) ([#2330](https://github.com/grafana/tanka/issues/2330)) ([58d5e8d](https://github.com/grafana/tanka/commit/58d5e8d57e4aeeb2963ca320ab59850427ba6e82))
* **deps:** update dependency helm to v3.22.1 ([#2331](https://github.com/grafana/tanka/issues/2331)) ([c33cbe7](https://github.com/grafana/tanka/commit/c33cbe7573490465bed45ec0985cf870fc9ef037))
* **deps:** update google.golang.org/genproto/googleapis/api digest to ce908d2 ([#2284](https://github.com/grafana/tanka/issues/2284)) ([c1ce3ff](https://github.com/grafana/tanka/commit/c1ce3ff1762c697eb2eaa23124af5a911a47ca5b))
* **deps:** update grafana/shared-workflows/login-to-gar action to v1.0.4 ([#2333](https://github.com/grafana/tanka/issues/2333)) ([82a1072](https://github.com/grafana/tanka/commit/82a10726992fb4aa7b2466ed8bc8785ff20241d0))
* **deps:** update k8s.io/kube-openapi digest to ca3452a ([#2237](https://github.com/grafana/tanka/issues/2237)) ([0827063](https://github.com/grafana/tanka/commit/0827063125dc1d3835f760dd1406308442fa22c5))
* **deps:** update module github.com/fxamacker/cbor/v2 to v2.9.6 ([#2334](https://github.com/grafana/tanka/issues/2334)) ([89718f4](https://github.com/grafana/tanka/commit/89718f49bb680e250c014e50eb4837f4b3eed726))
* **deps:** update module github.com/shopspring/decimal to v1.6.0 ([#2311](https://github.com/grafana/tanka/issues/2311)) ([682b045](https://github.com/grafana/tanka/commit/682b045efedd2f56b07c0cdd575d27d4f84b4b94))

## [0.39.5](https://github.com/grafana/tanka/compare/v0.39.4...v0.39.5) (2026-10-21)


### 🐛 Bug Fixes

* **docker:** update Go and CA certs ([#2326](https://github.com/grafana/tanka/issues/2326)) ([dbe2ebe](https://github.com/grafana/tanka/commit/dbe2ebe60afc34d7b48f59ce857af549baad7136))
* **jsonnet:** don't read builtin tk import from disk when hashing for cache ([#2257](https://github.com/grafana/tanka/issues/2257)) ([a7d1329](https://github.com/grafana/tanka/commit/a7d13293d127f5e485bf92101216a45871dd798b)), closes [#2243](https://github.com/grafana/tanka/issues/2243)
* **security/unknown/acceptance-tests:** update go toolchain directive to v1.27.2 [security] ([#2313](https://github.com/grafana/tanka/issues/2313)) ([ba4603e](https://github.com/grafana/tanka/commit/ba4603e1fa19b93daaef682d9242a3b6b0ac2425))
* **security/unknown/acceptance-tests:** update go toolchain directive to v1.27.3 [security] ([#2324](https://github.com/grafana/tanka/issues/2324)) ([a15d1b5](https://github.com/grafana/tanka/commit/a15d1b5fb9a942d3c2a5566b3eeb8ca666698ae7))
* **security/unknown/acceptance-tests:** update module golang.org/x/net to v0.60.0 [security] ([#2316](https://github.com/grafana/tanka/issues/2316)) ([6a57486](https://github.com/grafana/tanka/commit/6a574867d08b5d78913d7d64b396d2ae7222c9bf))
* **security/unknown/dagger:** update module golang.org/x/net to v0.60.0 [security] ([#2317](https://github.com/grafana/tanka/issues/2317)) ([c8b950a](https://github.com/grafana/tanka/commit/c8b950a7b5a83ceefa4e27004964249f4ec86ecb))
* **security/unknown/:** update go toolchain directive to v1.27.2 [security] ([#2312](https://github.com/grafana/tanka/issues/2312)) ([9f8e458](https://github.com/grafana/tanka/commit/9f8e458697682344ede6f0e13dfe872e02c59aab))
* **security/unknown/:** update go toolchain directive to v1.27.3 [security] ([#2323](https://github.com/grafana/tanka/issues/2323)) ([256e557](https://github.com/grafana/tanka/commit/256e557ca46eb7d81b5eaf953be8019092d25f20))
* **security/unknown/:** update module golang.org/x/net to v0.60.0 [security] ([#2315](https://github.com/grafana/tanka/issues/2315)) ([e7eb175](https://github.com/grafana/tanka/commit/e7eb175fe44c5d2829aef4296f3e5fdf81bdf545))


### 🤖 Continuous Integration

* run tests on self-hosted runners ([#2325](https://github.com/grafana/tanka/issues/2325)) ([cc5cb96](https://github.com/grafana/tanka/commit/cc5cb96cdcfc4712e718b6f56413c5fd473ff336))


### 🔧 Miscellaneous Chores

* **deps:** lock file maintenance ([#2199](https://github.com/grafana/tanka/issues/2199)) ([20dc855](https://github.com/grafana/tanka/commit/20dc855d831d10285cc62b56866684f1eb2786d8))
* **deps:** update dependency kubectl to v1.35.9 ([#2322](https://github.com/grafana/tanka/issues/2322)) ([27be0eb](https://github.com/grafana/tanka/commit/27be0eb4b7029a7a522d86624d89c95a4f7f2541))
* **deps:** update dependency kustomize to v5.8.3 ([#2320](https://github.com/grafana/tanka/issues/2320)) ([424d41a](https://github.com/grafana/tanka/commit/424d41a97bf85d47fb1d4db0418eafc65972e744))
* **deps:** update dependency pnpm to v12.11.2 ([#2308](https://github.com/grafana/tanka/issues/2308)) ([750a1b8](https://github.com/grafana/tanka/commit/750a1b86c38341c56b1dfe2e52978b348341d058))
* **deps:** update golang docker tag to v1.27.2 ([#2321](https://github.com/grafana/tanka/issues/2321)) ([13f3986](https://github.com/grafana/tanka/commit/13f3986c242672494fa23a55b80283c086b736bb))
* **deps:** update golang:1.27.1 docker digest to 162be52 ([#2319](https://github.com/grafana/tanka/issues/2319)) ([16d3d88](https://github.com/grafana/tanka/commit/16d3d88540f4c02164595f3e5536c4a0d2573744))
* **renovate:** allow kubectl 1.35 ([#2310](https://github.com/grafana/tanka/issues/2310)) ([5b614d3](https://github.com/grafana/tanka/commit/5b614d3d8c66b052d8d48c7d90caffb323310d89))

## [0.39.4](https://github.com/grafana/tanka/compare/v0.39.3...v0.39.4) (2026-10-08)


### 🐛 Bug Fixes

* **deps:** bump undici to 8.11.2 in docs ([#2307](https://github.com/grafana/tanka/issues/2307)) ([bb73008](https://github.com/grafana/tanka/commit/bb7300895a654f8fd732b2f544852c0cc5725991))
* **deps:** update docs ([#2295](https://github.com/grafana/tanka/issues/2295)) ([df781d3](https://github.com/grafana/tanka/commit/df781d3fc322089ee3a81d66364290328a823af2))
* **deps:** update module github.com/vektah/gqlparser/v2 to v2.5.59 ([#2302](https://github.com/grafana/tanka/issues/2302)) ([3a7d6cd](https://github.com/grafana/tanka/commit/3a7d6cd89d4bfa7193b678813fa57a7b357fce63))
* **renovate:** use github-releases datasource for helm ([#2304](https://github.com/grafana/tanka/issues/2304)) ([1c06859](https://github.com/grafana/tanka/commit/1c06859f30216e62875f04ca3d7cf02b9672a1b1))


### 🔧 Miscellaneous Chores

* **deps:** update dependency helm to v3.22.0 ([#2305](https://github.com/grafana/tanka/issues/2305)) ([780889d](https://github.com/grafana/tanka/commit/780889da03cfff70a155e3ec3e3a700af193940a))
* **deps:** update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.31.0 ([#2303](https://github.com/grafana/tanka/issues/2303)) ([69af885](https://github.com/grafana/tanka/commit/69af8856ed8b7ee69d022917d8e45b8451812f16))
* **deps:** update module github.com/huandu/xstrings to v1.6.2 ([#2300](https://github.com/grafana/tanka/issues/2300)) ([8030417](https://github.com/grafana/tanka/commit/8030417ffc6e49a36eaa175e5185835e05bef574))

## [0.39.3](https://github.com/grafana/tanka/compare/v0.39.2...v0.39.3) (2026-10-05)


### 🐛 Bug Fixes

* **deps:** update kubernetes monorepo to v0.37.1 ([#2292](https://github.com/grafana/tanka/issues/2292)) ([02912f9](https://github.com/grafana/tanka/commit/02912f9a56f000084673cbfd575f1a02f64ec14a))
* **deps:** update module github.com/vektah/gqlparser/v2 to v2.5.58 ([#2293](https://github.com/grafana/tanka/issues/2293)) ([2c26dd9](https://github.com/grafana/tanka/commit/2c26dd93683956ccde26fed9264867bad8082973))
* **renovate:** stop Renovate bumping engine-pinned otel deps in dagger/go.mod ([#2277](https://github.com/grafana/tanka/issues/2277)) ([25e23f4](https://github.com/grafana/tanka/commit/25e23f4d1785b88030f0cfa69e109c486112d676))
* **security:** helm.template follows naming requirements for releases ([#2297](https://github.com/grafana/tanka/issues/2297)) ([6afa3ea](https://github.com/grafana/tanka/commit/6afa3eae7f2f47604f55ea070d600ae1ec2211aa))


### 🔧 Miscellaneous Chores

* **deps:** update alpine docker tag to v3.24.2 ([#2273](https://github.com/grafana/tanka/issues/2273)) ([e85f3ba](https://github.com/grafana/tanka/commit/e85f3bac437030caa845a8f1ad2427b5b58b7360))
* **deps:** update dependency @astrojs/starlight to v0.42.3 ([#2287](https://github.com/grafana/tanka/issues/2287)) ([9ccde40](https://github.com/grafana/tanka/commit/9ccde40f8ba33503ab240219ec55e8c2f2ab5c6c))
* **deps:** update dependency @types/node to v24.13.6 ([#2275](https://github.com/grafana/tanka/issues/2275)) ([91f596c](https://github.com/grafana/tanka/commit/91f596c58c528fde20add3ad099f757d488395b5))
* **deps:** update dependency astro to v7.3.4 ([#2288](https://github.com/grafana/tanka/issues/2288)) ([9834473](https://github.com/grafana/tanka/commit/9834473f71362e19946ccdfce20e4e48d0c9a023))
* **deps:** update dependency kubectl to v1.34.12 ([#2291](https://github.com/grafana/tanka/issues/2291)) ([20f706d](https://github.com/grafana/tanka/commit/20f706df4960bce013ede4d527d337437e174b32))
* **deps:** update dependency kustomize to v5.8.2 ([#2299](https://github.com/grafana/tanka/issues/2299)) ([fdd162c](https://github.com/grafana/tanka/commit/fdd162c4c6ec7be6f4a1e6e0c4133134822e6282))
* **deps:** update dependency pnpm to v12.5.1 ([#2272](https://github.com/grafana/tanka/issues/2272)) ([e531cc1](https://github.com/grafana/tanka/commit/e531cc1bd9a294f5abf8396f41f4d5e0c4723e65))
* **deps:** update dependency pnpm to v12.8.2 ([#2289](https://github.com/grafana/tanka/issues/2289)) ([9dc7b90](https://github.com/grafana/tanka/commit/9dc7b90a645604c7fa39a130ea04f17f23ff00c7))
* **deps:** update dependency prettier to v3.9.9 ([#2290](https://github.com/grafana/tanka/issues/2290)) ([bf2d1c3](https://github.com/grafana/tanka/commit/bf2d1c3539769c6cf3fd71869c55186ac583a2ac))
* **deps:** update docs ([#2294](https://github.com/grafana/tanka/issues/2294)) ([970c331](https://github.com/grafana/tanka/commit/970c3317be8b3a21eb6683546bc9010abb55199b))
* **deps:** update golang:1.27.1 docker digest to 3680233 ([#2280](https://github.com/grafana/tanka/issues/2280)) ([5520a18](https://github.com/grafana/tanka/commit/5520a183a5de534944332aff703dd528c8c89dea))
* **deps:** update golang:1.27.1 docker digest to e0174e5 ([#2298](https://github.com/grafana/tanka/issues/2298)) ([7f0a5be](https://github.com/grafana/tanka/commit/7f0a5be7bd1d859b4e0025d470b1f495ab04e20b))
* **deps:** update golang:1.27.1-alpine docker digest to 8a5910f ([#2269](https://github.com/grafana/tanka/issues/2269)) ([b4f0232](https://github.com/grafana/tanka/commit/b4f0232a69431b70cc24d090dd40083ae443e551))
* **deps:** update module github.com/huandu/xstrings to v1.6.1 ([#2282](https://github.com/grafana/tanka/issues/2282)) ([bde9226](https://github.com/grafana/tanka/commit/bde92269a387892a8915df8371d669cb85cc1541))
* **deps:** update pnpm to v11.27.1 ([#2283](https://github.com/grafana/tanka/issues/2283)) ([c868495](https://github.com/grafana/tanka/commit/c868495659df5648def1afc71e35e686c7b88081))

## [0.39.2](https://github.com/grafana/tanka/compare/v0.39.1...v0.39.2) (2026-09-21)


### 🐛 Bug Fixes

* **deps:** update dagger-otel ([#2064](https://github.com/grafana/tanka/issues/2064)) ([4530316](https://github.com/grafana/tanka/commit/4530316deea3a379da1698d7e83e1f7d65e06d1a))
* **deps:** update dagger-otel ([#2251](https://github.com/grafana/tanka/issues/2251)) ([1f29e61](https://github.com/grafana/tanka/commit/1f29e618a99d5d03e6dfce85fb180dc5ea9c3bad))
* **deps:** update kubernetes monorepo to v0.37.0 ([#2252](https://github.com/grafana/tanka/issues/2252)) ([d0a8899](https://github.com/grafana/tanka/commit/d0a8899bb402a8c13db1d66d872b52c38ec6397f))
* **deps:** update module github.com/99designs/gqlgen to v0.17.95 ([#2239](https://github.com/grafana/tanka/issues/2239)) ([28a6d6d](https://github.com/grafana/tanka/commit/28a6d6d4abd133547d8e16bc09dc7f4ee5de6acf))
* **deps:** update module github.com/vektah/gqlparser/v2 to v2.5.37 ([#2240](https://github.com/grafana/tanka/issues/2240)) ([62c97a1](https://github.com/grafana/tanka/commit/62c97a136a3aaf8628b65a6899ae31fa90dd2cd6))
* **deps:** update module google.golang.org/grpc to v1.84.0 ([#2268](https://github.com/grafana/tanka/issues/2268)) ([6b45ce5](https://github.com/grafana/tanka/commit/6b45ce5fd690cfaf1ad484c876c36e530e9e09c1))
* **deps:** update otel ([#2194](https://github.com/grafana/tanka/issues/2194)) ([85261a0](https://github.com/grafana/tanka/commit/85261a01dfb7da12d5b4a7baf4f420cd79f29fb5))
* **security/medium/dagger:** update dagger go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploggrpc [security] ([#2258](https://github.com/grafana/tanka/issues/2258)) ([0cb59dc](https://github.com/grafana/tanka/commit/0cb59dc3c5e1654efc5e6180e4fa0a35431414ac))


### 🔧 Miscellaneous Chores

* **deps:** update actions/deploy-pages action to v5.0.1 ([#2236](https://github.com/grafana/tanka/issues/2236)) ([b962b0e](https://github.com/grafana/tanka/commit/b962b0e5cac941bcb1e52e0bf16f0d493dfda300))
* **deps:** update dependency @astrojs/starlight to v0.42.1 ([#2263](https://github.com/grafana/tanka/issues/2263)) ([6c587d7](https://github.com/grafana/tanka/commit/6c587d73a5114082189a6d793f7e598d8d81fd96))
* **deps:** update dependency @astrojs/starlight to v0.42.2 ([#2271](https://github.com/grafana/tanka/issues/2271)) ([dec83b2](https://github.com/grafana/tanka/commit/dec83b221e41d4eb9067f95eda61796aa1909682))
* **deps:** update dependency @types/node to v24.13.5 ([#2265](https://github.com/grafana/tanka/issues/2265)) ([1ff4bb9](https://github.com/grafana/tanka/commit/1ff4bb9c69bba3a635d634c724842ce4ee5ce5dd))
* **deps:** update dependency pnpm to v11.26.0 ([#2228](https://github.com/grafana/tanka/issues/2228)) ([dae7eeb](https://github.com/grafana/tanka/commit/dae7eeba86726d33e79ba66888102912de7b3427))
* **deps:** update dependency pnpm to v11.27.0 ([#2241](https://github.com/grafana/tanka/issues/2241)) ([40064b2](https://github.com/grafana/tanka/commit/40064b201aeadc0d732fda49780a6793471cab50))
* **deps:** update dependency pnpm to v12 ([#2254](https://github.com/grafana/tanka/issues/2254)) ([40f6216](https://github.com/grafana/tanka/commit/40f6216287a8f18d347ce6fa70481175ae671259))
* **deps:** update dependency pnpm to v12.4.2 ([#2260](https://github.com/grafana/tanka/issues/2260)) ([860bda7](https://github.com/grafana/tanka/commit/860bda75c3f03328875bc458939c47a2dfc3e839))
* **deps:** update dependency prettier to v3.9.7 ([#2266](https://github.com/grafana/tanka/issues/2266)) ([864f64c](https://github.com/grafana/tanka/commit/864f64c9d92b2069a260cf2bda08b8530d64ada1))
* **deps:** update docker/build-push-action action to v7.4.0 ([#2261](https://github.com/grafana/tanka/issues/2261)) ([a98b172](https://github.com/grafana/tanka/commit/a98b17238184ff2bf1e47a9b6b2940cd9d2b3fa1))
* **deps:** update docker/setup-buildx-action action to v4.4.1 ([#2262](https://github.com/grafana/tanka/issues/2262)) ([6532559](https://github.com/grafana/tanka/commit/65325597c939a08bc3d671afda072fb48fa77123))
* **deps:** update docs ([#2267](https://github.com/grafana/tanka/issues/2267)) ([d72a79b](https://github.com/grafana/tanka/commit/d72a79be1e25f9a9f1bc9c871af1f43e7383e6f0))
* **deps:** update golang docker tag to v1.27.1 ([#2238](https://github.com/grafana/tanka/issues/2238)) ([27213d2](https://github.com/grafana/tanka/commit/27213d2dabd3b9af540522399690928b41d0bcbf))
* **deps:** update google.golang.org/genproto/googleapis/api digest to f61a6ca ([#2195](https://github.com/grafana/tanka/issues/2195)) ([7c2f2c0](https://github.com/grafana/tanka/commit/7c2f2c0718d2e5a7d4d986f2710e5ca317e226eb))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to f61a6ca ([#2230](https://github.com/grafana/tanka/issues/2230)) ([4d80b05](https://github.com/grafana/tanka/commit/4d80b05b953050fc89b0dce2ec397b90e190518c))
* **deps:** update module github.com/fxamacker/cbor/v2 to v2.9.4 ([#2259](https://github.com/grafana/tanka/issues/2259)) ([adfdce7](https://github.com/grafana/tanka/commit/adfdce7a3599e5e75947409d13e5d29012d873ed))
* **deps:** update module github.com/google/go-containerregistry to v0.22.1 ([#2242](https://github.com/grafana/tanka/issues/2242)) ([d5a17b8](https://github.com/grafana/tanka/commit/d5a17b823c802bb67c6507815c0ebf14a8b82645))
* **deps:** update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.30.0 ([#2219](https://github.com/grafana/tanka/issues/2219)) ([6d0f9d2](https://github.com/grafana/tanka/commit/6d0f9d276bf6d7e80266dd3905b2393506a7bf4f))
* **deps:** update module github.com/huandu/xstrings to v1.6.0 ([#2244](https://github.com/grafana/tanka/issues/2244)) ([9b24297](https://github.com/grafana/tanka/commit/9b24297c31fbc5a10cfd90d5bffd6a650dbfac55))
* **deps:** update module golang.org/x/crypto to v0.57.0 ([#2245](https://github.com/grafana/tanka/issues/2245)) ([971476d](https://github.com/grafana/tanka/commit/971476da8e79573b2a6960827d6d1783445ae3d4))
* **deps:** update module golang.org/x/net to v0.59.0 ([#2246](https://github.com/grafana/tanka/issues/2246)) ([52c4264](https://github.com/grafana/tanka/commit/52c4264848e8c00c4f711dc8633f91d28d3e505f))
* **deps:** update module golang.org/x/sys to v0.48.0 ([#2247](https://github.com/grafana/tanka/issues/2247)) ([9f8081a](https://github.com/grafana/tanka/commit/9f8081a1fba0eefecaddf733fd2101537619521b))
* **deps:** update pnpm to v11.27.0 ([#2249](https://github.com/grafana/tanka/issues/2249)) ([8b179dc](https://github.com/grafana/tanka/commit/8b179dc1824e3ea83b72fe4d341857d3d6795d36))
* **deps:** update pnpm/action-setup action to v6.1.0 ([#2250](https://github.com/grafana/tanka/issues/2250)) ([518cfb8](https://github.com/grafana/tanka/commit/518cfb8e7fa5249b1dbcb2e9d15552a2f365aaa5))
* **deps:** update sigs.k8s.io/json digest to 11ed52e ([#2234](https://github.com/grafana/tanka/issues/2234)) ([49ed5d8](https://github.com/grafana/tanka/commit/49ed5d854568a6e5e5e3935aa4dc3971614c6f63))

## [0.39.1](https://github.com/grafana/tanka/compare/v0.39.0...v0.39.1) (2026-09-14)


### 🐛 Bug Fixes

* **deps:** update docs ([#2226](https://github.com/grafana/tanka/issues/2226)) ([8c78fa5](https://github.com/grafana/tanka/commit/8c78fa54a1d2742d6bdfa9c1c8c1c0d4af16d0e6))
* **security/high/dagger:** update module google.golang.org/grpc to v1.83.2 [security] ([#2233](https://github.com/grafana/tanka/issues/2233)) ([c4a243d](https://github.com/grafana/tanka/commit/c4a243d4c41817d9d5478c32526d4d75070131ed))
* **security/high/:** update module google.golang.org/grpc to v1.83.2 [security] ([#2232](https://github.com/grafana/tanka/issues/2232)) ([a0b57b3](https://github.com/grafana/tanka/commit/a0b57b39de38d2a0335926a45a3abe03793a043f))
* **security/unknown/:** update module golang.org/x/crypto to v0.56.0 [security] ([#2231](https://github.com/grafana/tanka/issues/2231)) ([b8d321a](https://github.com/grafana/tanka/commit/b8d321a1bff991a98334f9e64c8772f07c467aa5))


### 🔧 Miscellaneous Chores

* **deps:** update dependency pnpm to v11.23.0 ([#2224](https://github.com/grafana/tanka/issues/2224)) ([b566241](https://github.com/grafana/tanka/commit/b5662410d958eccb5c37b2bcae0ae955af87c7d8))
* **deps:** update go toolchain directive to v1.27.1 ([#2205](https://github.com/grafana/tanka/issues/2205)) ([656b164](https://github.com/grafana/tanka/commit/656b16426961e1400c11443112d8deb4a3c2f31d))
* **deps:** update k8s.io/kube-openapi digest to be32def ([#2216](https://github.com/grafana/tanka/issues/2216)) ([cbcad63](https://github.com/grafana/tanka/commit/cbcad63c3152e471a07c4a06280b00cb876feedd))

## [0.39.0](https://github.com/grafana/tanka/compare/v0.38.0...v0.39.0) (2026-08-27)


### 🎉 Features

* **prune:** add --target flag support to tk prune ([#2032](https://github.com/grafana/tanka/issues/2032)) ([537bed0](https://github.com/grafana/tanka/commit/537bed0c4e8c3ce543c3257e8e30ac8704d6db5b))


### 🐛 Bug Fixes

* **deps:** update docs ([#2162](https://github.com/grafana/tanka/issues/2162)) ([c17a2ae](https://github.com/grafana/tanka/commit/c17a2ae2776f4ce954bf879f530862a6d0eeab46))
* **deps:** update kubernetes monorepo to v0.36.3 ([#2192](https://github.com/grafana/tanka/issues/2192)) ([6a82b9b](https://github.com/grafana/tanka/commit/6a82b9b4acf753d773acb3ef843149d43981e094))
* **deps:** update kubernetes monorepo to v0.36.4 ([#2215](https://github.com/grafana/tanka/issues/2215)) ([f3f9eaa](https://github.com/grafana/tanka/commit/f3f9eaae5734b3c2161ad917be76126728d07f25))
* **deps:** update module github.com/99designs/gqlgen to v0.17.94 ([#2169](https://github.com/grafana/tanka/issues/2169)) ([022e52c](https://github.com/grafana/tanka/commit/022e52c3251200d29bfc6a21d9fc60137170ae40))
* **deps:** update module github.com/stretchr/testify to v1.12.1 ([#2223](https://github.com/grafana/tanka/issues/2223)) ([3308772](https://github.com/grafana/tanka/commit/3308772a005e0a8e85f20cb98ac9ce6813e3410c))
* **deps:** update module google.golang.org/grpc to v1.82.1 ([#2180](https://github.com/grafana/tanka/issues/2180)) ([5a37e3b](https://github.com/grafana/tanka/commit/5a37e3b4f6edc01f62b3ded052e54a74252c55a8))
* **deps:** update module google.golang.org/grpc to v1.83.1 ([#2198](https://github.com/grafana/tanka/issues/2198)) ([8c6a955](https://github.com/grafana/tanka/commit/8c6a955c9a332fbddc7ef874871e88ec4c3c0f0d))
* **security/unknown/acceptance-tests:** update go toolchain directive to v1.26.6 [security] ([#2202](https://github.com/grafana/tanka/issues/2202)) ([856797d](https://github.com/grafana/tanka/commit/856797d014d9a92d8729ea06d93533222f0cbf53))
* **security/unknown/dagger:** update go toolchain directive to v1.26.6 [security] ([#2203](https://github.com/grafana/tanka/issues/2203)) ([f12005e](https://github.com/grafana/tanka/commit/f12005ef13e335c5d6e4e4bb20d4b4c6e3a570a4))
* **security/unknown/:** update go toolchain directive to v1.26.6 [security] ([#2201](https://github.com/grafana/tanka/issues/2201)) ([19f74d1](https://github.com/grafana/tanka/commit/19f74d1fcc9cc4da1c706a6501f33397895e0697))


### 🔧 Miscellaneous Chores

* **deps:** update actions/checkout action to v7.0.1 ([#2186](https://github.com/grafana/tanka/issues/2186)) ([6eba2db](https://github.com/grafana/tanka/commit/6eba2dbda9394e48cfb487f8e4bbca1749c56fd0))
* **deps:** update actions/setup-go action to v7 ([#2181](https://github.com/grafana/tanka/issues/2181)) ([628cd44](https://github.com/grafana/tanka/commit/628cd44c0e7d5a78b434d8376d5e714edee9bd10))
* **deps:** update actions/setup-node action to v7 ([#2175](https://github.com/grafana/tanka/issues/2175)) ([4effdf2](https://github.com/grafana/tanka/commit/4effdf2a674c89a8ed7d90c44255783a51c3ab4a))
* **deps:** update dependency astro to v7.2.3 ([#2211](https://github.com/grafana/tanka/issues/2211)) ([9cbf251](https://github.com/grafana/tanka/commit/9cbf25174556cdd5c1471ee2bd15463a5576fef2))
* **deps:** update dependency astro to v7.2.4 ([#2213](https://github.com/grafana/tanka/issues/2213)) ([ff9eca4](https://github.com/grafana/tanka/commit/ff9eca4e137c8183ec8dcf35477c80af772043b2))
* **deps:** update dependency kubectl to v1.34.10 ([#2190](https://github.com/grafana/tanka/issues/2190)) ([c3ba62a](https://github.com/grafana/tanka/commit/c3ba62aba2a545f18028a84f9e2d7e1da8cf7d57))
* **deps:** update dependency kubectl to v1.34.11 ([#2214](https://github.com/grafana/tanka/issues/2214)) ([6ca14ae](https://github.com/grafana/tanka/commit/6ca14aee6a76132d3efd0199e775ebfd91b5bc2e))
* **deps:** update dependency pnpm to v11.13.1 ([#2170](https://github.com/grafana/tanka/issues/2170)) ([714887a](https://github.com/grafana/tanka/commit/714887a76029f1614de0629d38b1271c1634dab6))
* **deps:** update dependency pnpm to v11.14.0 ([#2182](https://github.com/grafana/tanka/issues/2182)) ([9e9e7fb](https://github.com/grafana/tanka/commit/9e9e7fb2210786bbf5b25f03391bc7fa249a6030))
* **deps:** update dependency pnpm to v11.15.0 ([#2184](https://github.com/grafana/tanka/issues/2184)) ([3949d4e](https://github.com/grafana/tanka/commit/3949d4e7ce019ef0026954e08000edb3cc61271e))
* **deps:** update dependency pnpm to v11.15.1 ([#2185](https://github.com/grafana/tanka/issues/2185)) ([4651983](https://github.com/grafana/tanka/commit/465198357b1ffde6cbf56fcc716d4d81db6927ea))
* **deps:** update dependency pnpm to v11.17.0 ([#2193](https://github.com/grafana/tanka/issues/2193)) ([a62a753](https://github.com/grafana/tanka/commit/a62a75363a94c9047d6b130346521069c71b25f2))
* **deps:** update dependency pnpm to v11.21.0 ([#2197](https://github.com/grafana/tanka/issues/2197)) ([9559cd6](https://github.com/grafana/tanka/commit/9559cd6c2ff3cef5decfe6197480212720182c73))
* **deps:** update dependency pnpm to v11.22.0 ([#2212](https://github.com/grafana/tanka/issues/2212)) ([cd3f23f](https://github.com/grafana/tanka/commit/cd3f23f5577108d91d53868147762a0a942b0031))
* **deps:** update docker/setup-buildx-action action to v4.3.0 ([#2217](https://github.com/grafana/tanka/issues/2217)) ([1341436](https://github.com/grafana/tanka/commit/13414364e09560b56e78fec3a756528175a25d5a))
* **deps:** update docs ([#2196](https://github.com/grafana/tanka/issues/2196)) ([8679a1b](https://github.com/grafana/tanka/commit/8679a1b44731652b51cb38ceb9ec2cf37d6d1c25))
* **deps:** update docs ([#2204](https://github.com/grafana/tanka/issues/2204)) ([e6d5b99](https://github.com/grafana/tanka/commit/e6d5b999bfcf9cc6644492ca85cdc23d0b5d6619))
* **deps:** update golang docker tag to v1.26.6 ([#2206](https://github.com/grafana/tanka/issues/2206)) ([356847e](https://github.com/grafana/tanka/commit/356847ef91b9da890f767ae2a17fb30fe6f8ee70))
* **deps:** update golang docker tag to v1.27.0 ([#2218](https://github.com/grafana/tanka/issues/2218)) ([9444f36](https://github.com/grafana/tanka/commit/9444f368b2cd3a5dde0768f9c2e8cabf70a886be))
* **deps:** update golang:1.26.5 docker digest to 3aff665 ([#2172](https://github.com/grafana/tanka/issues/2172)) ([5f6e7fa](https://github.com/grafana/tanka/commit/5f6e7fa7ac108095c8df96a98f934b2ec5594574))
* **deps:** update google.golang.org/genproto/googleapis/api digest to e75dac1 ([#2176](https://github.com/grafana/tanka/issues/2176)) ([311bcbb](https://github.com/grafana/tanka/commit/311bcbbbea00b415f6185eb8656a83f08c92be1b))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 08b0e42 ([#2178](https://github.com/grafana/tanka/issues/2178)) ([5014eb1](https://github.com/grafana/tanka/commit/5014eb1a379cfe76103947084a0a5a04dfbf17cb))
* **deps:** update grafana/shared-workflows/lint-pr-title action to v1.2.4 ([#2189](https://github.com/grafana/tanka/issues/2189)) ([0a8c773](https://github.com/grafana/tanka/commit/0a8c7733b35f184ca59785eb78b15337a38e1dac))
* **deps:** update k8s.io/kube-openapi digest to d427ff9 ([#2188](https://github.com/grafana/tanka/issues/2188)) ([c72604a](https://github.com/grafana/tanka/commit/c72604a8ee99e97e584ce3f3161342fdc2cdad50))
* **deps:** update module github.com/fxamacker/cbor/v2 to v2.9.3 ([#2209](https://github.com/grafana/tanka/issues/2209)) ([218a5d1](https://github.com/grafana/tanka/commit/218a5d165599756a5357434666da45c2ae82383f))
* **deps:** update module github.com/go-logr/logr to v1.4.4 ([#2187](https://github.com/grafana/tanka/issues/2187)) ([7d5466f](https://github.com/grafana/tanka/commit/7d5466fc5025e1fbc6f676289d6f937c1a71299e))
* **deps:** update module github.com/google/go-containerregistry to v0.21.9 ([#2207](https://github.com/grafana/tanka/issues/2207)) ([8a80841](https://github.com/grafana/tanka/commit/8a80841fa9a2e6aeb7b89251407963fbf989b404))
* **deps:** update module github.com/mattn/go-isatty to v0.0.23 ([#2179](https://github.com/grafana/tanka/issues/2179)) ([c358906](https://github.com/grafana/tanka/commit/c358906838fd456ebdb90c7119b954044a56ea5e))
* **deps:** update module github.com/mattn/go-isatty to v0.0.24 ([#2191](https://github.com/grafana/tanka/issues/2191)) ([efe47ed](https://github.com/grafana/tanka/commit/efe47edcf4409a2cf69c0b280c1d9cefdd317e04))
* **deps:** update module golang.org/x/crypto to v0.55.0 ([#2220](https://github.com/grafana/tanka/issues/2220)) ([9edfcf4](https://github.com/grafana/tanka/commit/9edfcf4c87ebd7cd76bc29335b1b541983e56d14))
* **deps:** update module golang.org/x/net to v0.58.0 ([#2221](https://github.com/grafana/tanka/issues/2221)) ([6892bea](https://github.com/grafana/tanka/commit/6892bead785038face7f780d08cde159a0b23baf))
* **deps:** update pnpm/action-setup action to v6.0.10 ([#2210](https://github.com/grafana/tanka/issues/2210)) ([60cc2b9](https://github.com/grafana/tanka/commit/60cc2b9f699f9cde53b2069b526b7a0203471844))

## [0.38.0](https://github.com/grafana/tanka/compare/v0.37.5...v0.38.0) (2026-07-16)


### 🎉 Features

* prune: add support for --namespace flag ([#2140](https://github.com/grafana/tanka/issues/2140)) ([1fb809f](https://github.com/grafana/tanka/commit/1fb809f5ba6d5c0285f9d64e7d67c7944243c59b))


### 🐛 Bug Fixes

* **deps:** update docs ([#2078](https://github.com/grafana/tanka/issues/2078)) ([b4da99c](https://github.com/grafana/tanka/commit/b4da99c496038d178a42e69c49861be0eaafea1a))
* **deps:** update module github.com/vektah/gqlparser/v2 to v2.5.36 ([#2131](https://github.com/grafana/tanka/issues/2131)) ([ac887ed](https://github.com/grafana/tanka/commit/ac887edf9d9306a9d1e8c4de7ce1c8afb47884c4))
* **deps:** update module golang.org/x/sync to v0.22.0 ([#2149](https://github.com/grafana/tanka/issues/2149)) ([3bee02e](https://github.com/grafana/tanka/commit/3bee02e187649ae44272777b9babf789e47e3427))
* **deps:** update module golang.org/x/term to v0.45.0 ([#2163](https://github.com/grafana/tanka/issues/2163)) ([63406a8](https://github.com/grafana/tanka/commit/63406a80c76a9c57e655ebeaaa8021ea226936d4))
* **deps:** update module golang.org/x/text to v0.39.0 ([#2144](https://github.com/grafana/tanka/issues/2144)) ([a1a98e9](https://github.com/grafana/tanka/commit/a1a98e9583847860438f9b67c838da93908ea4e3))
* **deps:** update module golang.org/x/text to v0.40.0 ([#2164](https://github.com/grafana/tanka/issues/2164)) ([376ad7e](https://github.com/grafana/tanka/commit/376ad7eab01b6bd807531f8ff376c3b329a03cd7))
* **deps:** update module google.golang.org/grpc to v1.82.0 ([#2134](https://github.com/grafana/tanka/issues/2134)) ([3004d5f](https://github.com/grafana/tanka/commit/3004d5f6edf8a21cc540210a986c1b2df2027c96))
* **deps:** update otel to v1.44.0 ([#2088](https://github.com/grafana/tanka/issues/2088)) ([b04452f](https://github.com/grafana/tanka/commit/b04452f2c62b9942d323374b0eef8514463db8be))
* **security/unknown/acceptance-tests:** update go toolchain directive to v1.26.5 [security] ([#2151](https://github.com/grafana/tanka/issues/2151)) ([f5e5d6b](https://github.com/grafana/tanka/commit/f5e5d6bc1df33028d0b95d6802312880dee4d77b))
* **security/unknown/dagger:** update go toolchain directive to v1.26.5 [security] ([#2152](https://github.com/grafana/tanka/issues/2152)) ([3cfc4a9](https://github.com/grafana/tanka/commit/3cfc4a910825a123c327ed4e7258ae6545b0d5f6))
* **security/unknown/:** update go toolchain directive to v1.26.5 [security] ([#2150](https://github.com/grafana/tanka/issues/2150)) ([bbec77d](https://github.com/grafana/tanka/commit/bbec77dd3142f9420d63dcda4e6c1440c501ded0))


### 🤖 Continuous Integration

* sign and attest published Docker images ([#2154](https://github.com/grafana/tanka/issues/2154)) ([7a7e1a7](https://github.com/grafana/tanka/commit/7a7e1a7d2086c55355bef3b7a5819f965f24aa6d))
* signed-commits-info workflow ([#2119](https://github.com/grafana/tanka/issues/2119)) ([256783d](https://github.com/grafana/tanka/commit/256783d97b3b172a50708f65e18c4bd6aa2f9374))


### 🔧 Miscellaneous Chores

* **deps:** update actions/cache action to v6 ([#2128](https://github.com/grafana/tanka/issues/2128)) ([c8ba6b9](https://github.com/grafana/tanka/commit/c8ba6b93bb10c55ee185c05b2159524af71d278d))
* **deps:** update actions/checkout action to v7 ([#2129](https://github.com/grafana/tanka/issues/2129)) ([87b2e4f](https://github.com/grafana/tanka/commit/87b2e4f62331ad4c15de398a5d17c60caf175d9d))
* **deps:** update dependency pnpm to v11.10.0 ([#2146](https://github.com/grafana/tanka/issues/2146)) ([cdf24ce](https://github.com/grafana/tanka/commit/cdf24ce445b7685f12045af9b62c1ee12da118d6))
* **deps:** update dependency pnpm to v11.9.0 ([#2086](https://github.com/grafana/tanka/issues/2086)) ([dd2ea77](https://github.com/grafana/tanka/commit/dd2ea77dc82b9d1c38d644e9b0f7173469cf62d1))
* **deps:** update docker/build-push-action action to v7.3.0 ([#2138](https://github.com/grafana/tanka/issues/2138)) ([df3cec9](https://github.com/grafana/tanka/commit/df3cec9e94d140e22fb6b409cf0ba3f703b12315))
* **deps:** update docker/metadata-action action to v6.2.0 ([#2141](https://github.com/grafana/tanka/issues/2141)) ([bb850be](https://github.com/grafana/tanka/commit/bb850be317b3a83527799e5faed9331ed5abe2cf))
* **deps:** update docker/setup-buildx-action action to v4.2.0 ([#2142](https://github.com/grafana/tanka/issues/2142)) ([a25d142](https://github.com/grafana/tanka/commit/a25d1421322f3066b720e2b0d1af121b1ecf150e))
* **deps:** update golang docker tag to v1.26.5 ([#2167](https://github.com/grafana/tanka/issues/2167)) ([59bf1ee](https://github.com/grafana/tanka/commit/59bf1ee008a274658b7c241a6c0e45c4881f72cf))
* **deps:** update golang:1.26.5 docker digest to d52df9c ([#2168](https://github.com/grafana/tanka/issues/2168)) ([96313dc](https://github.com/grafana/tanka/commit/96313dc642339cc1a4b62811f7fc7bd764f70bae))
* **deps:** update google.golang.org/genproto/googleapis/api digest to 925bb5d ([#2136](https://github.com/grafana/tanka/issues/2136)) ([f80b3b1](https://github.com/grafana/tanka/commit/f80b3b11ea893ac427210c20a4432988a90aa340))
* **deps:** update google.golang.org/genproto/googleapis/api digest to f0a9213 ([#2155](https://github.com/grafana/tanka/issues/2155)) ([20075c4](https://github.com/grafana/tanka/commit/20075c4d79c6afd10cc3dcad3e290a9e0a79eeca))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to 925bb5d ([#2137](https://github.com/grafana/tanka/issues/2137)) ([8235ad9](https://github.com/grafana/tanka/commit/8235ad99269b5e2e8e143c1ff719319f8b961f6c))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to f0a9213 ([#2156](https://github.com/grafana/tanka/issues/2156)) ([9922f8b](https://github.com/grafana/tanka/commit/9922f8bd00ad4af2cfc240f39846888c726a49fc))
* **deps:** update k8s.io/kube-openapi digest to cdb1db5 ([#2157](https://github.com/grafana/tanka/issues/2157)) ([1962beb](https://github.com/grafana/tanka/commit/1962beb8f66b873b020a2ab8f4a6286300a04f35))
* **deps:** update k8s.io/utils digest to cf1189d ([#2159](https://github.com/grafana/tanka/issues/2159)) ([fcdbb0b](https://github.com/grafana/tanka/commit/fcdbb0b04532ad456ce485910ccfe00fcdd821e7))
* **deps:** update module github.com/spf13/cast to v1.10.0 ([#2123](https://github.com/grafana/tanka/issues/2123)) ([8dec185](https://github.com/grafana/tanka/commit/8dec18580b140419eb16478b9e8580e6c8ee105b))
* **deps:** update module golang.org/x/crypto to v0.54.0 ([#2166](https://github.com/grafana/tanka/issues/2166)) ([c2358d3](https://github.com/grafana/tanka/commit/c2358d337accd6543351445998be1798909ee1fb))
* **deps:** update module golang.org/x/net to v0.56.0 ([#2125](https://github.com/grafana/tanka/issues/2125)) ([d66312e](https://github.com/grafana/tanka/commit/d66312ee4c04cbca730b3eed19b760d7a3e1b5ad))
* **deps:** update module golang.org/x/net to v0.57.0 ([#2171](https://github.com/grafana/tanka/issues/2171)) ([bbe70fa](https://github.com/grafana/tanka/commit/bbe70faface92b7957c4ea18ab51c2057832281f))
* **deps:** update module golang.org/x/sys to v0.47.0 ([#2148](https://github.com/grafana/tanka/issues/2148)) ([1891ba6](https://github.com/grafana/tanka/commit/1891ba6849e036e3c235840287b44ae82945b33e))
* **deps:** update module google.golang.org/grpc to v1.81.1 ([#2126](https://github.com/grafana/tanka/issues/2126)) ([830f80f](https://github.com/grafana/tanka/commit/830f80fe984f737db244d00f4403f92f327a8caf))
* **deps:** update module sigs.k8s.io/structured-merge-diff/v6 to v6.4.0 ([#2127](https://github.com/grafana/tanka/issues/2127)) ([d098a4c](https://github.com/grafana/tanka/commit/d098a4c1d603cf404e03f18ae2bfb31731df31df))
* **deps:** update module sigs.k8s.io/structured-merge-diff/v6 to v6.4.1 ([#2158](https://github.com/grafana/tanka/issues/2158)) ([a7a7aaf](https://github.com/grafana/tanka/commit/a7a7aaffaf782f0ec566f0dfbc0888dea77b2b0f))
* **deps:** update module sigs.k8s.io/structured-merge-diff/v6 to v6.4.2 ([#2161](https://github.com/grafana/tanka/issues/2161)) ([5f7b80c](https://github.com/grafana/tanka/commit/5f7b80c727250f37289770f6eab4ddd73543cd43))
* **deps:** update pnpm to v11.10.0 ([#2147](https://github.com/grafana/tanka/issues/2147)) ([64e6fed](https://github.com/grafana/tanka/commit/64e6fed13c2f7d7fd4d67cdf805c193739e20e7a))
* **deps:** update pnpm to v11.9.0 ([#2143](https://github.com/grafana/tanka/issues/2143)) ([2b289dd](https://github.com/grafana/tanka/commit/2b289dd896848f211d3a4fd4a60a97df9c6b6333))

## [0.37.5](https://github.com/grafana/tanka/compare/v0.37.4...v0.37.5) (2026-07-02)


### 🐛 Bug Fixes

* **deps:** bump alpine Go stages to 1.26.4 ([#2104](https://github.com/grafana/tanka/issues/2104)) ([cf47ed8](https://github.com/grafana/tanka/commit/cf47ed83f0d9210f8dc101e4933c27b609ad7e19))
* **deps:** bump Go build image to 1.26.4 ([#2103](https://github.com/grafana/tanka/issues/2103)) ([172a119](https://github.com/grafana/tanka/commit/172a1193507263da91fdc3e93d791654fb1bcfc8))
* **deps:** update docs (major) ([#2117](https://github.com/grafana/tanka/issues/2117)) ([f93e665](https://github.com/grafana/tanka/commit/f93e665b2e3693ed3abb0f1824c7ddc3406469d1))
* **deps:** update module github.com/99designs/gqlgen to v0.17.93 ([#2113](https://github.com/grafana/tanka/issues/2113)) ([7a38e94](https://github.com/grafana/tanka/commit/7a38e945351463107a04c564e4784e718a8ad6b9))
* **deps:** update module github.com/vektah/gqlparser/v2 to v2.5.35 ([#2114](https://github.com/grafana/tanka/issues/2114)) ([d2cb572](https://github.com/grafana/tanka/commit/d2cb572bbcb516fe0a1624eb2bd7632cb17dbb4f))
* **deps:** update module golang.org/x/sync to v0.21.0 ([#2084](https://github.com/grafana/tanka/issues/2084)) ([dd2908b](https://github.com/grafana/tanka/commit/dd2908ba7ac4710948577c1ad60a7c391250e0f6))
* **deps:** update module golang.org/x/text to v0.38.0 ([#2087](https://github.com/grafana/tanka/issues/2087)) ([d2ba41f](https://github.com/grafana/tanka/commit/d2ba41f5f8be8cf7c9383f80b1e84ae10501027f))
* **kubernetes:** clarify missing kubeconfig errors ([#2094](https://github.com/grafana/tanka/issues/2094)) ([4f74d85](https://github.com/grafana/tanka/commit/4f74d85e18f13c3e8ddf2d6f241089bb473f3342))
* **security/high/.github/workflows:** update dependency pnpm to v11.8.0 [security] ([#2096](https://github.com/grafana/tanka/issues/2096)) ([511a078](https://github.com/grafana/tanka/commit/511a078dc246ab4ca5878c62ee1a36b883fae61b))
* **security/high/.github/workflows:** update security .github/workflows pnpm to v11.8.0 [security] ([511a078](https://github.com/grafana/tanka/commit/511a078dc246ab4ca5878c62ee1a36b883fae61b))


### 🤖 Continuous Integration

* do not cancel website builds ([#2110](https://github.com/grafana/tanka/issues/2110)) ([b4d200a](https://github.com/grafana/tanka/commit/b4d200aa47cd08edbe0898ebc8ff3868d327f43b))
* update publish-page workflow to publish as artifact ([#2108](https://github.com/grafana/tanka/issues/2108)) ([3a881ff](https://github.com/grafana/tanka/commit/3a881ff8ac7627eae39a9b0f7a0e82224fd03dc1))


### 🔧 Miscellaneous Chores

* **deps:** update actions/cache action to v5.1.0 ([#2118](https://github.com/grafana/tanka/issues/2118)) ([cd64374](https://github.com/grafana/tanka/commit/cd6437493d6653b52b2e0a31aec99b943ec10bad))
* **deps:** update actions/setup-go action to v6.5.0 ([#2120](https://github.com/grafana/tanka/issues/2120)) ([8b11e7b](https://github.com/grafana/tanka/commit/8b11e7b41767d6325a48fb2d85a8e373b60b8cf4))
* **deps:** update alpine docker tag to v3.24.1 ([#2091](https://github.com/grafana/tanka/issues/2091)) ([a1fa58b](https://github.com/grafana/tanka/commit/a1fa58b85c56af43ab3c0ba665b67ac57486c956))
* **deps:** update azure/setup-helm action to v5.0.1 ([#2102](https://github.com/grafana/tanka/issues/2102)) ([41fa485](https://github.com/grafana/tanka/commit/41fa4856db916a84b7448b1028887202330adca3))
* **deps:** update google.golang.org/genproto/googleapis/api digest to b703f56 ([#2099](https://github.com/grafana/tanka/issues/2099)) ([924b6b3](https://github.com/grafana/tanka/commit/924b6b3a33fd04225adb21a061c0d1b45a7415bb))
* **deps:** update google.golang.org/genproto/googleapis/rpc digest to b703f56 ([#2100](https://github.com/grafana/tanka/issues/2100)) ([2e5bd2e](https://github.com/grafana/tanka/commit/2e5bd2e71e5bd5ee6f9585e75440857fa02bf53f))
* **deps:** update k8s.io/kube-openapi digest to 8f3fa49 ([#2101](https://github.com/grafana/tanka/issues/2101)) ([1427450](https://github.com/grafana/tanka/commit/14274501003f5b95c87366caa269e0542a1a6c40))
* **deps:** update k8s.io/utils digest to be93311 ([#2092](https://github.com/grafana/tanka/issues/2092)) ([47f51e2](https://github.com/grafana/tanka/commit/47f51e2f405a28e5471d5606a1305c85e07c7e58))
* **deps:** update module dario.cat/mergo to v1.0.2 ([#2106](https://github.com/grafana/tanka/issues/2106)) ([ab36ad5](https://github.com/grafana/tanka/commit/ab36ad55afb729a1cf37043fe2ef9e4fb9eaedde))
* **deps:** update module github.com/fxamacker/cbor/v2 to v2.9.2 ([#2107](https://github.com/grafana/tanka/issues/2107)) ([a0924e9](https://github.com/grafana/tanka/commit/a0924e995856eb53aa392513d49e9098e535dd00))
* **deps:** update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.29.0 ([#2121](https://github.com/grafana/tanka/issues/2121)) ([07ecd43](https://github.com/grafana/tanka/commit/07ecd4377970392581ad1c425bbe61fa65aa43f2))
* **deps:** update module github.com/masterminds/semver/v3 to v3.5.0 ([#2122](https://github.com/grafana/tanka/issues/2122)) ([48c3bc2](https://github.com/grafana/tanka/commit/48c3bc256f4dcef2af44ddb30d81a0b7810fcbab))
* **deps:** update module github.com/mattn/go-colorable to v0.1.15 ([#2109](https://github.com/grafana/tanka/issues/2109)) ([badf3a2](https://github.com/grafana/tanka/commit/badf3a294bbf6fef9eb312da9fffb8f6640d82b2))
* **deps:** update module github.com/mattn/go-isatty to v0.0.22 ([#2111](https://github.com/grafana/tanka/issues/2111)) ([3a13067](https://github.com/grafana/tanka/commit/3a130676059184e86d95a35dc7463af0bbae25f9))
* **deps:** update module go.yaml.in/yaml/v2 to v2.4.4 ([#2112](https://github.com/grafana/tanka/issues/2112)) ([affba10](https://github.com/grafana/tanka/commit/affba10ccd93b7e60a48b213a8c140d3b1e512d0))
* **deps:** update module golang.org/x/crypto to v0.53.0 ([#2124](https://github.com/grafana/tanka/issues/2124)) ([3f3491c](https://github.com/grafana/tanka/commit/3f3491c173043debfc1c4497c37dacab2811724f))

## [0.37.4](https://github.com/grafana/tanka/compare/v0.37.3...v0.37.4) (2026-06-23)


### 🐛 Bug Fixes

* **deps:** update kubernetes monorepo to v0.36.2 ([#2053](https://github.com/grafana/tanka/issues/2053)) ([65d76b7](https://github.com/grafana/tanka/commit/65d76b7f0c0ed2113c92b09c21dbaa26199b70e3))
* **deps:** update module github.com/99designs/gqlgen to v0.17.91 ([#2079](https://github.com/grafana/tanka/issues/2079)) ([fdd24dc](https://github.com/grafana/tanka/commit/fdd24dca520edd6b567f8d490a3715c7e4a22f23))
* **deps:** update module golang.org/x/term to v0.44.0 ([#2085](https://github.com/grafana/tanka/issues/2085)) ([b62cca0](https://github.com/grafana/tanka/commit/b62cca0b875404792f3a01672a1f3e17c2992822))
* **deps:** update module google.golang.org/grpc to v1.81.1 ([#2054](https://github.com/grafana/tanka/issues/2054)) ([da8457d](https://github.com/grafana/tanka/commit/da8457d6209c779f6dc1ebd8c0c84819fe230888))


### 🤖 Continuous Integration

* **docker:** add workflow_dispatch trigger for manual image republish ([#2075](https://github.com/grafana/tanka/issues/2075)) ([01a951e](https://github.com/grafana/tanka/commit/01a951e29a7d4fe25dc4c6ece3df0a2d3bffd597))
* **docker:** publish via GAR + OIDC, mirror to Docker Hub ([#2043](https://github.com/grafana/tanka/issues/2043)) ([1e57d22](https://github.com/grafana/tanka/commit/1e57d2267f593daec5a2f848f1058d4948c613c2))


### 🔧 Miscellaneous Chores

* **deps:** update actions/checkout action to v6.0.3 ([#2070](https://github.com/grafana/tanka/issues/2070)) ([32f6547](https://github.com/grafana/tanka/commit/32f6547fb26d4e30a3eca8d68c483fae9461b88b))
* **deps:** update alpine docker tag to v3.24.0 ([#2080](https://github.com/grafana/tanka/issues/2080)) ([f883468](https://github.com/grafana/tanka/commit/f883468f6a6eef650fc0858e9dce59f337f6210b))
* **deps:** update dependency helm to v3.21.1 ([#2081](https://github.com/grafana/tanka/issues/2081)) ([f455627](https://github.com/grafana/tanka/commit/f455627eb63544b211ee1aa744967742b9b107a4))
* **deps:** update dependency kubectl to v1.34.9 ([#2050](https://github.com/grafana/tanka/issues/2050)) ([e1792a5](https://github.com/grafana/tanka/commit/e1792a5c8fbc5a779f7a7f001f4bcdd55286957e))
* **deps:** update dependency pnpm to v11.6.0 ([#2073](https://github.com/grafana/tanka/issues/2073)) ([3363781](https://github.com/grafana/tanka/commit/336378199db1e5b9a7d0f2b185f39641614c0d7c))
* **deps:** update docker/build-push-action action to v7.2.0 ([#2072](https://github.com/grafana/tanka/issues/2072)) ([f161cb5](https://github.com/grafana/tanka/commit/f161cb5a5b6e019999499feaf76aa43e9914cc56))
* **deps:** update docker/metadata-action action to v6.1.0 ([#2082](https://github.com/grafana/tanka/issues/2082)) ([20c98d2](https://github.com/grafana/tanka/commit/20c98d2bf90c73d8b528f83974e2c117680c1ced))
* **deps:** update docker/setup-buildx-action action to v4.1.0 ([#2083](https://github.com/grafana/tanka/issues/2083)) ([92c40e7](https://github.com/grafana/tanka/commit/92c40e7fece6bc1ea9919444b674abea3b59fb27))
* **deps:** update grafana/shared-workflows/lint-pr-title action to v1.2.3 ([#2076](https://github.com/grafana/tanka/issues/2076)) ([a505ad0](https://github.com/grafana/tanka/commit/a505ad0f3720d20f54c1e82536af3971ce47a587))
* **deps:** update grafana/shared-workflows/login-to-gar action to v1.0.3 ([#2077](https://github.com/grafana/tanka/issues/2077)) ([5a93247](https://github.com/grafana/tanka/commit/5a93247e11474b9a03863e863b0bab019b92b8ae))
* **deps:** update pnpm/action-setup action to v6.0.8 ([#2052](https://github.com/grafana/tanka/issues/2052)) ([81934cd](https://github.com/grafana/tanka/commit/81934cdaabb2301ec279b35a981f03d47430db0f))
* **deps:** update pnpm/action-setup action to v6.0.9 ([#2090](https://github.com/grafana/tanka/issues/2090)) ([ae1174a](https://github.com/grafana/tanka/commit/ae1174a8251a526e11633f061e5c61d150ae1d06))

## [0.37.3](https://github.com/grafana/tanka/compare/v0.37.2...v0.37.3) (2026-06-17)


### 🐛 Bug Fixes

* **deps:** update docs ([#2049](https://github.com/grafana/tanka/issues/2049)) ([7ec5354](https://github.com/grafana/tanka/commit/7ec5354347adaf4ee5fdc38ccc6a20623ea5a856))
* **deps:** update kubernetes monorepo to v0.36.0 ([#2006](https://github.com/grafana/tanka/issues/2006)) ([0ae7d1f](https://github.com/grafana/tanka/commit/0ae7d1f66eacabd6681feec9ef19e6c51f0dc0f0))
* **deps:** update module github.com/vektah/gqlparser/v2 to v2.5.34 ([#2071](https://github.com/grafana/tanka/issues/2071)) ([1cdd17a](https://github.com/grafana/tanka/commit/1cdd17a11d590d6067f1695e6b67d4f371061591))
* **security/unknown/acceptance-tests:** update go to v1.26.4 [security] ([#2058](https://github.com/grafana/tanka/issues/2058)) ([8b92306](https://github.com/grafana/tanka/commit/8b9230670e953cf5cf11a4082f1424a128d6819d))
* **security/unknown/acceptance-tests:** update golang.org/x/net to v0.55.0 [security] ([#2062](https://github.com/grafana/tanka/issues/2062)) ([eb08807](https://github.com/grafana/tanka/commit/eb088076a4931b132fca229177b3db464cece530))
* **security/unknown/acceptance-tests:** update security acceptance-tests go to v1.26.4 [security] ([8b92306](https://github.com/grafana/tanka/commit/8b9230670e953cf5cf11a4082f1424a128d6819d))
* **security/unknown/acceptance-tests:** update security acceptance-tests golang.org/x/net to v0.55.0 [security] ([eb08807](https://github.com/grafana/tanka/commit/eb088076a4931b132fca229177b3db464cece530))
* **security/unknown/dagger:** update security dagger go to v1.26.4 [security] ([#2059](https://github.com/grafana/tanka/issues/2059)) ([bfd68dc](https://github.com/grafana/tanka/commit/bfd68dc2328a51b5a607cb261ed2a53f27d47ac7))
* **security/unknown/dagger:** update security dagger golang.org/x/net to v0.55.0 [security] ([#2063](https://github.com/grafana/tanka/issues/2063)) ([01aa3db](https://github.com/grafana/tanka/commit/01aa3db53d8040da56c83aa142c50d9e6de0e6a3))
* **security/unknown/:** update security go to v1.26.4 [security] ([#2057](https://github.com/grafana/tanka/issues/2057)) ([197a71f](https://github.com/grafana/tanka/commit/197a71fbb3f9922aef7103cb856fcdfc1a58dc08))
* **security/unknown/:** update security golang.org/x/crypto to v0.52.0 [security] ([#2060](https://github.com/grafana/tanka/issues/2060)) ([ba35ab0](https://github.com/grafana/tanka/commit/ba35ab0937458ef2b5ba324cbf5a780f965d8d9d))
* **security/unknown/:** update security golang.org/x/net to v0.55.0 [security] ([#2061](https://github.com/grafana/tanka/issues/2061)) ([0b67718](https://github.com/grafana/tanka/commit/0b677187a6a6f85e4aa55eaa171c71b7a91c9d53))


### 🔧 Miscellaneous Chores

* **dagger:** regenerate go.mod/go.sum to fix drift ([#2044](https://github.com/grafana/tanka/issues/2044)) ([1a9f248](https://github.com/grafana/tanka/commit/1a9f248a481611303c7969c31928c18bace57438))
* **deps:** update dependency pnpm to v11.1.1 ([#2041](https://github.com/grafana/tanka/issues/2041)) ([5834c4b](https://github.com/grafana/tanka/commit/5834c4b17c933e17e042c0c870f9be7106852309))
* **deps:** update dependency pnpm to v11.5.2 ([#2068](https://github.com/grafana/tanka/issues/2068)) ([929c928](https://github.com/grafana/tanka/commit/929c9285ed44455d52bd0e3aac0a42bdcac707d2))
* **deps:** update docs ([#2042](https://github.com/grafana/tanka/issues/2042)) ([d9805d8](https://github.com/grafana/tanka/commit/d9805d814bcd18523def986bc164fb13f3a85faf))

## [0.37.2](https://github.com/grafana/tanka/compare/v0.37.1...v0.37.2) (2026-05-14)


### 🐛 Bug Fixes

* **deps:** update docs ([#2027](https://github.com/grafana/tanka/issues/2027)) ([d2bfcb1](https://github.com/grafana/tanka/commit/d2bfcb19ca4d991ce1faf4788699d7741459b408))
* **deps:** update module dagger.io/dagger to v0.20.8 ([#2028](https://github.com/grafana/tanka/issues/2028)) ([5c7eac1](https://github.com/grafana/tanka/commit/5c7eac1af6c2ea312febb2570a6d1f6855ef0e4a))
* **deps:** update module go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp to v1.43.0 [security] ([8b0998f](https://github.com/grafana/tanka/commit/8b0998f94d917c849c7d5fcbe0a552b96cf72285))
* **deps:** update module golang.org/x/term to v0.43.0 ([#2034](https://github.com/grafana/tanka/issues/2034)) ([e96d41a](https://github.com/grafana/tanka/commit/e96d41a91d8e5e4ee5dea3a0b9242bf858cf0bdf))
* **deps:** update module golang.org/x/text to v0.37.0 ([#2036](https://github.com/grafana/tanka/issues/2036)) ([dcf197d](https://github.com/grafana/tanka/commit/dcf197d89ef3b263b63c686dd0d8eaa4992a72be))
* **deps:** update module google.golang.org/grpc to v1.81.0 ([#2016](https://github.com/grafana/tanka/issues/2016)) ([2f0ef8f](https://github.com/grafana/tanka/commit/2f0ef8fdeaf406dbd3870499f8da69714ecd977f))
* **deps:** update module otlpmetrichttp to v1.43.0 [security] ([#1965](https://github.com/grafana/tanka/issues/1965)) ([8b0998f](https://github.com/grafana/tanka/commit/8b0998f94d917c849c7d5fcbe0a552b96cf72285))


### 🔧 Miscellaneous Chores

* **deps:** update dependency astro to v6.1.10 ([#2033](https://github.com/grafana/tanka/issues/2033)) ([e779cec](https://github.com/grafana/tanka/commit/e779cec2b7312d737c27573b8c59c4803f858c6e))
* **deps:** update dependency astro to v6.3.1 ([#2035](https://github.com/grafana/tanka/issues/2035)) ([9395cfb](https://github.com/grafana/tanka/commit/9395cfb8de2bca27d76f68b80fad1e63e5acb27f))
* **deps:** update dependency pnpm to v11 ([#2037](https://github.com/grafana/tanka/issues/2037)) ([cc7bc84](https://github.com/grafana/tanka/commit/cc7bc848e133421b56c523a132214b086848e060))
* **deps:** update grafana/shared-workflows/lint-pr-title action to v1.2.2 ([#2024](https://github.com/grafana/tanka/issues/2024)) ([a4a82d1](https://github.com/grafana/tanka/commit/a4a82d1ef6f17822a1484a6d109931094a2867c0))

## [0.37.1](https://github.com/grafana/tanka/compare/v0.37.0...v0.37.1) (2026-05-13)


### 🐛 Bug Fixes

* **deps:** update go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp to v1.43.0 ([#1966](https://github.com/grafana/tanka/issues/1966)) ([8f68ee5](https://github.com/grafana/tanka/commit/8f68ee5e0279004f108eaf5d7ca8243f3ee40ae5))
* **deps:** update module github.com/rs/zerolog to v1.35.1 ([#2002](https://github.com/grafana/tanka/issues/2002)) ([a392caf](https://github.com/grafana/tanka/commit/a392cafbabd5ce7e975fe35e7529632b50464fce))
* **deps:** update module go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp to v1.43.0 [security] ([8f68ee5](https://github.com/grafana/tanka/commit/8f68ee5e0279004f108eaf5d7ca8243f3ee40ae5))
* **deps:** update module go.opentelemetry.io/otel/sdk to v1.43.0 [security] ([#1967](https://github.com/grafana/tanka/issues/1967)) ([eaf0994](https://github.com/grafana/tanka/commit/eaf0994307b3c0be7b094babcbdd35d15b325418))
* **deps:** update module golang.org/x/term to v0.42.0 ([#1977](https://github.com/grafana/tanka/issues/1977)) ([8dad34a](https://github.com/grafana/tanka/commit/8dad34a7a1e4eaaa220d3587f89b02973d675735))
* **deps:** update module golang.org/x/text to v0.36.0 ([#1978](https://github.com/grafana/tanka/issues/1978)) ([e9cb899](https://github.com/grafana/tanka/commit/e9cb899151d999c37652b606a2e0db567e73cf2d))
* **deps:** update module k8s.io/api to v0.35.4 ([#1993](https://github.com/grafana/tanka/issues/1993)) ([d9ac4e4](https://github.com/grafana/tanka/commit/d9ac4e405ac97ef381ac77ad99270bfe1d45a231))
* **deps:** update module k8s.io/apimachinery to v0.35.4 ([#1990](https://github.com/grafana/tanka/issues/1990)) ([ebfc368](https://github.com/grafana/tanka/commit/ebfc368087f3bbd687798d04440691a102419708))
* **tanka:** normalise entrypoint path for jsonnet import on Windows ([#1989](https://github.com/grafana/tanka/issues/1989)) ([ba2cf3f](https://github.com/grafana/tanka/commit/ba2cf3f876cf4ef0ea0030af8ac92c91874e8543))
* **telemetry:** only activate tracing for trace-relevant OTEL env vars ([#1934](https://github.com/grafana/tanka/issues/1934)) ([9bebc39](https://github.com/grafana/tanka/commit/9bebc39c34b8402fbbe196aa274ae13894002159)), closes [#1933](https://github.com/grafana/tanka/issues/1933)


### 🔧 Miscellaneous Chores

* **dagger:** update dagger to 0.20.7 ([#1970](https://github.com/grafana/tanka/issues/1970)) ([eb5a505](https://github.com/grafana/tanka/commit/eb5a50541bed90467d3d3c727c5628e987fbe2c5))
* **deps:** update actions/cache action to v5.0.5 ([#1986](https://github.com/grafana/tanka/issues/1986)) ([b894c58](https://github.com/grafana/tanka/commit/b894c582e4d1625528d23a77c387573b45b20061))
* **deps:** update actions/setup-node action to v6.4.0 ([#2000](https://github.com/grafana/tanka/issues/2000)) ([b817b23](https://github.com/grafana/tanka/commit/b817b234b19ab09d81e93a985092a29506bd1b03))
* **deps:** update actions/upload-artifact action to v7.0.1 ([#1981](https://github.com/grafana/tanka/issues/1981)) ([2f389d2](https://github.com/grafana/tanka/commit/2f389d2453d1dbd1aee3ce553326a2092c4307db))
* **deps:** update alpine docker tag to v3.23.4 ([#1994](https://github.com/grafana/tanka/issues/1994)) ([a1bbe85](https://github.com/grafana/tanka/commit/a1bbe854f54689e8357ddac64031e76134a1d671))
* **deps:** update dependency astro to v6.1.10 [security] ([#2021](https://github.com/grafana/tanka/issues/2021)) ([9a37a99](https://github.com/grafana/tanka/commit/9a37a99eaab56d10b9c1caf7f92bc2816feafacc))
* **deps:** update dependency astro to v6.1.6 ([#1988](https://github.com/grafana/tanka/issues/1988)) ([e737b72](https://github.com/grafana/tanka/commit/e737b72cfb4ded2c279e5a26605834597b658de3))
* **deps:** update dependency astro to v6.1.8 ([#1996](https://github.com/grafana/tanka/issues/1996)) ([6ee4fca](https://github.com/grafana/tanka/commit/6ee4fcadb0002288e4ab75400e8e41c21ee51391))
* **deps:** update dependency kubectl to v1.34.7 ([#1992](https://github.com/grafana/tanka/issues/1992)) ([e66c6b7](https://github.com/grafana/tanka/commit/e66c6b7816e981155bec3abfa310cc6620168688))
* **deps:** update dependency pnpm to v10.33.2 ([#2005](https://github.com/grafana/tanka/issues/2005)) ([6265108](https://github.com/grafana/tanka/commit/6265108beed6791e90d381eef42e2afa1bd1ecce))
* **deps:** update dependency pnpm to v10.33.4 ([#2018](https://github.com/grafana/tanka/issues/2018)) ([36f5fe8](https://github.com/grafana/tanka/commit/36f5fe81eb35eef66c6fee36db1f9b94a474805d))
* **deps:** update docker/build-push-action action to v7.1.0 ([#1979](https://github.com/grafana/tanka/issues/1979)) ([fed1604](https://github.com/grafana/tanka/commit/fed16048ed1b94fc2552846d3eac739c9f13dc6a))
* **deps:** update docs ([#1975](https://github.com/grafana/tanka/issues/1975)) ([9c94209](https://github.com/grafana/tanka/commit/9c942090e0ae09abb01491749dad56ed158b6fbe))
* **deps:** update docs ([#1991](https://github.com/grafana/tanka/issues/1991)) ([39940ba](https://github.com/grafana/tanka/commit/39940ba8efdd5f29cab3221d81d504ddaab44e07))
* **deps:** update docs ([#2003](https://github.com/grafana/tanka/issues/2003)) ([aa26192](https://github.com/grafana/tanka/commit/aa26192fbfc59dd45767ec5afd7ba8d2c34e69ec))
* **deps:** update docs to v4.2.3 ([#2001](https://github.com/grafana/tanka/issues/2001)) ([c4b0c47](https://github.com/grafana/tanka/commit/c4b0c47397e8f0d8e147571450d68996bee8a6ae))
* **deps:** update go toolchain directive to v1.26.3 ([#2019](https://github.com/grafana/tanka/issues/2019)) ([4ac5eab](https://github.com/grafana/tanka/commit/4ac5eabfbefddd060d99bb0ba45792a27431e848))
* **deps:** update golang docker tag to v1.26.3 ([#2020](https://github.com/grafana/tanka/issues/2020)) ([88bca2e](https://github.com/grafana/tanka/commit/88bca2ee089a4c6f3be7e8a3ced189b569eac668))
* **deps:** update golang:1.26.2 docker digest to 1e598ea ([#1999](https://github.com/grafana/tanka/issues/1999)) ([6230dae](https://github.com/grafana/tanka/commit/6230daef2be694fd17e8796ba276dfc66bda3d4d))
* **deps:** update golang:1.26.2 docker digest to 46d487a ([#1997](https://github.com/grafana/tanka/issues/1997)) ([1308a58](https://github.com/grafana/tanka/commit/1308a58256239857d0b564611ec26f5f56201593))
* **deps:** update golang:1.26.2 docker digest to 5f3787b ([#1984](https://github.com/grafana/tanka/issues/1984)) ([168f2c3](https://github.com/grafana/tanka/commit/168f2c3fda50ffffc5db457c0619d3d646fbb4d4))
* **deps:** update golang:1.26.2 docker digest to b54cbf5 ([#2008](https://github.com/grafana/tanka/issues/2008)) ([35624b2](https://github.com/grafana/tanka/commit/35624b2a894103e1517cd3d24e5236e0d05c9133))
* **deps:** update golang:1.26.2 docker digest to f715906 ([#1998](https://github.com/grafana/tanka/issues/1998)) ([4e45f71](https://github.com/grafana/tanka/commit/4e45f71b3328aef766492b946276d67c15f0699b))
* **deps:** update golang:1.26.2 docker digest to fcdb3e4 ([#1976](https://github.com/grafana/tanka/issues/1976)) ([a3ec143](https://github.com/grafana/tanka/commit/a3ec143d06919916e318d27f5428d9984307406b))
* **deps:** update golang:1.26.2-alpine docker digest to 27f8293 ([#1985](https://github.com/grafana/tanka/issues/1985)) ([f4f1bae](https://github.com/grafana/tanka/commit/f4f1baeb865071bac92048b5cc605827c4d6bd3e))
* **deps:** update golang:1.26.2-alpine docker digest to f853308 ([#1987](https://github.com/grafana/tanka/issues/1987)) ([4ec6b74](https://github.com/grafana/tanka/commit/4ec6b74dbf5033ff4787d88b4e0626d6c30c55d6))
* **deps:** update googleapis/release-please-action action to v4.4.1 ([#1982](https://github.com/grafana/tanka/issues/1982)) ([b0d4551](https://github.com/grafana/tanka/commit/b0d4551984d2035ef6682cb2e84e1eb2f9fb122f))
* **deps:** update googleapis/release-please-action action to v5 ([#2007](https://github.com/grafana/tanka/issues/2007)) ([c16a244](https://github.com/grafana/tanka/commit/c16a2442962fcba7cc966dec6b9a20a388205238))
* **deps:** update module golang.org/x/net to v0.53.0 [security] ([#2017](https://github.com/grafana/tanka/issues/2017)) ([c9be87f](https://github.com/grafana/tanka/commit/c9be87f7a7597c9b85bd5dac7a8ce8923ad638e0))
* **deps:** update pnpm/action-setup action to v6 ([#1983](https://github.com/grafana/tanka/issues/1983)) ([55490fb](https://github.com/grafana/tanka/commit/55490fbebcb59cd9101239132b637cb97471c962))
* **deps:** update pnpm/action-setup action to v6.0.1 ([#1995](https://github.com/grafana/tanka/issues/1995)) ([7351fe3](https://github.com/grafana/tanka/commit/7351fe3a58340fb99c37b9635bcb3778933cebab))
* **deps:** update pnpm/action-setup action to v6.0.3 ([#2004](https://github.com/grafana/tanka/issues/2004)) ([1ab8c76](https://github.com/grafana/tanka/commit/1ab8c76b1690bff02511a7a785988c523c1b6916))
* **deps:** update pnpm/action-setup action to v6.0.4 ([#2012](https://github.com/grafana/tanka/issues/2012)) ([e683f8c](https://github.com/grafana/tanka/commit/e683f8c5bf0bb01425361435b86d83cb78f78c6f))
* **deps:** update pnpm/action-setup action to v6.0.5 ([#2015](https://github.com/grafana/tanka/issues/2015)) ([60b96aa](https://github.com/grafana/tanka/commit/60b96aa9e5f52903976aaec9263f28adc4cb0632))

## [0.37.0](https://github.com/grafana/tanka/compare/v0.36.4...v0.37.0) (2026-04-09)


### 🐛 Bug Fixes

* **deps:** update module github.com/google/go-jsonnet to v0.22.0 ([#1947](https://github.com/grafana/tanka/issues/1947)) ([4eceff3](https://github.com/grafana/tanka/commit/4eceff3274979a4fbf75d023b266bf6864a0d021))
* **deps:** update module google.golang.org/grpc to v1.80.0 ([#1956](https://github.com/grafana/tanka/issues/1956)) ([a78cc85](https://github.com/grafana/tanka/commit/a78cc8555806b7ee0dae2eb0f708b5d07bf6de2a))
* **deps:** update otel to v1.43.0 ([#1972](https://github.com/grafana/tanka/issues/1972)) ([ed49852](https://github.com/grafana/tanka/commit/ed498522f3eaa8dc0e0dadc6ec6335334099751f))


### 🔧 Miscellaneous Chores

* bump to 0.37.0 ([#1963](https://github.com/grafana/tanka/issues/1963)) ([318d064](https://github.com/grafana/tanka/commit/318d0645df3b432653aa5a15a0ac7a158bb9c26c))
* bump to 0.37.0 ([#1964](https://github.com/grafana/tanka/issues/1964)) ([d16a719](https://github.com/grafana/tanka/commit/d16a719bd21b5cef053c0df48621024e01f439f3))
* **deps:** lock file maintenance ([#1941](https://github.com/grafana/tanka/issues/1941)) ([7ac7d1e](https://github.com/grafana/tanka/commit/7ac7d1ea07bab54379ba51d68409fba034340960))
* **deps:** update dependency @types/node to v24.12.1 ([#1958](https://github.com/grafana/tanka/issues/1958)) ([26b98f8](https://github.com/grafana/tanka/commit/26b98f8e9901acdf6ffe9978c98b35592a1c953a))
* **deps:** update dependency @types/node to v24.12.2 ([#1959](https://github.com/grafana/tanka/issues/1959)) ([a124e60](https://github.com/grafana/tanka/commit/a124e60b08b8ec59f4c115e10b2403434e588f0f))
* **deps:** update dependency astro to v6.1.2 ([#1953](https://github.com/grafana/tanka/issues/1953)) ([257499e](https://github.com/grafana/tanka/commit/257499e4be50fbd350bebef0fdaa84274fa523c9))
* **deps:** update dependency astro to v6.1.3 ([#1957](https://github.com/grafana/tanka/issues/1957)) ([a8147d8](https://github.com/grafana/tanka/commit/a8147d8834bb39e72c35072615c43f8e5cfdb9cd))
* **deps:** update dependency kubectl to v1.34.6 ([#1954](https://github.com/grafana/tanka/issues/1954)) ([f20dbad](https://github.com/grafana/tanka/commit/f20dbad3af68dc8c33c7ea24a3f0c263893ec5e0))
* **deps:** update dependency kustomize to v5.8.1 ([#1955](https://github.com/grafana/tanka/issues/1955)) ([ab94aae](https://github.com/grafana/tanka/commit/ab94aae131424b7b36d89196fad1908beeeede5a))
* **deps:** update golang:1.26.1 docker digest to 42ebbf7 ([#1960](https://github.com/grafana/tanka/issues/1960)) ([571535f](https://github.com/grafana/tanka/commit/571535fc443c227608b6d37ffee6e99910e97b86))
* **deps:** update golang:1.26.1 docker digest to 5e69504 ([#1961](https://github.com/grafana/tanka/issues/1961)) ([a0cb761](https://github.com/grafana/tanka/commit/a0cb7610f19a4ec6b2455d8d5ef22a3ec7e90d0b))
* **deps:** update golang:1.26.1 docker digest to cd78d88 ([#1962](https://github.com/grafana/tanka/issues/1962)) ([f495788](https://github.com/grafana/tanka/commit/f4957889ee881932295467a0aabf86f084d4a063))
* fix renovate datasources ([#1951](https://github.com/grafana/tanka/issues/1951)) ([5838247](https://github.com/grafana/tanka/commit/5838247579028e66cd080ffaa95a8797c2611b74))
* group otel renovate updates ([#1969](https://github.com/grafana/tanka/issues/1969)) ([856cb79](https://github.com/grafana/tanka/commit/856cb7929ba9e55ced57d989e971280e7f67688d))
* update otel dependencies ([#1973](https://github.com/grafana/tanka/issues/1973)) ([a586273](https://github.com/grafana/tanka/commit/a586273a9b89c10b0dbeef1750e0740aa929fc22))
* update to Go 1.26.2 ([#1974](https://github.com/grafana/tanka/issues/1974)) ([1323162](https://github.com/grafana/tanka/commit/13231624d7239ecf6e73a6e75df23149cf029bee))

## [0.36.4](https://github.com/grafana/tanka/compare/v0.36.3...v0.36.4) (2026-03-31)


### 🐛 Bug Fixes

* add OCI login instructions to helm.mdx ([#1853](https://github.com/grafana/tanka/issues/1853)) ([f3e53f9](https://github.com/grafana/tanka/commit/f3e53f9d0e36430c073c1e336b4055d65d0c8c76))
* **deps:** update dependency typescript to v6 ([#1943](https://github.com/grafana/tanka/issues/1943)) ([9e20f91](https://github.com/grafana/tanka/commit/9e20f91893b95836cf5b90e533e3cec8ac79efae))
* **deps:** update docs ([#1922](https://github.com/grafana/tanka/issues/1922)) ([bf267d6](https://github.com/grafana/tanka/commit/bf267d6f2bee015ebf5c1464592664ce71dcbc37))
* **deps:** update docs (major) ([#1923](https://github.com/grafana/tanka/issues/1923)) ([23a357a](https://github.com/grafana/tanka/commit/23a357a9d7b19370d2f530cf67c196f2f779a0e7))
* **deps:** update k8s.io/utils digest to b8788ab ([#1826](https://github.com/grafana/tanka/issues/1826)) ([6e71650](https://github.com/grafana/tanka/commit/6e71650ea0dc5ef56e1f4a7be29773d61ec55e1d))
* **deps:** update kubernetes monorepo to v0.35.3 ([#1935](https://github.com/grafana/tanka/issues/1935)) ([f00441c](https://github.com/grafana/tanka/commit/f00441c6c68af48ba7a4f030f1254c4ac86135a6))
* **deps:** update kubernetes packages ([#1815](https://github.com/grafana/tanka/issues/1815)) ([dcea0be](https://github.com/grafana/tanka/commit/dcea0bee2e334d1280fce90042f342c3dd9a292d))
* **deps:** update kubernetes packages to v0.35.2 ([#1878](https://github.com/grafana/tanka/issues/1878)) ([bc21c55](https://github.com/grafana/tanka/commit/bc21c554af8a6b7eb9f26d8076a83f176a17a95b))
* **deps:** update module github.com/99designs/gqlgen to v0.17.86 ([#1811](https://github.com/grafana/tanka/issues/1811)) ([fd13ef1](https://github.com/grafana/tanka/commit/fd13ef156c17584fc4e18c59d8dec9e51c4aea30))
* **deps:** update module github.com/99designs/gqlgen to v0.17.87 ([#1890](https://github.com/grafana/tanka/issues/1890)) ([195b262](https://github.com/grafana/tanka/commit/195b262d898f5257a7afc66771f8cb5c667cc353))
* **deps:** update module github.com/99designs/gqlgen to v0.17.88 ([#1916](https://github.com/grafana/tanka/issues/1916)) ([c3cfef6](https://github.com/grafana/tanka/commit/c3cfef61b8d1990726efadb701d7ecd46f6131c1))
* **deps:** update module github.com/99designs/gqlgen to v0.17.89 ([#1948](https://github.com/grafana/tanka/issues/1948)) ([f1f627d](https://github.com/grafana/tanka/commit/f1f627d13ea8eaf339c4dc3f7312074ab229002c))
* **deps:** update module github.com/fatih/color to v1.19.0 ([#1942](https://github.com/grafana/tanka/issues/1942)) ([23cf22b](https://github.com/grafana/tanka/commit/23cf22b1ee9835ed457d5d96cc714ab8f8841059))
* **deps:** update module github.com/rs/zerolog to v1.35.0 ([#1950](https://github.com/grafana/tanka/issues/1950)) ([0a6cfcc](https://github.com/grafana/tanka/commit/0a6cfcca1952b7bf96079697552b02c0c224fcf7))
* **deps:** update module go.opentelemetry.io/otel/sdk to v1.40.0 [security] ([#1886](https://github.com/grafana/tanka/issues/1886)) ([2d78b1c](https://github.com/grafana/tanka/commit/2d78b1ce8b37ddde0304bc8f6d2d431c4637d67b))
* **deps:** update module go.opentelemetry.io/proto/otlp to v1.10.0 ([#1917](https://github.com/grafana/tanka/issues/1917)) ([72500a4](https://github.com/grafana/tanka/commit/72500a4acab5653d8b4559c9581404361a8b1033))
* **deps:** update module golang.org/x/sync to v0.20.0 ([#1907](https://github.com/grafana/tanka/issues/1907)) ([2e8e016](https://github.com/grafana/tanka/commit/2e8e016d8b5c2bfad3e0cd3ce9607a4eff16fbab))
* **deps:** update module golang.org/x/term to v0.40.0 ([#1873](https://github.com/grafana/tanka/issues/1873)) ([373bc16](https://github.com/grafana/tanka/commit/373bc16e2edfded02dd48bf65a7f2292c0aa9e85))
* **deps:** update module golang.org/x/term to v0.41.0 ([#1920](https://github.com/grafana/tanka/issues/1920)) ([e51a2d8](https://github.com/grafana/tanka/commit/e51a2d84f7ccbcb552101c484077cdbacd1b8741))
* **deps:** update module golang.org/x/text to v0.34.0 ([#1874](https://github.com/grafana/tanka/issues/1874)) ([85e2da1](https://github.com/grafana/tanka/commit/85e2da12abe8d1deaa9a9f538124cb1dc7de6678))
* **deps:** update module golang.org/x/text to v0.35.0 ([#1921](https://github.com/grafana/tanka/issues/1921)) ([7d5c8e1](https://github.com/grafana/tanka/commit/7d5c8e1a2c10f8b2ba3aa557d6f34c522f543032))
* **deps:** update module google.golang.org/grpc to v1.78.0 ([#1822](https://github.com/grafana/tanka/issues/1822)) ([4a48d1d](https://github.com/grafana/tanka/commit/4a48d1db2ddb92404108e7850d8654965f75dc3a))
* **deps:** update module google.golang.org/grpc to v1.79.1 ([#1879](https://github.com/grafana/tanka/issues/1879)) ([659ab1e](https://github.com/grafana/tanka/commit/659ab1ec7dc70f0d522175d812aa3d16ab014e29))
* **deps:** update module google.golang.org/grpc to v1.79.2 ([#1911](https://github.com/grafana/tanka/issues/1911)) ([6b8f15b](https://github.com/grafana/tanka/commit/6b8f15bb93fc58d1b476abb17f42edac9c4f9964))
* **deps:** update module google.golang.org/grpc to v1.79.3 [security] ([#1932](https://github.com/grafana/tanka/issues/1932)) ([6692e0d](https://github.com/grafana/tanka/commit/6692e0dab35f40a0cf148533845dca1a2db41a41))
* **docs:** added comma in config example ([#1860](https://github.com/grafana/tanka/issues/1860)) ([34c57e6](https://github.com/grafana/tanka/commit/34c57e6cd8cfc11bef854c0357c2fd3ebe081376))
* pin k8s-libsonnet commit ref used in tk init ([#1871](https://github.com/grafana/tanka/issues/1871)) ([3269782](https://github.com/grafana/tanka/commit/3269782487c31bce2913ebbd67da090a140d7fd6))


### 🔧 Miscellaneous Chores

* **deps:** lock file maintenance ([#1926](https://github.com/grafana/tanka/issues/1926)) ([147cf36](https://github.com/grafana/tanka/commit/147cf36325af2ddecd11020b801eface84689a7b))
* **deps:** update actions/cache action to v5.0.2 ([#1841](https://github.com/grafana/tanka/issues/1841)) ([de877ac](https://github.com/grafana/tanka/commit/de877ac6e090794d00d96b5f2cffe611f9614f0e))
* **deps:** update actions/cache action to v5.0.3 ([#1855](https://github.com/grafana/tanka/issues/1855)) ([3bb200e](https://github.com/grafana/tanka/commit/3bb200ea57675a5a88e49dba8021e5823bf9c431))
* **deps:** update actions/cache action to v5.0.4 ([#1939](https://github.com/grafana/tanka/issues/1939)) ([1017574](https://github.com/grafana/tanka/commit/1017574770f65feaa3a59e9a098f6f3b0dca25c1))
* **deps:** update actions/checkout action to v6.0.2 ([#1845](https://github.com/grafana/tanka/issues/1845)) ([e4b913b](https://github.com/grafana/tanka/commit/e4b913b59df0d593798ab0fc063f6f539acaa368))
* **deps:** update actions/setup-go action to v6.2.0 ([#1834](https://github.com/grafana/tanka/issues/1834)) ([075d075](https://github.com/grafana/tanka/commit/075d075297fd430875d85edb3877977b023f4927))
* **deps:** update actions/setup-go action to v6.3.0 ([#1899](https://github.com/grafana/tanka/issues/1899)) ([03a4356](https://github.com/grafana/tanka/commit/03a435643576eb98c3ffff835fffe221bf0e5bb0))
* **deps:** update actions/setup-go action to v6.4.0 ([#1949](https://github.com/grafana/tanka/issues/1949)) ([4beec7f](https://github.com/grafana/tanka/commit/4beec7fdf976b1a5dc52c5e1da40cce987cf67ca))
* **deps:** update actions/setup-node action to v6.2.0 ([#1837](https://github.com/grafana/tanka/issues/1837)) ([89ded4d](https://github.com/grafana/tanka/commit/89ded4d9a6f284f2a8f7201705d23cd7ba37ab7e))
* **deps:** update actions/setup-node action to v6.3.0 ([#1903](https://github.com/grafana/tanka/issues/1903)) ([fcf52bd](https://github.com/grafana/tanka/commit/fcf52bdfc175f32363fb9b71b4d03fa44f455424))
* **deps:** update alpine:3.23 docker digest to 2510918 ([#1847](https://github.com/grafana/tanka/issues/1847)) ([179223c](https://github.com/grafana/tanka/commit/179223c1dbb6eb10c083992072fd54b126a09817))
* **deps:** update azure/setup-helm action to v5 ([#1944](https://github.com/grafana/tanka/issues/1944)) ([3f8709e](https://github.com/grafana/tanka/commit/3f8709e7eac2c36ebfb86e3869ee5bf4f7dd443b))
* **deps:** update dagger/dagger-for-github action to v8.3.0 ([#1883](https://github.com/grafana/tanka/issues/1883)) ([c01d977](https://github.com/grafana/tanka/commit/c01d9779df291480244ea65f3d6b68d47d6ff057))
* **deps:** update dagger/dagger-for-github action to v8.4.0 ([#1904](https://github.com/grafana/tanka/issues/1904)) ([ae5ef22](https://github.com/grafana/tanka/commit/ae5ef22211e60c18a53874fb781b5f6cc9199632))
* **deps:** update dagger/dagger-for-github action to v8.4.1 ([#1937](https://github.com/grafana/tanka/issues/1937)) ([878298d](https://github.com/grafana/tanka/commit/878298db6e8fa1d2a085e9a3a806dafc9ac6b789))
* **deps:** update dependency @types/node to v24.10.13 ([#1876](https://github.com/grafana/tanka/issues/1876)) ([657f91b](https://github.com/grafana/tanka/commit/657f91bc22959237d4b9f63c1da3bdb0bb2d8658))
* **deps:** update dependency @types/node to v24.11.0 ([#1901](https://github.com/grafana/tanka/issues/1901)) ([e365b16](https://github.com/grafana/tanka/commit/e365b16ca12aefd15afede14ede9a326063be1bf))
* **deps:** update dependency astro to v5.16.11 ([#1840](https://github.com/grafana/tanka/issues/1840)) ([1641d09](https://github.com/grafana/tanka/commit/1641d09992b42c09913d47690fb636ef2806e0b6))
* **deps:** update dependency astro to v5.16.9 ([#1832](https://github.com/grafana/tanka/issues/1832)) ([dea587b](https://github.com/grafana/tanka/commit/dea587b2b0eaec98d6c6e69a3dd8812ae0ac5ec8))
* **deps:** update dependency go to v1.25.6 ([#1836](https://github.com/grafana/tanka/issues/1836)) ([16eb2dc](https://github.com/grafana/tanka/commit/16eb2dc021fd2649a9290f76fdc92f9ec394e255))
* **deps:** update dependency go to v1.25.7 ([#1865](https://github.com/grafana/tanka/issues/1865)) ([6aebc20](https://github.com/grafana/tanka/commit/6aebc20e765b234cb72448e2cad758dd6d912788))
* **deps:** update dependency go to v1.26.0 ([#1875](https://github.com/grafana/tanka/issues/1875)) ([88ed30d](https://github.com/grafana/tanka/commit/88ed30d1e197da4d4e3124277ae0a71383813b32))
* **deps:** update dependency go to v1.26.1 ([#1905](https://github.com/grafana/tanka/issues/1905)) ([d592d78](https://github.com/grafana/tanka/commit/d592d78b8527a957d6d2f38d5a305be415c950d3))
* **deps:** update dependency pnpm to v10.28.1 ([#1843](https://github.com/grafana/tanka/issues/1843)) ([e9bcef4](https://github.com/grafana/tanka/commit/e9bcef46f0e364e7c2c4726dae36dd61c1ff0dd7))
* **deps:** update dependency pnpm to v10.29.2 ([#1869](https://github.com/grafana/tanka/issues/1869)) ([d5c0ed4](https://github.com/grafana/tanka/commit/d5c0ed478f83f45c485528a72c7fe3678838887c))
* **deps:** update dependency pnpm to v10.29.3 ([#1880](https://github.com/grafana/tanka/issues/1880)) ([8c14ac3](https://github.com/grafana/tanka/commit/8c14ac38024d0f66ba1fe5b66849949bcc9ff5a7))
* **deps:** update dependency pnpm to v10.30.1 ([#1887](https://github.com/grafana/tanka/issues/1887)) ([cbbc98b](https://github.com/grafana/tanka/commit/cbbc98b6d6ee134c24dfe53ca73c20528c81b958))
* **deps:** update dependency pnpm to v10.30.3 ([#1896](https://github.com/grafana/tanka/issues/1896)) ([ec886a3](https://github.com/grafana/tanka/commit/ec886a30cdecaa492498a60f2bd4faa7266da5b4))
* **deps:** update dependency pnpm to v10.31.0 ([#1914](https://github.com/grafana/tanka/issues/1914)) ([599ae9f](https://github.com/grafana/tanka/commit/599ae9fb2234daead737d7c5b6ff75a4d27adda6))
* **deps:** update dependency pnpm to v10.32.0 ([#1918](https://github.com/grafana/tanka/issues/1918)) ([292a1a1](https://github.com/grafana/tanka/commit/292a1a11bc8dafa5da2f8497a6fc9ce57f644664))
* **deps:** update dependency pnpm to v10.32.1 ([#1924](https://github.com/grafana/tanka/issues/1924)) ([244af60](https://github.com/grafana/tanka/commit/244af6047992c5afebb63235bbf162dccc98279d))
* **deps:** update dependency pnpm to v10.33.0 ([#1945](https://github.com/grafana/tanka/issues/1945)) ([dd6fedd](https://github.com/grafana/tanka/commit/dd6fedd8d87e84f2471ac6157c7593fbcf549c2e))
* **deps:** update docker/build-push-action action to v6.19.0 ([#1877](https://github.com/grafana/tanka/issues/1877)) ([a4309a3](https://github.com/grafana/tanka/commit/a4309a38427e1eeef0738305162ce2d642aece1d))
* **deps:** update docker/build-push-action action to v6.19.2 ([#1882](https://github.com/grafana/tanka/issues/1882)) ([c39d71a](https://github.com/grafana/tanka/commit/c39d71a09873cf8c576d31422843b1195b04ea39))
* **deps:** update docker/build-push-action action to v7 ([#1909](https://github.com/grafana/tanka/issues/1909)) ([3a57938](https://github.com/grafana/tanka/commit/3a579385feb3e87204ef01c31f4b0310c140e445))
* **deps:** update docker/metadata-action action to v6 ([#1908](https://github.com/grafana/tanka/issues/1908)) ([35078b5](https://github.com/grafana/tanka/commit/35078b5a44cdc41fea5ae77dd2b4af95e1dafa3e))
* **deps:** update docker/setup-buildx-action action to v4 ([#1906](https://github.com/grafana/tanka/issues/1906)) ([3413b4e](https://github.com/grafana/tanka/commit/3413b4e180de05b0578aab1668ff58683e1b6d95))
* **deps:** update docs ([#1835](https://github.com/grafana/tanka/issues/1835)) ([4a79bd4](https://github.com/grafana/tanka/commit/4a79bd4679ba39bd022153a10467d547ac4d8f55))
* **deps:** update docs ([#1844](https://github.com/grafana/tanka/issues/1844)) ([e258159](https://github.com/grafana/tanka/commit/e258159973abd5bb9b0e635bd4bc378a617f2d39))
* **deps:** update docs ([#1854](https://github.com/grafana/tanka/issues/1854)) ([c8e1411](https://github.com/grafana/tanka/commit/c8e14119ab3f9762dfc0b949253be262a38f4935))
* **deps:** update docs ([#1864](https://github.com/grafana/tanka/issues/1864)) ([abfece3](https://github.com/grafana/tanka/commit/abfece343e90b55897b0282202355236d79d4251))
* **deps:** update docs ([#1881](https://github.com/grafana/tanka/issues/1881)) ([b168cf0](https://github.com/grafana/tanka/commit/b168cf013321db77dd2039770914cda1490107f3))
* **deps:** update docs ([#1888](https://github.com/grafana/tanka/issues/1888)) ([c1c362c](https://github.com/grafana/tanka/commit/c1c362cb75ff5f5961499b4c9b85c3b87fdb602d))
* **deps:** update docs ([#1897](https://github.com/grafana/tanka/issues/1897)) ([66466cb](https://github.com/grafana/tanka/commit/66466cb5fecb44cc384ee38982fbf0e72cccab56))
* **deps:** update docs ([#1910](https://github.com/grafana/tanka/issues/1910)) ([021b2df](https://github.com/grafana/tanka/commit/021b2dfa9cc29efd4301b6587c204d616fa0a5d8))
* **deps:** update docs ([#1940](https://github.com/grafana/tanka/issues/1940)) ([b90852d](https://github.com/grafana/tanka/commit/b90852d9ae2f46ea186e8614dfd207741d7a963a))
* **deps:** update docs ([#1946](https://github.com/grafana/tanka/issues/1946)) ([6eb85cb](https://github.com/grafana/tanka/commit/6eb85cb5ef891ab95be0a8a47a0a3680c8b0ffdb))
* **deps:** update docs to v4.2.1 ([#1893](https://github.com/grafana/tanka/issues/1893)) ([877c46b](https://github.com/grafana/tanka/commit/877c46b297121b979ca094cff071ccca4df21568))
* **deps:** update github artifact actions ([437a261](https://github.com/grafana/tanka/commit/437a2610cc3cd3ee0acf18d94de6dc7cc0203ee1))
* **deps:** update github artifact actions (major) ([#1895](https://github.com/grafana/tanka/issues/1895)) ([437a261](https://github.com/grafana/tanka/commit/437a2610cc3cd3ee0acf18d94de6dc7cc0203ee1))
* **deps:** update golang docker tag to v1.25.6 ([#1838](https://github.com/grafana/tanka/issues/1838)) ([0f6e558](https://github.com/grafana/tanka/commit/0f6e55811b11299c6ff64a1b4913e05ef07aacdf))
* **deps:** update golang docker tag to v1.25.7 ([#1866](https://github.com/grafana/tanka/issues/1866)) ([31e6f0d](https://github.com/grafana/tanka/commit/31e6f0ddf7bc5ea0a2ca935fee4d2428182684fa))
* **deps:** update golang docker tag to v1.25.7 ([#1868](https://github.com/grafana/tanka/issues/1868)) ([fdc5d27](https://github.com/grafana/tanka/commit/fdc5d27aa7f0c012c1486e1eec25f404f0899b04))
* **deps:** update golang docker tag to v1.26.1 ([#1912](https://github.com/grafana/tanka/issues/1912)) ([ada48cc](https://github.com/grafana/tanka/commit/ada48cca7b566d4dcda9c846ae34536d27c2cc2f))
* **deps:** update golang:1.25.6 docker digest to 06d1251 ([#1858](https://github.com/grafana/tanka/issues/1858)) ([167259a](https://github.com/grafana/tanka/commit/167259adc0a1f4f0c7fe9930322e34d7619e75b2))
* **deps:** update golang:1.25.6 docker digest to 0c87ea6 ([#1857](https://github.com/grafana/tanka/issues/1857)) ([12e6c57](https://github.com/grafana/tanka/commit/12e6c57b9e0f9d3cd2a29b43bc2e33527f242591))
* **deps:** update golang:1.25.6 docker digest to 4c973c7 ([#1856](https://github.com/grafana/tanka/issues/1856)) ([55d03bc](https://github.com/grafana/tanka/commit/55d03bc0cc000931bb89a5eb439e19705f3e3d8d))
* **deps:** update golang:1.25.6 docker digest to ce63a16 ([#1842](https://github.com/grafana/tanka/issues/1842)) ([afde61d](https://github.com/grafana/tanka/commit/afde61d61887545375f083dec7d9effb03044d9e))
* **deps:** update golang:1.25.6-alpine docker digest to 660f0b8 ([#1849](https://github.com/grafana/tanka/issues/1849)) ([87e1912](https://github.com/grafana/tanka/commit/87e1912d0b9f8680922d2e839c27abc5ef1816cc))
* **deps:** update golang:1.25.6-alpine docker digest to 98e6cff ([#1852](https://github.com/grafana/tanka/issues/1852)) ([083f61b](https://github.com/grafana/tanka/commit/083f61b5a1c63eabd6fe0776389d2d759543173e))
* **deps:** update golang:1.25.6-alpine docker digest to 9f7db8d ([#1848](https://github.com/grafana/tanka/issues/1848)) ([1ad1d5f](https://github.com/grafana/tanka/commit/1ad1d5fe01263c92fee9e3939faa0130dddf018f))
* **deps:** update golang:1.25.6-alpine docker digest to d9b2e14 ([#1839](https://github.com/grafana/tanka/issues/1839)) ([fef690e](https://github.com/grafana/tanka/commit/fef690ec33a6a8c7797893ad9aa407baa5fad8be))
* **deps:** update golang:1.25.7 docker digest to 85c0ab0 ([#1870](https://github.com/grafana/tanka/issues/1870)) ([2dd7f12](https://github.com/grafana/tanka/commit/2dd7f1271050df30ab3b6fa150f00cc7e57f83d3))
* **deps:** update golang:1.25.7 docker digest to cc73743 ([#1867](https://github.com/grafana/tanka/issues/1867)) ([9c43656](https://github.com/grafana/tanka/commit/9c436569552ea96e5eef88b247f85a60d3208c6b))
* **deps:** update golang:1.26.0 docker digest to 9edf713 ([#1891](https://github.com/grafana/tanka/issues/1891)) ([29b3f73](https://github.com/grafana/tanka/commit/29b3f73c11f69616c22f5013176ac88a6f29d0e8))
* **deps:** update golang:1.26.0 docker digest to fb612b7 ([#1900](https://github.com/grafana/tanka/issues/1900)) ([0c40746](https://github.com/grafana/tanka/commit/0c40746cfbc8ba0bd04aeff0744d57a46951bfc4))
* **deps:** update golang:1.26.1 docker digest to 16e774b ([#1928](https://github.com/grafana/tanka/issues/1928)) ([c1933de](https://github.com/grafana/tanka/commit/c1933dee5d69b995d5497522c1201f03635ebda6))
* **deps:** update golang:1.26.1 docker digest to 595c784 ([#1938](https://github.com/grafana/tanka/issues/1938)) ([832d021](https://github.com/grafana/tanka/commit/832d0211f8f9ec31335f2bcfad208ae535fe5899))
* **deps:** update golang:1.26.1 docker digest to c42e4d7 ([#1930](https://github.com/grafana/tanka/issues/1930)) ([808bde4](https://github.com/grafana/tanka/commit/808bde4059da698044ec118e8f958ae344d758f7))
* **deps:** update golang:1.26.1 docker digest to c7e98cc ([#1913](https://github.com/grafana/tanka/issues/1913)) ([be95cbf](https://github.com/grafana/tanka/commit/be95cbf5f7d5147724d0716386f34a105c02308e))
* **deps:** update golang:1.26.1 docker digest to dd25c49 ([#1929](https://github.com/grafana/tanka/issues/1929)) ([860a568](https://github.com/grafana/tanka/commit/860a568b3b3ba1e3122ec79fa0674e7dfe22b813))
* **deps:** update module golang.org/x/net to v0.45.0 [security] ([#1862](https://github.com/grafana/tanka/issues/1862)) ([53de0ca](https://github.com/grafana/tanka/commit/53de0ca8a166ea9383773d6ff889277043fde64f))
* **deps:** update module golang.org/x/net to v0.51.0 [security] ([#1898](https://github.com/grafana/tanka/issues/1898)) ([b7f5fb5](https://github.com/grafana/tanka/commit/b7f5fb558182090b3a9270dc9d90d56ad4ddc6a1))
* **deps:** update ncipollo/release-action action to v1.21.0 ([#1931](https://github.com/grafana/tanka/issues/1931)) ([bfa9212](https://github.com/grafana/tanka/commit/bfa9212ed97a33c3f60db7f8644d53ce44f68315))
* **deps:** update pnpm to v10.28.2 [security] ([#1850](https://github.com/grafana/tanka/issues/1850)) ([49c4646](https://github.com/grafana/tanka/commit/49c4646de93051e8f20f151c848bb27cade620ee))
* **deps:** update pnpm to v10.29.2 ([#1872](https://github.com/grafana/tanka/issues/1872)) ([8f4bbfd](https://github.com/grafana/tanka/commit/8f4bbfd5644c3199ceb47d5079a46c1a957aa335))
* **deps:** update pnpm to v10.31.0 ([#1915](https://github.com/grafana/tanka/issues/1915)) ([6a55560](https://github.com/grafana/tanka/commit/6a555600ee3909c5c3b7174ded91ac1ad77c9e90))
* **deps:** update pnpm to v10.32.0 ([#1919](https://github.com/grafana/tanka/issues/1919)) ([2c0ee42](https://github.com/grafana/tanka/commit/2c0ee42966f8d3337f4ec58c5b2c08a9263e02b1))
* **deps:** update pnpm/action-setup action to v4.3.0 ([#1925](https://github.com/grafana/tanka/issues/1925)) ([8e4af55](https://github.com/grafana/tanka/commit/8e4af55a1492a64cd2dffaf1d71e3ae8c3d61b04))
* **deps:** update pnpm/action-setup action to v4.4.0 ([#1927](https://github.com/grafana/tanka/issues/1927)) ([70bef00](https://github.com/grafana/tanka/commit/70bef007ea6eb10d826c968bb6842a72ad52f99d))
* **deps:** update pnpm/action-setup action to v5 ([#1936](https://github.com/grafana/tanka/issues/1936)) ([e12860f](https://github.com/grafana/tanka/commit/e12860f6d8e616580a3951bf5d92bee5a40874a5))
* **deps:** update rossjrw/pr-preview-action action to v1.8.1 ([#1846](https://github.com/grafana/tanka/issues/1846)) ([da717ba](https://github.com/grafana/tanka/commit/da717ba6d7906378dd1c3b75cd4ed79ece589de9))
* pin alpine container to patch level ([#1885](https://github.com/grafana/tanka/issues/1885)) ([e4deca5](https://github.com/grafana/tanka/commit/e4deca58d4a9b1304b79ec4c69c3376059415356))
* replace kubectl download URL ([#1884](https://github.com/grafana/tanka/issues/1884)) ([8a60215](https://github.com/grafana/tanka/commit/8a602155e94011819b853ca2c84274f122989947))

## [0.36.3](https://github.com/grafana/tanka/compare/v0.36.2...v0.36.3) (2026-01-14)


### 🐛 Bug Fixes

* **deps:** update docs ([#1792](https://github.com/grafana/tanka/issues/1792)) ([4663c10](https://github.com/grafana/tanka/commit/4663c1066b26dd9ef30c883051daa1fd4152a830))
* **deps:** update module github.com/99designs/gqlgen to v0.17.84 ([#1787](https://github.com/grafana/tanka/issues/1787)) ([b6f1468](https://github.com/grafana/tanka/commit/b6f1468287cdc1575f5ab0b2eb6cc5da9f9ec59c))
* **deps:** update module golang.org/x/sync to v0.19.0 ([#1802](https://github.com/grafana/tanka/issues/1802)) ([28303ca](https://github.com/grafana/tanka/commit/28303cac390226366aeaed43257288acaac4c597))
* **deps:** update module golang.org/x/term to v0.39.0 ([#1816](https://github.com/grafana/tanka/issues/1816)) ([0eba231](https://github.com/grafana/tanka/commit/0eba2317ce24706eb4a9b6dc4e0f1472b3e37544))
* **deps:** update module golang.org/x/text to v0.33.0 ([#1817](https://github.com/grafana/tanka/issues/1817)) ([daa6f79](https://github.com/grafana/tanka/commit/daa6f79dd74bcf0608195f98acb39f5602d81c8d))
* **deps:** update module k8s.io/apimachinery to v0.34.3 ([#1806](https://github.com/grafana/tanka/issues/1806)) ([f4618ba](https://github.com/grafana/tanka/commit/f4618ba250175c94f8b7e3e0f3088c0e75df8c03))


### 🔧 Miscellaneous Chores

* **deps:** update actions/cache action to v5 ([#1824](https://github.com/grafana/tanka/issues/1824)) ([0ae8914](https://github.com/grafana/tanka/commit/0ae8914cb9f49174ca4cb1eaf392e0e9ed44d701))
* **deps:** update actions/checkout action to v6.0.1 ([#1794](https://github.com/grafana/tanka/issues/1794)) ([980945f](https://github.com/grafana/tanka/commit/980945f46fb7bc5283c0134b46e37001c624270b))
* **deps:** update actions/setup-node action to v6.1.0 ([#1798](https://github.com/grafana/tanka/issues/1798)) ([4fd61fb](https://github.com/grafana/tanka/commit/4fd61fb3afe453ae82c7f992dbbf058fabcd844b))
* **deps:** update alpine docker tag to v3.23 ([#1799](https://github.com/grafana/tanka/issues/1799)) ([d7ff326](https://github.com/grafana/tanka/commit/d7ff32667157b6c9e90bb04006b3303377bc031a))
* **deps:** update alpine:3.23 docker digest to 865b95f ([#1819](https://github.com/grafana/tanka/issues/1819)) ([d27d941](https://github.com/grafana/tanka/commit/d27d9419cfea13a2721f51c01c39ba73296a2f3a))
* **deps:** update dependency @types/node to v24.10.7 ([#1829](https://github.com/grafana/tanka/issues/1829)) ([15d009c](https://github.com/grafana/tanka/commit/15d009cc85a0f8cc96d651a685c53bdd9d91b74a))
* **deps:** update dependency go to v1.25.5 ([#1795](https://github.com/grafana/tanka/issues/1795)) ([7a34b74](https://github.com/grafana/tanka/commit/7a34b741b9deaf72f3ecf7b474ddb478fe39ba00))
* **deps:** update dependency pnpm to v10.24.0 ([#1790](https://github.com/grafana/tanka/issues/1790)) ([4017ef2](https://github.com/grafana/tanka/commit/4017ef21718cdc14c1ecf97f3b13095b8c766bb7))
* **deps:** update dependency pnpm to v10.28.0 ([#1812](https://github.com/grafana/tanka/issues/1812)) ([8e5311b](https://github.com/grafana/tanka/commit/8e5311b9397b1b30de5a8c38148d453ed7936647))
* **deps:** update docker/metadata-action action to v5.10.0 ([#1789](https://github.com/grafana/tanka/issues/1789)) ([f154a89](https://github.com/grafana/tanka/commit/f154a8909d600efc5e204b0cb30a83ae786464b6))
* **deps:** update docker/setup-buildx-action action to v3.12.0 ([#1813](https://github.com/grafana/tanka/issues/1813)) ([87bb1b0](https://github.com/grafana/tanka/commit/87bb1b064b728923dc606f801ae7f27dbfb40a4f))
* **deps:** update docs ([#1793](https://github.com/grafana/tanka/issues/1793)) ([f9cdbaa](https://github.com/grafana/tanka/commit/f9cdbaa3c48ff2424e278fcfd656e70b1f8ae5ba))
* **deps:** update docs ([#1797](https://github.com/grafana/tanka/issues/1797)) ([54fc1cd](https://github.com/grafana/tanka/commit/54fc1cd580fa5f04dac25e4acf390befc03cb5f6))
* **deps:** update docs ([#1808](https://github.com/grafana/tanka/issues/1808)) ([bd566b1](https://github.com/grafana/tanka/commit/bd566b1779a654f6c70687dc780c560a6ee87824))
* **deps:** update github artifact actions ([4daf3d6](https://github.com/grafana/tanka/commit/4daf3d6c635e5e750c2f2d04cc4ff0aaba939c3d))
* **deps:** update github artifact actions (major) ([#1828](https://github.com/grafana/tanka/issues/1828)) ([4daf3d6](https://github.com/grafana/tanka/commit/4daf3d6c635e5e750c2f2d04cc4ff0aaba939c3d))
* **deps:** update golang docker tag to v1.25.5 ([#1796](https://github.com/grafana/tanka/issues/1796)) ([8f06510](https://github.com/grafana/tanka/commit/8f065105c10d1e8b1d7a91ed10bca153f9a062ae))
* **deps:** update golang docker tag to v1.25.5 ([#1800](https://github.com/grafana/tanka/issues/1800)) ([5f688c9](https://github.com/grafana/tanka/commit/5f688c90fbfbaebf84f4cbf963a72275e6f9e3d2))
* **deps:** update golang:1.25.5 docker digest to 0ece421 ([#1804](https://github.com/grafana/tanka/issues/1804)) ([41674e8](https://github.com/grafana/tanka/commit/41674e8208e5e003d823a0db6466dea2b12eada9))
* **deps:** update golang:1.25.5 docker digest to 68ee6df ([#1803](https://github.com/grafana/tanka/issues/1803)) ([ec31bb3](https://github.com/grafana/tanka/commit/ec31bb31f75e41a602616b25da0f892d3eff8f8c))
* **deps:** update golang:1.25.5 docker digest to 6cc2338 ([#1820](https://github.com/grafana/tanka/issues/1820)) ([1e4f0b1](https://github.com/grafana/tanka/commit/1e4f0b11aaebcb9a43e49d2f15659ddd771d2634))
* **deps:** update golang:1.25.5 docker digest to 8bbd140 ([#1825](https://github.com/grafana/tanka/issues/1825)) ([489134f](https://github.com/grafana/tanka/commit/489134f217729f2141c569490e32d78777d1182b))
* **deps:** update golang:1.25.5 docker digest to a22b2e6 ([#1805](https://github.com/grafana/tanka/issues/1805)) ([cbfb319](https://github.com/grafana/tanka/commit/cbfb31911552c146f63a340e7b77b764285096ef))
* **deps:** update golang:1.25.5-alpine docker digest to ac09a5f ([#1821](https://github.com/grafana/tanka/issues/1821)) ([cfa9cee](https://github.com/grafana/tanka/commit/cfa9cee15255ea3a5e477e8032b736240e4eaa4f))
* **deps:** update grafana/shared-workflows/dockerhub-login action to v1.0.3 ([#1809](https://github.com/grafana/tanka/issues/1809)) ([3aab8b6](https://github.com/grafana/tanka/commit/3aab8b6de061774b731af8d9e76b21b4be9d6ed9))
* **deps:** update jamesives/github-pages-deploy-action action to v4.7.6 ([#1810](https://github.com/grafana/tanka/issues/1810)) ([19b7462](https://github.com/grafana/tanka/commit/19b7462ff417ed09f6f1e668c34231bb9b084481))
* **deps:** update jamesives/github-pages-deploy-action action to v4.8.0 ([#1827](https://github.com/grafana/tanka/issues/1827)) ([39719bd](https://github.com/grafana/tanka/commit/39719bda6ba4140fcc035cf46e5d4cd347eb33b5))
* **deps:** update pnpm to v10.27.0 [security] ([#1818](https://github.com/grafana/tanka/issues/1818)) ([3796974](https://github.com/grafana/tanka/commit/3796974956da8bd5647efd4e628c75a88c43cec0))
* **deps:** update rossjrw/pr-preview-action action to v1.8.0 ([#1814](https://github.com/grafana/tanka/issues/1814)) ([1437b7c](https://github.com/grafana/tanka/commit/1437b7ce8ba77d44da09f1a46435b5a17124dea3))
* update minimum Go version to 1.25 ([#1830](https://github.com/grafana/tanka/issues/1830)) ([94c04a5](https://github.com/grafana/tanka/commit/94c04a578a1cd49457b0b2fd00bf0c5fa74bedc5))

## [0.36.2](https://github.com/grafana/tanka/compare/v0.36.1...v0.36.2) (2025-11-24)


### 🐛 Bug Fixes

* **deps:** update kubernetes packages to v0.34.2 ([#1766](https://github.com/grafana/tanka/issues/1766)) ([fb1f374](https://github.com/grafana/tanka/commit/fb1f374811227b4b9d2bbdc65d77211c34f0c587))
* **deps:** update module github.com/99designs/gqlgen to v0.17.83 ([#1767](https://github.com/grafana/tanka/issues/1767)) ([78e8de7](https://github.com/grafana/tanka/commit/78e8de7a0081720d91c04398660f04d0f4285a6e))
* **deps:** update module go.opentelemetry.io/proto/otlp to v1.9.0 ([#1776](https://github.com/grafana/tanka/issues/1776)) ([77e8d6f](https://github.com/grafana/tanka/commit/77e8d6fde05e77d690a6b094f7429eb80edd7242))
* **deps:** update module golang.org/x/sync to v0.18.0 ([#1777](https://github.com/grafana/tanka/issues/1777)) ([4a82709](https://github.com/grafana/tanka/commit/4a82709b55a710a17e8583ddaf4a14f8e97104c6))
* **deps:** update module google.golang.org/grpc to v1.77.0 ([#1780](https://github.com/grafana/tanka/issues/1780)) ([90d57d7](https://github.com/grafana/tanka/commit/90d57d73bf8524f072a610edc9c396237df0e5f5))
* **docs:** page anchor links ([#1735](https://github.com/grafana/tanka/issues/1735)) ([d3aa354](https://github.com/grafana/tanka/commit/d3aa354055ed27619c3300ec3d1af2441b2a562d))


### 🔧 Miscellaneous Chores

* **deps:** update actions/checkout action to v5.0.1 ([#1759](https://github.com/grafana/tanka/issues/1759)) ([59ebfff](https://github.com/grafana/tanka/commit/59ebfffa21a62fa28f66dcf4a85544738ddf9192))
* **deps:** update actions/checkout action to v6 ([#1785](https://github.com/grafana/tanka/issues/1785)) ([e5afe27](https://github.com/grafana/tanka/commit/e5afe2728a4778e7e9c3ee1fae986fe84389a6e3))
* **deps:** update actions/setup-go action to v6.1.0 ([#1783](https://github.com/grafana/tanka/issues/1783)) ([a27d24d](https://github.com/grafana/tanka/commit/a27d24da914bb6b560250be74ecf0295b6f8c011))
* **deps:** update dependency astro to v5.15.8 ([#1762](https://github.com/grafana/tanka/issues/1762)) ([814d77d](https://github.com/grafana/tanka/commit/814d77de58a6fdeb341e0f1b6af5fa80c35861c7))
* **deps:** update dependency astro to v5.15.9 [security] ([#1771](https://github.com/grafana/tanka/issues/1771)) ([2518d76](https://github.com/grafana/tanka/commit/2518d763ed0dffb56ff5d815f55af44698e1fa75))
* **deps:** update dependency go to v1.25.4 ([#1760](https://github.com/grafana/tanka/issues/1760)) ([f1b5e67](https://github.com/grafana/tanka/commit/f1b5e67bf298cca85816214a24a0a958877f854b))
* **deps:** update dependency pnpm to v10.22.0 ([#1769](https://github.com/grafana/tanka/issues/1769)) ([efe1de4](https://github.com/grafana/tanka/commit/efe1de4031efa6294e6dfb05c9bcbbc50ee4bf82))
* **deps:** update dependency pnpm to v10.23.0 ([#1784](https://github.com/grafana/tanka/issues/1784)) ([e43993d](https://github.com/grafana/tanka/commit/e43993d1ac76c45088ee7eef29d112c76b929651))
* **deps:** update docker/metadata-action action to v5.9.0 ([#1774](https://github.com/grafana/tanka/issues/1774)) ([15e215c](https://github.com/grafana/tanka/commit/15e215c7c1ed601b83bf7e6e4de4267d8ded68b5))
* **deps:** update docs ([#1761](https://github.com/grafana/tanka/issues/1761)) ([05a8efb](https://github.com/grafana/tanka/commit/05a8efb56d49a678009cb03e12ed3e13ab8d66ec))
* **deps:** update github artifact actions ([793446f](https://github.com/grafana/tanka/commit/793446f63fae29e38cdd478304704ffbab290a11))
* **deps:** update github artifact actions (major) ([#1781](https://github.com/grafana/tanka/issues/1781)) ([793446f](https://github.com/grafana/tanka/commit/793446f63fae29e38cdd478304704ffbab290a11))
* **deps:** update golang docker tag to v1.25.4 ([#1763](https://github.com/grafana/tanka/issues/1763)) ([494b1ae](https://github.com/grafana/tanka/commit/494b1aefcc48841e6497993c8d390b914ac0eb32))
* **deps:** update golang:1.25.4 docker digest to 6981837 ([#1782](https://github.com/grafana/tanka/issues/1782)) ([4851e06](https://github.com/grafana/tanka/commit/4851e0646c2fdc022c7faeb60014a379de498b3d))
* **deps:** update googleapis/release-please-action action to v4.4.0 ([#1775](https://github.com/grafana/tanka/issues/1775)) ([7f25e66](https://github.com/grafana/tanka/commit/7f25e666155c8f08c6c7ff9ac39956138c60076d))
* **deps:** update grafana/shared-workflows/lint-pr-title action to v1.2.1 ([#1764](https://github.com/grafana/tanka/issues/1764)) ([eb3cd22](https://github.com/grafana/tanka/commit/eb3cd22eadf7075778f085b3c842652be1af7761))
* **deps:** update jamesives/github-pages-deploy-action action to v4.7.4 ([#1765](https://github.com/grafana/tanka/issues/1765)) ([1936ce1](https://github.com/grafana/tanka/commit/1936ce157e23719d178519af7aad5597a7727c37))
* **deps:** update module golang.org/x/crypto to v0.43.0 [security] ([#1757](https://github.com/grafana/tanka/issues/1757)) ([2b21bfe](https://github.com/grafana/tanka/commit/2b21bfef70f3616ed3eb33294a904726b880d56c))
* **deps:** update module golang.org/x/crypto to v0.45.0 [security] ([#1773](https://github.com/grafana/tanka/issues/1773)) ([d03b4de](https://github.com/grafana/tanka/commit/d03b4dec81811d80c4b5275c1a3fbc8557b9f628))
* **deps:** update rossjrw/pr-preview-action action to v1.6.3 ([#1786](https://github.com/grafana/tanka/issues/1786)) ([cfd10aa](https://github.com/grafana/tanka/commit/cfd10aa2e08daf33eeb365d26ad13c298f1baaca))
* improve renovate configuration ([#1755](https://github.com/grafana/tanka/issues/1755)) ([6c8c8ba](https://github.com/grafana/tanka/commit/6c8c8bae201eca8ce35ba7d595dd52081356e947))
* prevent yaml.v2 update to v3 ([#1778](https://github.com/grafana/tanka/issues/1778)) ([90597e0](https://github.com/grafana/tanka/commit/90597e08c503e57c7e6e4165b229a335768eb680))
* update Go in Dockerfile to 1.25.4 ([#1779](https://github.com/grafana/tanka/issues/1779)) ([ae39dc7](https://github.com/grafana/tanka/commit/ae39dc74fb5b11547f1a647b55dc854c44e4df9d))

## [0.36.1](https://github.com/grafana/tanka/compare/v0.36.0...v0.36.1) (2025-11-17)


### 🐛 Bug Fixes

* revert to yaml.v2 ([#1754](https://github.com/grafana/tanka/issues/1754)) ([6fdc4c4](https://github.com/grafana/tanka/commit/6fdc4c40931dbc12ee4ab1c1dd4abd260df6389d))


### 🏗️ Build System

* **deps:** bump astro from 5.14.6 to 5.15.6 in /docs ([#1752](https://github.com/grafana/tanka/issues/1752)) ([2e78341](https://github.com/grafana/tanka/commit/2e78341a2f15c863221a3a2ee49fdf2b05846287))


### 🔧 Miscellaneous Chores

* **deps:** update dependency helm to v3.19.1 ([#1744](https://github.com/grafana/tanka/issues/1744)) ([b8e6624](https://github.com/grafana/tanka/commit/b8e66248e49c817da8ee8efe1ba4ff28f49d782e))
* **deps:** update dependency helm to v3.19.2 ([#1747](https://github.com/grafana/tanka/issues/1747)) ([8fd1e10](https://github.com/grafana/tanka/commit/8fd1e100cde642519cd0da0b73fae4489e07a0be))
* **deps:** update dependency kubectl to v1.34.2 ([#1746](https://github.com/grafana/tanka/issues/1746)) ([0619fb5](https://github.com/grafana/tanka/commit/0619fb5167e8cd28c6c0e06d36e23656f4320a18))
* **deps:** update dependency kustomize to v5.8.0 ([#1743](https://github.com/grafana/tanka/issues/1743)) ([0e20e62](https://github.com/grafana/tanka/commit/0e20e625a76b398b702c66af624d1154adc07f1f))
* **renovate:** prevent updates to helm 4 ([#1751](https://github.com/grafana/tanka/issues/1751)) ([a0560d2](https://github.com/grafana/tanka/commit/a0560d2cd032369d54bca112c202ab176d2394fe))

## [0.36.0](https://github.com/grafana/tanka/compare/v0.35.0...v0.36.0) (2025-10-24)


### 🎉 Features

* **export:** add skip-manifest flag to export command ([#1672](https://github.com/grafana/tanka/issues/1672)) ([8c6b493](https://github.com/grafana/tanka/commit/8c6b493e2fa02ffe1d8267af7d33fc08b36c7960))
* **export:** skip manifests deletion if skip-manifest flag is set ([#1678](https://github.com/grafana/tanka/issues/1678)) ([402e4e5](https://github.com/grafana/tanka/commit/402e4e54edee8f0df95b439fdf13afaa6c88926c))
* **tk-tool-importers:** find importers when libraries import from environments ([#1663](https://github.com/grafana/tanka/issues/1663)) ([d246f0c](https://github.com/grafana/tanka/commit/d246f0c8853e40ad8099ed2f3c6ee02b57a0b11d))


### 🐛 Bug Fixes

* **deps:** update dependency @astrojs/starlight to ^0.36.0 ([#1669](https://github.com/grafana/tanka/issues/1669)) ([a9fd447](https://github.com/grafana/tanka/commit/a9fd447f1d430d3ef19b958f4f58fd240a07fe30))
* **deps:** update dependency @astrojs/starlight to v0.35.3 ([#1660](https://github.com/grafana/tanka/issues/1660)) ([b0dea5a](https://github.com/grafana/tanka/commit/b0dea5a203ba844d70a52ff12da9624d3126debc))
* **deps:** update dependency @fontsource-variable/inter to v5.2.7 ([#1661](https://github.com/grafana/tanka/issues/1661)) ([c0d9de7](https://github.com/grafana/tanka/commit/c0d9de74bd0decf631cf298c7cc6a87a26fdd5a3))
* **deps:** update k8s.io/utils digest to bc988d5 ([#1691](https://github.com/grafana/tanka/issues/1691)) ([e31bd1a](https://github.com/grafana/tanka/commit/e31bd1ade792d25a43d7529b0b4660dc1e88e0e7))
* **deps:** update module github.com/99designs/gqlgen to v0.17.79 ([#1665](https://github.com/grafana/tanka/issues/1665)) ([08baa68](https://github.com/grafana/tanka/commit/08baa6864e52819bfb52025a80385ef25535a7b2))
* **deps:** update module github.com/99designs/gqlgen to v0.17.80 ([#1668](https://github.com/grafana/tanka/issues/1668)) ([2bb7e1e](https://github.com/grafana/tanka/commit/2bb7e1e6c79914c42efc58edd576a5399af90612))
* **deps:** update module github.com/99designs/gqlgen to v0.17.81 ([#1680](https://github.com/grafana/tanka/issues/1680)) ([465cfa4](https://github.com/grafana/tanka/commit/465cfa45bbdc63769891c69725bcf0f97c56015c))
* **deps:** update module github.com/stretchr/objx to v0.5.3 ([#1702](https://github.com/grafana/tanka/issues/1702)) ([c6e52e6](https://github.com/grafana/tanka/commit/c6e52e625f8c65f310a5a38f13aa591bb4a48178))
* **deps:** update module golang.org/x/term to v0.36.0 ([#1719](https://github.com/grafana/tanka/issues/1719)) ([cde64c1](https://github.com/grafana/tanka/commit/cde64c1c3c1a88a7a896d3225a97344691a7d814))
* **deps:** update module golang.org/x/text to v0.30.0 ([#1720](https://github.com/grafana/tanka/issues/1720)) ([acb6a4a](https://github.com/grafana/tanka/commit/acb6a4a9ee351c2a256b7027b88582175235a8e5))
* **deps:** update module google.golang.org/grpc to v1.76.0 ([#1711](https://github.com/grafana/tanka/issues/1711)) ([163aebe](https://github.com/grafana/tanka/commit/163aebe681442570d156de9b062344f81c8efc85))
* **deps:** update module gopkg.in/yaml.v2 to v3 ([#1704](https://github.com/grafana/tanka/issues/1704)) ([7192c38](https://github.com/grafana/tanka/commit/7192c3806eea1d9a0aa101ac26c8b4fca4f88314))
* **deps:** update opentelemetry-go monorepo to v0.14.0 ([#1699](https://github.com/grafana/tanka/issues/1699)) ([0695460](https://github.com/grafana/tanka/commit/0695460c044c819199084c18a8c7486af68ad063))


### 🏗️ Build System

* **deps:** bump astro from 5.14.1 to 5.14.3 in /docs ([#1714](https://github.com/grafana/tanka/issues/1714)) ([8bef5bf](https://github.com/grafana/tanka/commit/8bef5bf35c04d08bb4c02a71e674632e67fe120d))


### 🤖 Continuous Integration

* **renovate:** remove renovate github action ([#1708](https://github.com/grafana/tanka/issues/1708)) ([671a4db](https://github.com/grafana/tanka/commit/671a4db7a42e1b846b438ccb2bae0a4e14933faa))


### 🔧 Miscellaneous Chores

* **config:** migrate config .github/renovate.json5 ([c9ee300](https://github.com/grafana/tanka/commit/c9ee300ee8b6d9a32013e70968de562f1717a17a))
* **config:** migrate renovate config ([#1742](https://github.com/grafana/tanka/issues/1742)) ([c9ee300](https://github.com/grafana/tanka/commit/c9ee300ee8b6d9a32013e70968de562f1717a17a))
* **deps:** update actions/cache action to v4.3.0 ([#1679](https://github.com/grafana/tanka/issues/1679)) ([dee77bb](https://github.com/grafana/tanka/commit/dee77bb2d0ce963cee666d6089ca57426090f143))
* **deps:** update actions/create-github-app-token action to v2.1.2 ([#1657](https://github.com/grafana/tanka/issues/1657)) ([4d5dda1](https://github.com/grafana/tanka/commit/4d5dda1316427f0bbb3c311ef56a33c51ef2525e))
* **deps:** update actions/create-github-app-token action to v2.1.4 ([#1659](https://github.com/grafana/tanka/issues/1659)) ([dd22da0](https://github.com/grafana/tanka/commit/dd22da0c648e076ec86f23e177161c1657a533a3))
* **deps:** update actions/setup-node action to v6 ([#1725](https://github.com/grafana/tanka/issues/1725)) ([1e5fbde](https://github.com/grafana/tanka/commit/1e5fbde4b394dcca93af2a50cba2a6c037a0eb2b))
* **deps:** update alpine:3.22 docker digest to 4b7ce07 ([#1706](https://github.com/grafana/tanka/issues/1706)) ([3cb71d6](https://github.com/grafana/tanka/commit/3cb71d66dbe0f1927d428b48094fbd747c631670))
* **deps:** update dagger/dagger-for-github action to v8.2.0 ([#1677](https://github.com/grafana/tanka/issues/1677)) ([ec1e304](https://github.com/grafana/tanka/commit/ec1e304b5eee72b08ad3a34d5be937df3614a7ff))
* **deps:** update dependency @astrojs/starlight to v0.36.1 ([#1729](https://github.com/grafana/tanka/issues/1729)) ([65199d5](https://github.com/grafana/tanka/commit/65199d5b1f205afd7510af1ac7f251416d8e6c57))
* **deps:** update dependency @fontsource-variable/inter to v5.2.8 ([#1681](https://github.com/grafana/tanka/issues/1681)) ([f2601ba](https://github.com/grafana/tanka/commit/f2601ba83f3409f300a697bd0ea09ee4d01b4a7e))
* **deps:** update dependency @types/node to v24.3.3 ([#1658](https://github.com/grafana/tanka/issues/1658)) ([60cf820](https://github.com/grafana/tanka/commit/60cf82022f31d1333101fbaa92ae1ff409c0a625))
* **deps:** update dependency @types/node to v24.4.0 ([#1662](https://github.com/grafana/tanka/issues/1662)) ([6b39143](https://github.com/grafana/tanka/commit/6b3914364af5f913a17bbaef6f048a7ab775ad67))
* **deps:** update dependency @types/node to v24.5.2 ([#1666](https://github.com/grafana/tanka/issues/1666)) ([05f221b](https://github.com/grafana/tanka/commit/05f221b2b4294e5f76e93e6f0002154e5ca89fd0))
* **deps:** update dependency @types/node to v24.6.0 ([#1686](https://github.com/grafana/tanka/issues/1686)) ([963f346](https://github.com/grafana/tanka/commit/963f346e368b417a2503ebe8a7f88f5a2e64ef53))
* **deps:** update dependency @types/node to v24.6.2 ([#1687](https://github.com/grafana/tanka/issues/1687)) ([50145ab](https://github.com/grafana/tanka/commit/50145abdf1b9d2f304116a1cab2b3a8782882b8d))
* **deps:** update dependency @types/node to v24.7.1 ([#1717](https://github.com/grafana/tanka/issues/1717)) ([02fc133](https://github.com/grafana/tanka/commit/02fc13331a66604eccd7d12368ed2ebf4ee51da7))
* **deps:** update dependency @types/node to v24.7.2 ([#1723](https://github.com/grafana/tanka/issues/1723)) ([abe7c5c](https://github.com/grafana/tanka/commit/abe7c5c031865426ff39ce14edf0b1e3f2f8e047))
* **deps:** update dependency @types/node to v24.8.0 ([#1730](https://github.com/grafana/tanka/issues/1730)) ([345abb3](https://github.com/grafana/tanka/commit/345abb3a86a576988b360c16a389ca3cae33e325))
* **deps:** update dependency @types/node to v24.8.1 ([#1731](https://github.com/grafana/tanka/issues/1731)) ([bf988ab](https://github.com/grafana/tanka/commit/bf988abc777e6a40e8f12520545285a8dc053835))
* **deps:** update dependency @types/node to v24.9.1 ([#1740](https://github.com/grafana/tanka/issues/1740)) ([29fea0f](https://github.com/grafana/tanka/commit/29fea0ffc5bcc03f933ccfe99a8f522dd797c864))
* **deps:** update dependency astro to v5.14.1 ([#1683](https://github.com/grafana/tanka/issues/1683)) ([e6141d6](https://github.com/grafana/tanka/commit/e6141d6cd89d2c1fe24e1ac8f0940de6af2c623c))
* **deps:** update dependency astro to v5.14.4 ([#1721](https://github.com/grafana/tanka/issues/1721)) ([baf97cb](https://github.com/grafana/tanka/commit/baf97cb00544b4cb95331708305d73e1143bb498))
* **deps:** update dependency astro to v5.14.5 ([#1727](https://github.com/grafana/tanka/issues/1727)) ([c0c4e08](https://github.com/grafana/tanka/commit/c0c4e0887a3871afa13f3231509748bc61e95312))
* **deps:** update dependency astro to v5.14.6 ([#1733](https://github.com/grafana/tanka/issues/1733)) ([30918b5](https://github.com/grafana/tanka/commit/30918b5552e73100272818663780905494af4ca2))
* **deps:** update dependency go to v1.25.2 ([#1712](https://github.com/grafana/tanka/issues/1712)) ([4b5e985](https://github.com/grafana/tanka/commit/4b5e985ebba0d22d5893adc54f71f1952dbd4ab0))
* **deps:** update dependency go to v1.25.3 ([#1724](https://github.com/grafana/tanka/issues/1724)) ([4c54f36](https://github.com/grafana/tanka/commit/4c54f36df9d911ff147bbbfd821c1fd0f6100873))
* **deps:** update dependency helm to v3.19.0 ([#1654](https://github.com/grafana/tanka/issues/1654)) ([17d892c](https://github.com/grafana/tanka/commit/17d892c1e3e839637bc10ba079626c1a6d399b63))
* **deps:** update dependency sharp to v0.34.4 ([#1682](https://github.com/grafana/tanka/issues/1682)) ([4b87ef6](https://github.com/grafana/tanka/commit/4b87ef62bb6756facff8f2ce909effe7ed5aec5f))
* **deps:** update dependency typescript to v5.9.3 ([#1688](https://github.com/grafana/tanka/issues/1688)) ([d8927a2](https://github.com/grafana/tanka/commit/d8927a2ad4c11174187672189bb45b82f804c1f3))
* **deps:** update golang docker tag to v1.25.2 ([#1713](https://github.com/grafana/tanka/issues/1713)) ([5b61f2b](https://github.com/grafana/tanka/commit/5b61f2bf72a71784b6d97b7675bc9b571a7bad93))
* **deps:** update golang docker tag to v1.25.2 ([#1722](https://github.com/grafana/tanka/issues/1722)) ([baf1c5c](https://github.com/grafana/tanka/commit/baf1c5cc70360b0ed1252ca396840f1b41e0a874))
* **deps:** update golang docker tag to v1.25.3 ([#1728](https://github.com/grafana/tanka/issues/1728)) ([844a433](https://github.com/grafana/tanka/commit/844a433d65887231948c3ec79bb0b4f50dedbbe2))
* **deps:** update golang:1.25.1 docker digest to 8305f5f ([#1655](https://github.com/grafana/tanka/issues/1655)) ([2145e7d](https://github.com/grafana/tanka/commit/2145e7da34a9eb043263edcfa9f61fa08bb37e50))
* **deps:** update golang:1.25.1 docker digest to ab1f5c4 ([#1684](https://github.com/grafana/tanka/issues/1684)) ([734a017](https://github.com/grafana/tanka/commit/734a017f516903dfe34771169d40fc302dab0f3b))
* **deps:** update golang:1.25.1 docker digest to bb979b2 ([#1652](https://github.com/grafana/tanka/issues/1652)) ([ea3e419](https://github.com/grafana/tanka/commit/ea3e419de023d101ba1da53034f753ae81090b89))
* **deps:** update golang:1.25.1 docker digest to d709837 ([#1689](https://github.com/grafana/tanka/issues/1689)) ([35c6ea8](https://github.com/grafana/tanka/commit/35c6ea85285a50109521b68cea0dd5a5b29edd9a))
* **deps:** update golang:1.25.3 docker digest to 8c945d3 ([#1736](https://github.com/grafana/tanka/issues/1736)) ([374acfc](https://github.com/grafana/tanka/commit/374acfcbc2fdb1c61ed374b47f840329bd2435fc))
* **deps:** update golang:1.25.3 docker digest to bce1e7e ([#1734](https://github.com/grafana/tanka/issues/1734)) ([f7ca7b6](https://github.com/grafana/tanka/commit/f7ca7b6d9a8db937f1111b03cc33fe04a8ea3389))
* **deps:** update pnpm to v10.16.1 ([#1656](https://github.com/grafana/tanka/issues/1656)) ([ee19fb7](https://github.com/grafana/tanka/commit/ee19fb76c07c4a57663a4954e4b74e6cdb18f02b))
* **deps:** update pnpm to v10.17.0 ([#1667](https://github.com/grafana/tanka/issues/1667)) ([270ac4e](https://github.com/grafana/tanka/commit/270ac4e6edce0f18f553a31a90f4f27215d14631))
* **deps:** update pnpm to v10.17.1 ([#1676](https://github.com/grafana/tanka/issues/1676)) ([bc59e93](https://github.com/grafana/tanka/commit/bc59e93177a3b1ebcbeb7b2e5bb5ddd43a01b590))
* **deps:** update pnpm to v10.18.0 ([#1703](https://github.com/grafana/tanka/issues/1703)) ([71e7b44](https://github.com/grafana/tanka/commit/71e7b44a304d3659b18c2bfd7505ca7dcf171967))
* **deps:** update pnpm to v10.18.2 ([#1716](https://github.com/grafana/tanka/issues/1716)) ([8e3903a](https://github.com/grafana/tanka/commit/8e3903a15176cf7221d5b9a7f59c5f964ca3c742))
* **deps:** update pnpm to v10.18.3 ([#1726](https://github.com/grafana/tanka/issues/1726)) ([1cfc029](https://github.com/grafana/tanka/commit/1cfc029de3732d66908eefb17667570361b291fd))
* **deps:** update pnpm/action-setup action to v4.2.0 ([#1718](https://github.com/grafana/tanka/issues/1718)) ([3a02cf4](https://github.com/grafana/tanka/commit/3a02cf4775f52d57eca213dc04996688bfc50c68))
* **deps:** update renovatebot/github-action action to v43.0.12 ([#1664](https://github.com/grafana/tanka/issues/1664)) ([6a43f34](https://github.com/grafana/tanka/commit/6a43f34306dd60f803e6cf3596e8ac9ec7c487d9))
* **deps:** update renovatebot/github-action action to v43.0.13 ([#1671](https://github.com/grafana/tanka/issues/1671)) ([6d0f28c](https://github.com/grafana/tanka/commit/6d0f28c6d9ba4efb20f711337cdc32e5cb709877))
* **deps:** update renovatebot/github-action action to v43.0.14 ([#1685](https://github.com/grafana/tanka/issues/1685)) ([0247548](https://github.com/grafana/tanka/commit/02475486bc2e6c9480e3456a04987c90d1689a4b))
* **deps:** update tailwindcss monorepo to v4.1.14 ([#1690](https://github.com/grafana/tanka/issues/1690)) ([7739514](https://github.com/grafana/tanka/commit/77395147bf2004dc5895b4bf6a6f9c071463d4e3))
* group frontend updates ([#1741](https://github.com/grafana/tanka/issues/1741)) ([af7119c](https://github.com/grafana/tanka/commit/af7119cb1089c79098dad82247140ce0b79b9886))

## [0.35.0](https://github.com/grafana/tanka/compare/v0.34.1...v0.35.0) (2025-09-10)


### 🎉 Features

* **diff:** add `list-modified-envs` flag to `tk diff` command ([#1623](https://github.com/grafana/tanka/issues/1623)) ([5033f6c](https://github.com/grafana/tanka/commit/5033f6c7e8d888fe02f18605aa6d9b676f96ca7d))


### 🐛 Bug Fixes

* **deps:** update dependency astro to v5.13.7 ([#1642](https://github.com/grafana/tanka/issues/1642)) ([510ef06](https://github.com/grafana/tanka/commit/510ef06d566f873338dcf7943507cdb996600774))
* **deps:** update kubernetes packages to v0.34.0 ([#1597](https://github.com/grafana/tanka/issues/1597)) ([8a1fd9e](https://github.com/grafana/tanka/commit/8a1fd9eb461b14b4a39ff54b0a8b08fa628dfdc3))
* **deps:** update kubernetes packages to v0.34.1 ([#1650](https://github.com/grafana/tanka/issues/1650)) ([eff301b](https://github.com/grafana/tanka/commit/eff301be82314a954b9894e43448cf7e878f3c9b))
* **deps:** update module github.com/spf13/pflag to v1.0.10 ([#1621](https://github.com/grafana/tanka/issues/1621)) ([3315d12](https://github.com/grafana/tanka/commit/3315d12135f8f59e466d49f1f99fba8adcc0a68f))
* **deps:** update module github.com/spf13/pflag to v1.0.9 ([#1607](https://github.com/grafana/tanka/issues/1607)) ([3392089](https://github.com/grafana/tanka/commit/33920893b12d14250c6389ab8776f7c9f3dd16db))
* **deps:** update module golang.org/x/sync to v0.17.0 ([#1634](https://github.com/grafana/tanka/issues/1634)) ([0bc3cb0](https://github.com/grafana/tanka/commit/0bc3cb0a5663ea6ab589ab0a6bf7f7b77f6d47d2))
* **deps:** update module golang.org/x/text to v0.29.0 ([#1640](https://github.com/grafana/tanka/issues/1640)) ([ff3f912](https://github.com/grafana/tanka/commit/ff3f91291d1a4ffd580d8e6ae37d8311d9e1cbec))
* **deps:** update module google.golang.org/grpc to v1.75.1 ([#1651](https://github.com/grafana/tanka/issues/1651)) ([ab7a126](https://github.com/grafana/tanka/commit/ab7a126e8707b12b2c8416312601e7776d0c840a))


### 🏗️ Build System

* **deps:** bump golang from `f18a072` to `f18a072` ([#1591](https://github.com/grafana/tanka/issues/1591)) ([cb12362](https://github.com/grafana/tanka/commit/cb12362afd83571be2bc3aa046ef5a0ff99f8e4f))
* **deps:** bump golang.org/x/term from 0.34.0 to 0.35.0 ([#1637](https://github.com/grafana/tanka/issues/1637)) ([ff9a8a1](https://github.com/grafana/tanka/commit/ff9a8a116f3da1295815b7b546c494bb000457d6))
* **deps:** bump renovatebot/github-action from 43.0.10 to 43.0.11 ([#1638](https://github.com/grafana/tanka/issues/1638)) ([5187ff0](https://github.com/grafana/tanka/commit/5187ff022ed28427680236be2211e81982941f5c))
* **deps:** bump the dagger-dependencies group across 1 directory with 10 updates ([#1629](https://github.com/grafana/tanka/issues/1629)) ([c7bd964](https://github.com/grafana/tanka/commit/c7bd964427d36037dbb67a64ca1c3a4dc1ebbde9))
* **deps:** bump the docs-dependencies group in /docs with 3 updates ([#1635](https://github.com/grafana/tanka/issues/1635)) ([7100552](https://github.com/grafana/tanka/commit/7100552d7bf609201479e7e479cbc71c1ff0e7db))


### 🔧 Miscellaneous Chores

* **deps:** update actions/setup-go action to v6 ([#1630](https://github.com/grafana/tanka/issues/1630)) ([e968765](https://github.com/grafana/tanka/commit/e9687659156043d4afb7c5393e724beecd84cac1))
* **deps:** update actions/setup-node action to v5 ([#1631](https://github.com/grafana/tanka/issues/1631)) ([88954e5](https://github.com/grafana/tanka/commit/88954e5208617e37cdbc504f06565e175a05307c))
* **deps:** update dependency go to v1.25.1 ([#1624](https://github.com/grafana/tanka/issues/1624)) ([fcd0058](https://github.com/grafana/tanka/commit/fcd005807d059874dede9f3043adde3d4864e7a7))
* **deps:** update dependency kubectl to v1.34.1 ([#1649](https://github.com/grafana/tanka/issues/1649)) ([8918e54](https://github.com/grafana/tanka/commit/8918e54f1ddb4632a20f4840fa4ebdc70c1ebb72))
* **deps:** update golang docker tag to v1.25.1 ([#1625](https://github.com/grafana/tanka/issues/1625)) ([2e975e5](https://github.com/grafana/tanka/commit/2e975e56baed78c27a2beefd1bd2676a2284ce87))
* **deps:** update golang:1.25.1 docker digest to 1fd7d46 ([#1648](https://github.com/grafana/tanka/issues/1648)) ([d8836d6](https://github.com/grafana/tanka/commit/d8836d6c8e6b66a54ee07a3a8ddf6891c95a7e6b))
* **deps:** update golang:1.25.1 docker digest to 76a94c4 ([#1626](https://github.com/grafana/tanka/issues/1626)) ([465d6fe](https://github.com/grafana/tanka/commit/465d6fe7c73e9d545bdaf3285d4dd65d38011dc2))
* **deps:** update golang:1.25.1 docker digest to 8919d35 ([#1643](https://github.com/grafana/tanka/issues/1643)) ([0456f9e](https://github.com/grafana/tanka/commit/0456f9ea7b25602aa639f6e0a1fa205ec21fc8c3))
* **deps:** update golang:1.25.1 docker digest to a5e935d ([#1633](https://github.com/grafana/tanka/issues/1633)) ([5352586](https://github.com/grafana/tanka/commit/53525868d5414c139e3a75ae3eb881e0aef3435f))
* **deps:** update golang:1.25.1 docker digest to b773c94 ([#1647](https://github.com/grafana/tanka/issues/1647)) ([4ed8ab3](https://github.com/grafana/tanka/commit/4ed8ab34024eb82f0f378a2cc096a908f3014b5d))
* **deps:** update golang:1.25.1 docker digest to d6bdb04 ([#1644](https://github.com/grafana/tanka/issues/1644)) ([8d9dc64](https://github.com/grafana/tanka/commit/8d9dc640da06f6e619cbb015711f582055d78c3c))
* **deps:** update golang:1.25.1-alpine docker digest to b6ed3fd ([#1627](https://github.com/grafana/tanka/issues/1627)) ([1109e36](https://github.com/grafana/tanka/commit/1109e36a8f3bf660379df6404ccdb1f7e932f62b))
* **deps:** update ncipollo/release-action action to v1.19.1 ([#1611](https://github.com/grafana/tanka/issues/1611)) ([a6398d4](https://github.com/grafana/tanka/commit/a6398d491c50450f2a5a581eecf5ac4c6733e3c4))
* **deps:** update ncipollo/release-action action to v1.20.0 ([#1620](https://github.com/grafana/tanka/issues/1620)) ([c5add51](https://github.com/grafana/tanka/commit/c5add510cb95d6b838ceb2912d14bf523e0a4d5a))
* **deps:** update pnpm to v10.15.1 ([#1609](https://github.com/grafana/tanka/issues/1609)) ([22be047](https://github.com/grafana/tanka/commit/22be0471a4c495acf6aebfc07c6c8816efd5b270))
* **deps:** update renovatebot/github-action action to v43.0.10 ([#1610](https://github.com/grafana/tanka/issues/1610)) ([9b8aae9](https://github.com/grafana/tanka/commit/9b8aae91e27c9a9e1796e41220bf1985c0979487))
* disable otel updates within the dagger module ([#1646](https://github.com/grafana/tanka/issues/1646)) ([bb64868](https://github.com/grafana/tanka/commit/bb64868fa39bd77b5563be213bb8197955a855b6))
* parallel manifest rendering ([#1628](https://github.com/grafana/tanka/issues/1628)) ([f928ee5](https://github.com/grafana/tanka/commit/f928ee51f7d8d733bfa2cb85bfd64176e4f29066))
* remove dependabot configuration ([#1645](https://github.com/grafana/tanka/issues/1645)) ([f94f26c](https://github.com/grafana/tanka/commit/f94f26cf58f2ff06cd914c76632e912af995a392))
* update otel dependencies to 1.38 ([#1619](https://github.com/grafana/tanka/issues/1619)) ([8bc7024](https://github.com/grafana/tanka/commit/8bc7024766171fd44cbeeb2878c31172d3e092db))

## [0.34.1](https://github.com/grafana/tanka/compare/v0.34.0...v0.34.1) (2025-09-01)


### 🐛 Bug Fixes

* **deps:** update dependency astro to v5.13.5 ([#1600](https://github.com/grafana/tanka/issues/1600)) ([d3eb55e](https://github.com/grafana/tanka/commit/d3eb55e3a647e31f76a3db188edf201b2b696970))
* **deps:** update module github.com/spf13/pflag to v1.0.8 ([#1603](https://github.com/grafana/tanka/issues/1603)) ([4a2314f](https://github.com/grafana/tanka/commit/4a2314ffdfe7a791e7f0c57c3c1ed15ff7d23fe9))
* remove debug print of carrier in otel.go ([#1606](https://github.com/grafana/tanka/issues/1606)) ([4a6d929](https://github.com/grafana/tanka/commit/4a6d9295d229c6fdd79022102e6c0e6c9b2b2395))


### 🔧 Miscellaneous Chores

* **deps:** update dagger/dagger-for-github action to v8.1.0 ([#1601](https://github.com/grafana/tanka/issues/1601)) ([ad9a3d1](https://github.com/grafana/tanka/commit/ad9a3d1d075d0ff7e0b2c1dc512b493ec055f651))

## [0.34.0](https://github.com/grafana/tanka/compare/v0.33.0...v0.34.0) (2025-08-29)


### 🎉 Features

* add OpenTelemetry tracing support ([#1598](https://github.com/grafana/tanka/issues/1598)) ([9707927](https://github.com/grafana/tanka/commit/97079276a717a3f7beb1602197e212d26a6751d1))
* support `TANKA_DANGEROUS_ALLOW_REDIRECT` env variable ([#1582](https://github.com/grafana/tanka/issues/1582)) ([42750e9](https://github.com/grafana/tanka/commit/42750e9ea8f270fdece38876b90251a185532591))


### 🐛 Bug Fixes

* **deps:** update dependency astro to v5.13.2 [security] ([#1568](https://github.com/grafana/tanka/issues/1568)) ([3b381c2](https://github.com/grafana/tanka/commit/3b381c2512bc1067a20ef4bea83693c9fd90383a))
* **deps:** update dependency astro to v5.13.4 ([#1594](https://github.com/grafana/tanka/issues/1594)) ([be783c7](https://github.com/grafana/tanka/commit/be783c7bc72e3fabc9a725ee15571d9272320f75))
* **deps:** update dependency typescript to ^5.9.2 ([#1543](https://github.com/grafana/tanka/issues/1543)) ([b008238](https://github.com/grafana/tanka/commit/b00823891dc8cc4214faf32f3eebe402da791001))
* **deps:** update k8s.io/utils digest to 0af2bda ([#1572](https://github.com/grafana/tanka/issues/1572)) ([d12a2be](https://github.com/grafana/tanka/commit/d12a2be848a248e939fd1c125585f82899845260))
* **deps:** update kubernetes packages to v0.33.4 ([#1563](https://github.com/grafana/tanka/issues/1563)) ([40e2724](https://github.com/grafana/tanka/commit/40e272470fafb69bea77721577df0ba857b6c6bb))
* **deps:** update module github.com/stretchr/testify to v1.11.0 ([#1585](https://github.com/grafana/tanka/issues/1585)) ([9df78f6](https://github.com/grafana/tanka/commit/9df78f60a12f7d20cd65331972010bfacf2b8347))
* **deps:** update module github.com/stretchr/testify to v1.11.1 ([#1595](https://github.com/grafana/tanka/issues/1595)) ([e4f5077](https://github.com/grafana/tanka/commit/e4f5077ea150a2cc5b2223ef5016f4ae6dffaa1c))
* **deps:** update module go.opentelemetry.io/proto/otlp to v1.7.1 ([#1541](https://github.com/grafana/tanka/issues/1541)) ([9192382](https://github.com/grafana/tanka/commit/91923828d23c9ad274305ef005faae7f1a5f37cf))
* **deps:** update module google.golang.org/grpc to v1.75.0 ([#1581](https://github.com/grafana/tanka/issues/1581)) ([b966c2c](https://github.com/grafana/tanka/commit/b966c2c0ece1dd522c14260d7e3899085460c255))
* **deps:** update tailwindcss monorepo to v4.1.12 ([#1564](https://github.com/grafana/tanka/issues/1564)) ([0da537b](https://github.com/grafana/tanka/commit/0da537bae0fac1bd57466ad6e8573c7fe2d60f3d))
* **setup-goversion:** fix string manipulation to exclude unwanted strings and chars ([#1561](https://github.com/grafana/tanka/issues/1561)) ([c72740b](https://github.com/grafana/tanka/commit/c72740ba9dc10fa08273aa0799977136556ea078))


### 📝 Documentation

* fix k-lib usage ([#1524](https://github.com/grafana/tanka/issues/1524)) ([997ca97](https://github.com/grafana/tanka/commit/997ca97b42237d5d5bdf7dc3e85f1fc5832e435f))


### 🏗️ Build System

* **deps:** bump @astrojs/starlight ([ca9346b](https://github.com/grafana/tanka/commit/ca9346b1f8faed649a9150e49e54fba788060613))
* **deps:** bump @astrojs/starlight from 0.34.4 to 0.34.5 in /docs ([#1511](https://github.com/grafana/tanka/issues/1511)) ([ca9346b](https://github.com/grafana/tanka/commit/ca9346b1f8faed649a9150e49e54fba788060613))
* **deps:** bump actions/create-github-app-token from 2.0.6 to 2.1.0 ([#1558](https://github.com/grafana/tanka/issues/1558)) ([a78b0df](https://github.com/grafana/tanka/commit/a78b0df80cd3489ea653b0ac3789e6f2cb083339))
* **deps:** bump astro in /docs in the docs-dependencies group ([750b1c9](https://github.com/grafana/tanka/commit/750b1c9d457a39321872177bdda91ad9bad4ea5e))
* **deps:** bump astro to 5.13.3 in /docs ([#1592](https://github.com/grafana/tanka/issues/1592)) ([750b1c9](https://github.com/grafana/tanka/commit/750b1c9d457a39321872177bdda91ad9bad4ea5e))
* **deps:** bump github.com/spf13/pflag from 1.0.6 to 1.0.7 ([#1520](https://github.com/grafana/tanka/issues/1520)) ([989d8f8](https://github.com/grafana/tanka/commit/989d8f81eb63d04884ae9d5a6d85982c1aee791e))
* **deps:** bump github.com/stretchr/testify ([70846ab](https://github.com/grafana/tanka/commit/70846abad8624575059293b1130bf14366c80bd8))
* **deps:** bump github.com/stretchr/testify from 1.10.0 to 1.11.0 ([#1589](https://github.com/grafana/tanka/issues/1589)) ([6c7ecec](https://github.com/grafana/tanka/commit/6c7ececc2494b7d31c126b1732b3d32d3f1082ac))
* **deps:** bump github.com/stretchr/testify to 1.11.0 in /acceptance-tests ([#1590](https://github.com/grafana/tanka/issues/1590)) ([70846ab](https://github.com/grafana/tanka/commit/70846abad8624575059293b1130bf14366c80bd8))
* **deps:** bump golang from 1.24.5 to 1.24.6 ([4d25565](https://github.com/grafana/tanka/commit/4d255658edee6e0956f820280264c1468a401f33))
* **deps:** bump golang from 1.24.5 to 1.25.0 ([#1552](https://github.com/grafana/tanka/issues/1552)) ([4d25565](https://github.com/grafana/tanka/commit/4d255658edee6e0956f820280264c1468a401f33))
* **deps:** bump golang.org/x/sync ([8c70a87](https://github.com/grafana/tanka/commit/8c70a872e6bb05ee0ca2bce82b2a095714303a3f))
* **deps:** bump golang.org/x/sync from 0.15.0 to 0.16.0 in /dagger ([#1514](https://github.com/grafana/tanka/issues/1514)) ([8c70a87](https://github.com/grafana/tanka/commit/8c70a872e6bb05ee0ca2bce82b2a095714303a3f))
* **deps:** bump golang.org/x/term from 0.32.0 to 0.33.0 ([#1512](https://github.com/grafana/tanka/issues/1512)) ([8ede85c](https://github.com/grafana/tanka/commit/8ede85c8b169e95b144b8ee6d4b2cc75c9bbc130))
* **deps:** bump golang.org/x/term from 0.33.0 to 0.34.0 ([#1554](https://github.com/grafana/tanka/issues/1554)) ([333ffe5](https://github.com/grafana/tanka/commit/333ffe5fc40c02cb8b3be1641e623c87bd726174))
* **deps:** bump golang.org/x/text from 0.26.0 to 0.27.0 ([#1515](https://github.com/grafana/tanka/issues/1515)) ([704a294](https://github.com/grafana/tanka/commit/704a294eaafb5f67acb3bb161067a897e53e4e53))
* **deps:** bump golang.org/x/text from 0.27.0 to 0.28.0 ([#1555](https://github.com/grafana/tanka/issues/1555)) ([89c6bc3](https://github.com/grafana/tanka/commit/89c6bc326c83219e36e0b9732c0aedb3ed40b0bc))
* **deps:** bump k8s.io/apimachinery from 0.33.2 to 0.33.3 ([#1519](https://github.com/grafana/tanka/issues/1519)) ([2dd6ac2](https://github.com/grafana/tanka/commit/2dd6ac23d69bed79ab965b7721d562246c286bd4))
* **deps:** bump ncipollo/release-action from 1.16.0 to 1.18.0 ([#1496](https://github.com/grafana/tanka/issues/1496)) ([f7a0748](https://github.com/grafana/tanka/commit/f7a07480fcc76bad8171917f1483d5e0b1c0755e))
* **deps:** bump renovatebot/github-action from 43.0.1 to 43.0.2 ([#1497](https://github.com/grafana/tanka/issues/1497)) ([b054a60](https://github.com/grafana/tanka/commit/b054a6098470e4670507bfd764e845e3b4b0e042))
* **deps:** bump renovatebot/github-action from 43.0.2 to 43.0.3 ([#1513](https://github.com/grafana/tanka/issues/1513)) ([c553a8a](https://github.com/grafana/tanka/commit/c553a8a0c542b880354132b9e181dd7b374a15a9))
* **deps:** bump renovatebot/github-action from 43.0.3 to 43.0.4 ([#1522](https://github.com/grafana/tanka/issues/1522)) ([d029c30](https://github.com/grafana/tanka/commit/d029c305624f8b9e5e496f4edc13258686324da3))
* **deps:** bump renovatebot/github-action from 43.0.4 to 43.0.5 ([#1525](https://github.com/grafana/tanka/issues/1525)) ([bc96c1d](https://github.com/grafana/tanka/commit/bc96c1d2978edfbf433573ce9528ba05836fcd4c))
* **deps:** bump renovatebot/github-action from 43.0.5 to 43.0.7 ([#1557](https://github.com/grafana/tanka/issues/1557)) ([69b9ee8](https://github.com/grafana/tanka/commit/69b9ee8045689998ae2c2d40879eecbdf83464d0))
* **deps:** bump renovatebot/github-action from 43.0.8 to 43.0.9 ([#1587](https://github.com/grafana/tanka/issues/1587)) ([40dc31f](https://github.com/grafana/tanka/commit/40dc31ffb08d001d8abeee4cdce4af17a789f0e9))
* **deps:** bump rossjrw/pr-preview-action from 1.6.1 to 1.6.2 ([#1502](https://github.com/grafana/tanka/issues/1502)) ([dfdec7f](https://github.com/grafana/tanka/commit/dfdec7f0ec15e4c47b1e898db2f1a6cc860de083))
* **deps:** bump sigs.k8s.io/yaml ([1c81a59](https://github.com/grafana/tanka/commit/1c81a597b033e620bb2b41d4ce29dfe13e692ec2))
* **deps:** bump sigs.k8s.io/yaml ([d59463e](https://github.com/grafana/tanka/commit/d59463ee3a812f8a68404ebaeee32f2bb14e74d9))
* **deps:** bump sigs.k8s.io/yaml from 1.4.0 to 1.5.0 ([#1500](https://github.com/grafana/tanka/issues/1500)) ([e6cf4e2](https://github.com/grafana/tanka/commit/e6cf4e20599f9007574d186016b72f6acb969b25))
* **deps:** bump sigs.k8s.io/yaml from 1.4.0 to 1.5.0 in /acceptance-tests ([#1499](https://github.com/grafana/tanka/issues/1499)) ([d59463e](https://github.com/grafana/tanka/commit/d59463ee3a812f8a68404ebaeee32f2bb14e74d9))
* **deps:** bump sigs.k8s.io/yaml from 1.5.0 to 1.6.0 ([#1528](https://github.com/grafana/tanka/issues/1528)) ([df800a9](https://github.com/grafana/tanka/commit/df800a9e7f764128ff8b5735e563196eeb2c7f47))
* **deps:** bump sigs.k8s.io/yaml to1.6.0 in /acceptance-tests ([#1527](https://github.com/grafana/tanka/issues/1527)) ([1c81a59](https://github.com/grafana/tanka/commit/1c81a597b033e620bb2b41d4ce29dfe13e692ec2))
* **deps:** bump the acceptance-tests-dependencies group ([b2bbb72](https://github.com/grafana/tanka/commit/b2bbb7289d7d4c78a4d35b6230176e037e493384))
* **deps:** bump the acceptance-tests-dependencies group in acceptance-tests with 2 updates ([#1518](https://github.com/grafana/tanka/issues/1518)) ([b2bbb72](https://github.com/grafana/tanka/commit/b2bbb7289d7d4c78a4d35b6230176e037e493384))
* **deps:** bump the dagger-dependencies group ([367b677](https://github.com/grafana/tanka/commit/367b6772efe714bccf4d45c9d7f404dece9d191d))
* **deps:** bump the dagger-dependencies group in /dagger with 11 updates ([#1498](https://github.com/grafana/tanka/issues/1498)) ([d09427e](https://github.com/grafana/tanka/commit/d09427e8468da85eb2338fb6021b31e9f0d61fbc))
* **deps:** bump the dagger-dependencies group in /dagger with 2 updates ([#1529](https://github.com/grafana/tanka/issues/1529)) ([367b677](https://github.com/grafana/tanka/commit/367b6772efe714bccf4d45c9d7f404dece9d191d))
* **deps:** bump the docs-dependencies group in /docs with 2 updates ([#1501](https://github.com/grafana/tanka/issues/1501)) ([88010cf](https://github.com/grafana/tanka/commit/88010cfe8b256ac30b6cad32fea16f1cffd85a6e))
* **deps:** bump the docs-dependencies group in /docs with 2 updates ([#1526](https://github.com/grafana/tanka/issues/1526)) ([17cf293](https://github.com/grafana/tanka/commit/17cf29324b9a24c7da95668bb9981f3f802fca7d))
* **deps:** bump the docs-dependencies group in /docs with 2 updates ([#1546](https://github.com/grafana/tanka/issues/1546)) ([045ae32](https://github.com/grafana/tanka/commit/045ae320ea7b6f6dfcb60e829134438d7d960cc4))
* **deps:** bump the docs-dependencies group in /docs with 2 updates ([#1556](https://github.com/grafana/tanka/issues/1556)) ([dd97c55](https://github.com/grafana/tanka/commit/dd97c55105d02f541df7d190e1920cc89a2dcd3a))
* **deps:** bump the docs-dependencies group in /docs with 3 updates ([#1521](https://github.com/grafana/tanka/issues/1521)) ([f8fb6d3](https://github.com/grafana/tanka/commit/f8fb6d359cebce4eb329f3b032a4c762d595363f))
* **deps:** bump the docs-dependencies group in /docs with 5 updates ([#1495](https://github.com/grafana/tanka/issues/1495)) ([09946fd](https://github.com/grafana/tanka/commit/09946fd5c3dc4491d63530579801280a7c579220))


### 🔧 Miscellaneous Chores

* **deps:** pin dependencies ([#1532](https://github.com/grafana/tanka/issues/1532)) ([47082b8](https://github.com/grafana/tanka/commit/47082b84f0fda9756a8de519960887f0461936e4))
* **deps:** update actions/cache action to v4.2.4 ([#1550](https://github.com/grafana/tanka/issues/1550)) ([e06912b](https://github.com/grafana/tanka/commit/e06912b27e51bf1551cc9162f202f0f0f2482d7c))
* **deps:** update actions/checkout action to v4.3.0 ([#1565](https://github.com/grafana/tanka/issues/1565)) ([8144f86](https://github.com/grafana/tanka/commit/8144f867a1c122190d37c497730d1d40f6dae05a))
* **deps:** update actions/checkout action to v5 ([#1586](https://github.com/grafana/tanka/issues/1586)) ([d8757cd](https://github.com/grafana/tanka/commit/d8757cd174aa335eab5f48cecc11b5fe3b267237))
* **deps:** update actions/create-github-app-token action to v2.1.1 ([#1573](https://github.com/grafana/tanka/issues/1573)) ([cbd727a](https://github.com/grafana/tanka/commit/cbd727a49ee6674336852f589a9ba6de8693dc98))
* **deps:** update actions/download-artifact action to v5 ([#1547](https://github.com/grafana/tanka/issues/1547)) ([7096802](https://github.com/grafana/tanka/commit/70968029c5c6202603245ade7f17841c228eb519))
* **deps:** update actions/setup-go action to v5.5.0 ([#1534](https://github.com/grafana/tanka/issues/1534)) ([beeb921](https://github.com/grafana/tanka/commit/beeb9217ffc5c28c3d5cbd0cfc1af1cb8f828dd2))
* **deps:** update azure/setup-helm action to v4.3.1 ([#1574](https://github.com/grafana/tanka/issues/1574)) ([f75b9ad](https://github.com/grafana/tanka/commit/f75b9ad9bca0e9fd0de1aeb8184c8252cec3a181))
* **deps:** update dependency @types/node to v24.0.12 ([#1506](https://github.com/grafana/tanka/issues/1506)) ([bb989fc](https://github.com/grafana/tanka/commit/bb989fce59c295d884d3a0fd3b277d81a06a1f68))
* **deps:** update dependency @types/node to v24.0.13 ([#1510](https://github.com/grafana/tanka/issues/1510)) ([dddb355](https://github.com/grafana/tanka/commit/dddb355f0cbca166dd68735a193f5d8181e0f995))
* **deps:** update dependency @types/node to v24.3.0 ([#1576](https://github.com/grafana/tanka/issues/1576)) ([8d27649](https://github.com/grafana/tanka/commit/8d2764947248581cb0d0371c9fa55a6bddaf9857))
* **deps:** update dependency go to v1.24.4 ([#1504](https://github.com/grafana/tanka/issues/1504)) ([63f4bd7](https://github.com/grafana/tanka/commit/63f4bd7dcab7157d1a145aca76cf956b398e9eb8))
* **deps:** update dependency go to v1.24.5 ([#1507](https://github.com/grafana/tanka/issues/1507)) ([1260749](https://github.com/grafana/tanka/commit/1260749040499a4f5aca507d6e328f56ffc38ca7))
* **deps:** update dependency go to v1.24.6 ([#1548](https://github.com/grafana/tanka/issues/1548)) ([5c70662](https://github.com/grafana/tanka/commit/5c70662f3009e7cac0846cac38c2b6406fe94af0))
* **deps:** update dependency go to v1.25.0 ([#1577](https://github.com/grafana/tanka/issues/1577)) ([e270383](https://github.com/grafana/tanka/commit/e270383f5132c1f941e847b311f4ecb985ba4780))
* **deps:** update dependency helm to v3.18.4 ([#1505](https://github.com/grafana/tanka/issues/1505)) ([6f689e3](https://github.com/grafana/tanka/commit/6f689e3a72efcf636a6e4279cb00c042c02176ed))
* **deps:** update dependency helm to v3.18.5 ([#1562](https://github.com/grafana/tanka/issues/1562)) ([8182ce0](https://github.com/grafana/tanka/commit/8182ce0022524ac467753264ba4293bb35f30cfa))
* **deps:** update dependency helm to v3.18.6 ([#1567](https://github.com/grafana/tanka/issues/1567)) ([7bd5bbb](https://github.com/grafana/tanka/commit/7bd5bbb2252c1b2ddb84c557f43242309f8584cc))
* **deps:** update dependency kubectl to v1.33.3 ([#1516](https://github.com/grafana/tanka/issues/1516)) ([b5b6d72](https://github.com/grafana/tanka/commit/b5b6d723ef09003ed5807688ef65223d8d8d2ec2))
* **deps:** update dependency kubectl to v1.33.4 ([#1560](https://github.com/grafana/tanka/issues/1560)) ([bf90224](https://github.com/grafana/tanka/commit/bf902249d27e99ab266cf530fe30cefff90356cf))
* **deps:** update dependency kubectl to v1.34.0 ([#1596](https://github.com/grafana/tanka/issues/1596)) ([e08ead5](https://github.com/grafana/tanka/commit/e08ead538ecfa416fc089a1ac2aa3abf294b762e))
* **deps:** update dependency kustomize to v5.7.0 ([#1493](https://github.com/grafana/tanka/issues/1493)) ([d1af250](https://github.com/grafana/tanka/commit/d1af25043d8b38d3c9cd002b6555d64ae889a371))
* **deps:** update dependency kustomize to v5.7.1 ([#1523](https://github.com/grafana/tanka/issues/1523)) ([b75931e](https://github.com/grafana/tanka/commit/b75931e3a71cc46c5e311336e19d520549f4c017))
* **deps:** update dependency sharp to v0.34.3 ([#1508](https://github.com/grafana/tanka/issues/1508)) ([8e79042](https://github.com/grafana/tanka/commit/8e79042c089408309e548b13a7af1d271392d822))
* **deps:** update docker/metadata-action action to v5.8.0 ([#1544](https://github.com/grafana/tanka/issues/1544)) ([8c9967b](https://github.com/grafana/tanka/commit/8c9967b73681df43fc830e988b85c6adfc9bb9eb))
* **deps:** update golang docker tag to v1.24.5 ([#1509](https://github.com/grafana/tanka/issues/1509)) ([6a5c559](https://github.com/grafana/tanka/commit/6a5c55958370b243d984156bfddf81cf35d95c93))
* **deps:** update golang docker tag to v1.25.0 ([#1549](https://github.com/grafana/tanka/issues/1549)) ([7adb868](https://github.com/grafana/tanka/commit/7adb868585979803b1ec6557201c59d6d7b801b5))
* **deps:** update golang:1.25.0 docker digest to 5502b0e ([#1583](https://github.com/grafana/tanka/issues/1583)) ([e55d6ff](https://github.com/grafana/tanka/commit/e55d6ff5f838d0f7cdf4e824805296388afadd9c))
* **deps:** update golang:1.25.0 docker digest to 91e2cd4 ([#1569](https://github.com/grafana/tanka/issues/1569)) ([e873c0f](https://github.com/grafana/tanka/commit/e873c0fa67452f94074d5438e80bb4a0de97aa75))
* **deps:** update golang:1.25.0-alpine docker digest to f18a072 ([#1570](https://github.com/grafana/tanka/issues/1570)) ([3a5c518](https://github.com/grafana/tanka/commit/3a5c51840804cd674b6afd7af519829ac9f45a45))
* **deps:** update googleapis/release-please-action action to v4.3.0 ([#1578](https://github.com/grafana/tanka/issues/1578)) ([56578af](https://github.com/grafana/tanka/commit/56578af179648e1d1681d7aa66d77ec04e6b046a))
* **deps:** update grafana/shared-workflows/dockerhub-login action to v1.0.2 ([#1533](https://github.com/grafana/tanka/issues/1533)) ([4eeb9ec](https://github.com/grafana/tanka/commit/4eeb9ec55c8ebca7a4ccd87f39e0e9196886ca63))
* **deps:** update grafana/shared-workflows/get-vault-secrets action to v1.2.1 ([#1535](https://github.com/grafana/tanka/issues/1535)) ([4caf6a5](https://github.com/grafana/tanka/commit/4caf6a5f21b524fbc6b581ad7b3aefcc0e1e2041))
* **deps:** update grafana/shared-workflows/get-vault-secrets action to v1.3.0 ([#1579](https://github.com/grafana/tanka/issues/1579)) ([139b4ca](https://github.com/grafana/tanka/commit/139b4caaf320928bf8b975a91435548a342cb3c3))
* **deps:** update grafana/shared-workflows/lint-pr-title action to v1.2.0 ([#1537](https://github.com/grafana/tanka/issues/1537)) ([0c77a14](https://github.com/grafana/tanka/commit/0c77a146dbe6c299281f0fc0eafebbd4a9d08f73))
* **deps:** update k8s.io/utils digest to 4c0f3b2 ([#1503](https://github.com/grafana/tanka/issues/1503)) ([c083023](https://github.com/grafana/tanka/commit/c0830235fcba635d43a3f21891fcadae68c4fefd))
* **deps:** update pnpm to v10 [security] ([#1531](https://github.com/grafana/tanka/issues/1531)) ([dbdf9d3](https://github.com/grafana/tanka/commit/dbdf9d3318c1d9cf2e5ee2ca0b6161d28b8a8b48))
* **deps:** update pnpm to v10.14.0 ([#1542](https://github.com/grafana/tanka/issues/1542)) ([7ce35fe](https://github.com/grafana/tanka/commit/7ce35fe5afa951cf5356441df73e6fdc2613927e))
* **deps:** update pnpm to v10.15.0 ([#1580](https://github.com/grafana/tanka/issues/1580)) ([6cec1e9](https://github.com/grafana/tanka/commit/6cec1e953a00d715c4f5a82c9081df2dfa2143a9))
* **deps:** update renovatebot/github-action action to v43.0.7 ([#1551](https://github.com/grafana/tanka/issues/1551)) ([ae73eca](https://github.com/grafana/tanka/commit/ae73eca6cd7df03ef2fe183dc001e0cd6cf27176))
* **deps:** update renovatebot/github-action action to v43.0.8 ([#1575](https://github.com/grafana/tanka/issues/1575)) ([b426691](https://github.com/grafana/tanka/commit/b4266918657ba0dd6c7cb0a78e6bfc532f65c3d1))
* **deps:** update renovatebot/github-action action to v43.0.9 ([#1584](https://github.com/grafana/tanka/issues/1584)) ([cfff6ee](https://github.com/grafana/tanka/commit/cfff6ee1b5bec14c58e577e135906ca0f99bbac7))

## [0.33.0](https://github.com/grafana/tanka/compare/v0.32.0...v0.33.0) (2025-06-25)


### 🎉 Features

* **jsonnet lib:** add function to find transitive importers ([#1464](https://github.com/grafana/tanka/issues/1464)) ([fa219d3](https://github.com/grafana/tanka/commit/fa219d35d24f14acdb86fc9954b26d17f0865ac7))


### 🏗️ Build System

* **deps:** bump actions/create-github-app-token from 2.0.2 to 2.0.6 ([#1446](https://github.com/grafana/tanka/issues/1446)) ([47892f0](https://github.com/grafana/tanka/commit/47892f02dda7aeffdff3e7088bb545cd6b791f12))
* **deps:** bump actions/download-artifact from 4.2.1 to 4.3.0 ([#1438](https://github.com/grafana/tanka/issues/1438)) ([cd1123d](https://github.com/grafana/tanka/commit/cd1123d164289be5666155372252bff2ca2015fb))
* **deps:** bump alpine from 3.21 to 3.22 ([#1469](https://github.com/grafana/tanka/issues/1469)) ([7a918ba](https://github.com/grafana/tanka/commit/7a918baf52c4a4a7bff77f1172a278cbd4b1f6e0))
* **deps:** bump docker/build-push-action from 6.15.0 to 6.16.0 ([#1437](https://github.com/grafana/tanka/issues/1437)) ([a08234f](https://github.com/grafana/tanka/commit/a08234feafd4da3c2fde4dd77baaa8aa85707817))
* **deps:** bump docker/build-push-action from 6.16.0 to 6.17.0 ([#1462](https://github.com/grafana/tanka/issues/1462)) ([b176e7e](https://github.com/grafana/tanka/commit/b176e7ef511ae88d5216c0e38a345837834b9e72))
* **deps:** bump docker/build-push-action from 6.17.0 to 6.18.0 ([#1472](https://github.com/grafana/tanka/issues/1472)) ([664d712](https://github.com/grafana/tanka/commit/664d712315f2a3651daf78eea839b9f55094a264))
* **deps:** bump docker/setup-buildx-action from 3.10.0 to 3.11.1 ([#1485](https://github.com/grafana/tanka/issues/1485)) ([af014ab](https://github.com/grafana/tanka/commit/af014abe95d1dcb88a72ff06ba0af11bb0a101b0))
* **deps:** bump github.com/99designs/gqlgen ([e06239b](https://github.com/grafana/tanka/commit/e06239bd160f6250665a33e92957a53c0673e077))
* **deps:** bump github.com/99designs/gqlgen from 0.17.74 to 0.17.75 in /dagger ([#1488](https://github.com/grafana/tanka/issues/1488)) ([e06239b](https://github.com/grafana/tanka/commit/e06239bd160f6250665a33e92957a53c0673e077))
* **deps:** bump github.com/google/go-jsonnet from 0.20.0 to 0.21.0 ([#1449](https://github.com/grafana/tanka/issues/1449)) ([ff44275](https://github.com/grafana/tanka/commit/ff442751bc61ca7126c2b74e1749d3e1e258a71e))
* **deps:** bump github.com/vektah/gqlparser/v2 ([866326a](https://github.com/grafana/tanka/commit/866326abd04570416cbe13bfd29506c28fffcd94))
* **deps:** bump github.com/vektah/gqlparser/v2 from 2.5.27 to 2.5.28 ([#1480](https://github.com/grafana/tanka/issues/1480)) ([866326a](https://github.com/grafana/tanka/commit/866326abd04570416cbe13bfd29506c28fffcd94))
* **deps:** bump golang from 1.24.2 to 1.24.3 ([#1454](https://github.com/grafana/tanka/issues/1454)) ([f14153a](https://github.com/grafana/tanka/commit/f14153aca5762c98178edf5b31247e8f61c19011))
* **deps:** bump golang from 1.24.3 to 1.24.4 ([#1476](https://github.com/grafana/tanka/issues/1476)) ([c043bf0](https://github.com/grafana/tanka/commit/c043bf026196c814f5f01e2328f94bf1c11718e5))
* **deps:** bump golang.org/x/term from 0.31.0 to 0.32.0 ([#1450](https://github.com/grafana/tanka/issues/1450)) ([5a70656](https://github.com/grafana/tanka/commit/5a70656863ad6bc863bd488debebf394b4e415ba))
* **deps:** bump golang.org/x/text from 0.24.0 to 0.25.0 ([#1451](https://github.com/grafana/tanka/issues/1451)) ([8136dc5](https://github.com/grafana/tanka/commit/8136dc5e00f3bd2c9923648bea9b88a6e2b145a2))
* **deps:** bump golang.org/x/text from 0.25.0 to 0.26.0 ([#1475](https://github.com/grafana/tanka/issues/1475)) ([940c4d3](https://github.com/grafana/tanka/commit/940c4d37b9d888c7868e6d07120a9aa8bf9a4f83))
* **deps:** bump k8s.io/apimachinery from 0.32.3 to 0.33.0 ([#1440](https://github.com/grafana/tanka/issues/1440)) ([0a97be9](https://github.com/grafana/tanka/commit/0a97be99be9d62ab43932fe28c41b398b9107088))
* **deps:** bump k8s.io/apimachinery from 0.33.0 to 0.33.1 ([#1457](https://github.com/grafana/tanka/issues/1457)) ([2f632a7](https://github.com/grafana/tanka/commit/2f632a7d0d08ae39ef4b1f398a23c4896ce59dc9))
* **deps:** bump k8s.io/apimachinery from 0.33.1 to 0.33.2 ([#1487](https://github.com/grafana/tanka/issues/1487)) ([a0df773](https://github.com/grafana/tanka/commit/a0df7737b66a01edb57e3a64bc0e145977115f82))
* **deps:** bump renovatebot/github-action from 41.0.21 to 41.0.22 ([#1436](https://github.com/grafana/tanka/issues/1436)) ([7b1367c](https://github.com/grafana/tanka/commit/7b1367ce08ecb7cac062289c82fcecd691d63469))
* **deps:** bump renovatebot/github-action from 41.0.22 to 42.0.1 ([#1447](https://github.com/grafana/tanka/issues/1447)) ([b95f821](https://github.com/grafana/tanka/commit/b95f8211847161ec0ca6516a47eab482fb106c2e))
* **deps:** bump renovatebot/github-action from 42.0.1 to 42.0.2 ([#1453](https://github.com/grafana/tanka/issues/1453)) ([19fb364](https://github.com/grafana/tanka/commit/19fb364b8d93303b11da577e2e7d552276f3be32))
* **deps:** bump renovatebot/github-action from 42.0.2 to 42.0.3 ([#1461](https://github.com/grafana/tanka/issues/1461)) ([9a18527](https://github.com/grafana/tanka/commit/9a18527ef1e4a5e06f11ed2d157d98bc1622d202))
* **deps:** bump renovatebot/github-action from 42.0.3 to 42.0.4 ([#1470](https://github.com/grafana/tanka/issues/1470)) ([acf65e8](https://github.com/grafana/tanka/commit/acf65e8ae44f478abd09de215646518b5210d81e))
* **deps:** bump renovatebot/github-action from 42.0.4 to 42.0.5 ([#1477](https://github.com/grafana/tanka/issues/1477)) ([7c417b9](https://github.com/grafana/tanka/commit/7c417b990ada7ccd68c4bd0a252a99b9613c24ee))
* **deps:** bump renovatebot/github-action from 42.0.5 to 42.0.6 ([#1482](https://github.com/grafana/tanka/issues/1482)) ([b6228b4](https://github.com/grafana/tanka/commit/b6228b4f8b95250cb7927b8d6eedeca66e459efb))
* **deps:** bump renovatebot/github-action from 42.0.6 to 43.0.1 ([#1486](https://github.com/grafana/tanka/issues/1486)) ([162ca11](https://github.com/grafana/tanka/commit/162ca1115a80a877cb355407535ed054e71d389c))
* **deps:** bump the acceptance-tests-dependencies group ([d6fe7e9](https://github.com/grafana/tanka/commit/d6fe7e96c91332efe554ed16195802bc7eef2c7f))
* **deps:** bump the acceptance-tests-dependencies group ([#1490](https://github.com/grafana/tanka/issues/1490)) ([dacefb8](https://github.com/grafana/tanka/commit/dacefb8a59a429bde240a0029d7c7bd5d3594319))
* **deps:** bump the acceptance-tests-dependencies group in /acceptance-tests ([#1460](https://github.com/grafana/tanka/issues/1460)) ([d6fe7e9](https://github.com/grafana/tanka/commit/d6fe7e96c91332efe554ed16195802bc7eef2c7f))
* **deps:** bump the acceptance-tests-dependencies group with 2 updates ([#1435](https://github.com/grafana/tanka/issues/1435)) ([3de332b](https://github.com/grafana/tanka/commit/3de332b3558ae692ebe799e49454bca1916bdd18))
* **deps:** bump the dagger-dependencies group ([57ad0f6](https://github.com/grafana/tanka/commit/57ad0f67b739c765e1153ba731e09435bf66fda5))
* **deps:** bump the dagger-dependencies group ([2045ea2](https://github.com/grafana/tanka/commit/2045ea20e1546b452617b97b2cc2b02fc4eb95a7))
* **deps:** bump the dagger-dependencies group ([e1ebc9d](https://github.com/grafana/tanka/commit/e1ebc9d04a492d2513855404413ab12ae584943d))
* **deps:** bump the dagger-dependencies group ([23016f6](https://github.com/grafana/tanka/commit/23016f6ac6f9103abfefd35892a62a650fd6cf14))
* **deps:** bump the dagger-dependencies group ([cddd02a](https://github.com/grafana/tanka/commit/cddd02af3ca0f5e7d1ca83fc30a85df01a7d94b1))
* **deps:** bump the dagger-dependencies group in /dagger with 11 updates ([#1471](https://github.com/grafana/tanka/issues/1471)) ([2045ea2](https://github.com/grafana/tanka/commit/2045ea20e1546b452617b97b2cc2b02fc4eb95a7))
* **deps:** bump the dagger-dependencies group in /dagger with 2 updates ([#1439](https://github.com/grafana/tanka/issues/1439)) ([f505b1b](https://github.com/grafana/tanka/commit/f505b1bbf654b268e5bc16b29bf051556d4b0e47))
* **deps:** bump the dagger-dependencies group in /dagger with 2 updates ([#1445](https://github.com/grafana/tanka/issues/1445)) ([cddd02a](https://github.com/grafana/tanka/commit/cddd02af3ca0f5e7d1ca83fc30a85df01a7d94b1))
* **deps:** bump the dagger-dependencies group in /dagger with 2 updates ([#1455](https://github.com/grafana/tanka/issues/1455)) ([23016f6](https://github.com/grafana/tanka/commit/23016f6ac6f9103abfefd35892a62a650fd6cf14))
* **deps:** bump the dagger-dependencies group in /dagger with 2 updates ([#1459](https://github.com/grafana/tanka/issues/1459)) ([e1ebc9d](https://github.com/grafana/tanka/commit/e1ebc9d04a492d2513855404413ab12ae584943d))
* **deps:** bump the dagger-dependencies group in /dagger with 3 updates ([#1478](https://github.com/grafana/tanka/issues/1478)) ([57ad0f6](https://github.com/grafana/tanka/commit/57ad0f67b739c765e1153ba731e09435bf66fda5))
* **deps:** bump the docs-dependencies group in /docs with 3 updates ([#1434](https://github.com/grafana/tanka/issues/1434)) ([979d796](https://github.com/grafana/tanka/commit/979d796805adea4b7b4525aac96ecf9ce897bcc9))
* **deps:** bump the docs-dependencies group in /docs with 3 updates ([#1474](https://github.com/grafana/tanka/issues/1474)) ([a718ef3](https://github.com/grafana/tanka/commit/a718ef3d2d87de1e7ae39260345a06b2d8252670))
* **deps:** bump the docs-dependencies group in /docs with 3 updates ([#1489](https://github.com/grafana/tanka/issues/1489)) ([543670a](https://github.com/grafana/tanka/commit/543670a8ad496273f2d0a9b70180d0274418a938))
* **deps:** bump the docs-dependencies group in /docs with 4 updates ([#1444](https://github.com/grafana/tanka/issues/1444)) ([d021aca](https://github.com/grafana/tanka/commit/d021acafd4fd6648862a2b6c669a6d6efdfb7f51))
* **deps:** bump the docs-dependencies group in /docs with 4 updates ([#1458](https://github.com/grafana/tanka/issues/1458)) ([3766943](https://github.com/grafana/tanka/commit/3766943f4fa12468282934676b3970df16751cdd))
* **deps:** bump the docs-dependencies group in /docs with 5 updates ([#1452](https://github.com/grafana/tanka/issues/1452)) ([45c21f2](https://github.com/grafana/tanka/commit/45c21f2c72bf5d95ad714b1cac5f092ee2cb81fb))
* **deps:** bump the docs-dependencies group in /docs with 5 updates ([#1468](https://github.com/grafana/tanka/issues/1468)) ([ba6bd90](https://github.com/grafana/tanka/commit/ba6bd90f46ad1c6eb40abe27275cc418976d9bc2))
* **deps:** bump the docs-dependencies group in /docs with 5 updates ([#1481](https://github.com/grafana/tanka/issues/1481)) ([d34903e](https://github.com/grafana/tanka/commit/d34903e477db5ebd69328c29c309e380df8f8b89))


### 🤖 Continuous Integration

* apply zizmor findings ([#1441](https://github.com/grafana/tanka/issues/1441)) ([0cbb9b6](https://github.com/grafana/tanka/commit/0cbb9b62a8456d47ff61ab0903352d66c772e7c3))
* escape docker output ([#1443](https://github.com/grafana/tanka/issues/1443)) ([c7f0cd3](https://github.com/grafana/tanka/commit/c7f0cd3e339833c55e4bb71adb24c2bac331300d))


### 🔧 Miscellaneous Chores

* **deps:** update dependency helm to v3.18.0 ([#1463](https://github.com/grafana/tanka/issues/1463)) ([d1e6347](https://github.com/grafana/tanka/commit/d1e63477d97dbfeef4ba2b17d8504557799ca48e))
* **deps:** update dependency helm to v3.18.1 ([#1466](https://github.com/grafana/tanka/issues/1466)) ([aa93a16](https://github.com/grafana/tanka/commit/aa93a160b3f11320a929da796ccaa22ccdc6529b))
* **deps:** update dependency helm to v3.18.2 ([#1473](https://github.com/grafana/tanka/issues/1473)) ([7d6d2a9](https://github.com/grafana/tanka/commit/7d6d2a9193c81c2622919d7c63cb11ee5e4da718))
* **deps:** update dependency helm to v3.18.3 ([#1483](https://github.com/grafana/tanka/issues/1483)) ([f8a0f93](https://github.com/grafana/tanka/commit/f8a0f9301ab2328d10170d20bbdee263797cd321))
* **deps:** update dependency kubectl to v1.33.0 ([#1432](https://github.com/grafana/tanka/issues/1432)) ([ee74690](https://github.com/grafana/tanka/commit/ee7469029d12b3cf9714c669ad1240a4e0b19891))
* **deps:** update dependency kubectl to v1.33.1 ([#1456](https://github.com/grafana/tanka/issues/1456)) ([26b308c](https://github.com/grafana/tanka/commit/26b308cba85aa15f721c9bcdffc45ae37c079775))
* **deps:** update dependency kubectl to v1.33.2 ([#1484](https://github.com/grafana/tanka/issues/1484)) ([7eb5730](https://github.com/grafana/tanka/commit/7eb573048cec3122a8e058a55563e5f3eb6d5572))
* **tests:** drop use of testify/mock.Mock.TestData ([#1467](https://github.com/grafana/tanka/issues/1467)) ([433e534](https://github.com/grafana/tanka/commit/433e53471564ccb102378e0a78f28d88b81d0176))

## [0.32.0](https://github.com/grafana/tanka/compare/v0.31.3...v0.32.0) (2025-04-23)


### 🎉 Features

* allow special char in repo name ([ea63f8d](https://github.com/grafana/tanka/commit/ea63f8d443ff2ca38b60065583f3bb2111ad30cf))


### 🐛 Bug Fixes

* **helm:** allow special char in chart repo name ([#1366](https://github.com/grafana/tanka/issues/1366)) ([ea63f8d](https://github.com/grafana/tanka/commit/ea63f8d443ff2ca38b60065583f3bb2111ad30cf))
* **jsonnet/implementations:** capture stderr separately ([#1423](https://github.com/grafana/tanka/issues/1423)) ([1b26f20](https://github.com/grafana/tanka/commit/1b26f2012f1bc508063fe835c1c30b4243320cbf))
* **tanka/inline:** ensure Peek only grabs metadata ([#1425](https://github.com/grafana/tanka/issues/1425)) ([6408b5f](https://github.com/grafana/tanka/commit/6408b5f84e411d378813c4dca91b0fc4f4f24122))


### 📝 Documentation

* update docs to reduce confusion in tutorial ([#1391](https://github.com/grafana/tanka/issues/1391)) ([5a3aa1e](https://github.com/grafana/tanka/commit/5a3aa1e780aff643e94d298c502886688d49f3ed))


### 🏗️ Build System

* **deps:** bump actions/cache from 4.2.2 to 4.2.3 ([#1399](https://github.com/grafana/tanka/issues/1399)) ([3dea644](https://github.com/grafana/tanka/commit/3dea6442b0062e2dc298b80aa331a3fcc71de561))
* **deps:** bump actions/create-github-app-token from 1.11.6 to 1.11.7 ([#1400](https://github.com/grafana/tanka/issues/1400)) ([df27333](https://github.com/grafana/tanka/commit/df273331ca76c85d005ca90d7edebb88157e69d3))
* **deps:** bump actions/create-github-app-token from 1.11.7 to 1.12.0 ([#1409](https://github.com/grafana/tanka/issues/1409)) ([5fc266e](https://github.com/grafana/tanka/commit/5fc266eed807749d1af146d838c7b1e84af9e5cb))
* **deps:** bump actions/create-github-app-token from 1.12.0 to 2.0.2 ([#1414](https://github.com/grafana/tanka/issues/1414)) ([eda32fb](https://github.com/grafana/tanka/commit/eda32fbb8fd99ed93c2048c261a56d3c6f9bf2c8))
* **deps:** bump actions/download-artifact from 4.1.9 to 4.2.1 ([#1408](https://github.com/grafana/tanka/issues/1408)) ([7f1af96](https://github.com/grafana/tanka/commit/7f1af96ba07215238302bd079b1168000aaecdb6))
* **deps:** bump actions/setup-node from 4.2.0 to 4.3.0 ([#1398](https://github.com/grafana/tanka/issues/1398)) ([c439965](https://github.com/grafana/tanka/commit/c4399652919e5b5be5b6e9adcaab5d4438b1c1ba))
* **deps:** bump actions/setup-node from 4.3.0 to 4.4.0 ([#1419](https://github.com/grafana/tanka/issues/1419)) ([083219b](https://github.com/grafana/tanka/commit/083219b056e760e355186d22f0b5a87c2cd4de87))
* **deps:** bump actions/upload-artifact from 4.6.1 to 4.6.2 ([#1402](https://github.com/grafana/tanka/issues/1402)) ([40df914](https://github.com/grafana/tanka/commit/40df91418a55470428f9467ee7d481881e8e13ce))
* **deps:** bump docker/setup-buildx-action from 3.9.0 to 3.10.0 ([#1397](https://github.com/grafana/tanka/issues/1397)) ([b9651e1](https://github.com/grafana/tanka/commit/b9651e12bf2a0fc711f869235ed3d3455c8dfff5))
* **deps:** bump github.com/99designs/gqlgen ([4e04a2a](https://github.com/grafana/tanka/commit/4e04a2a6f401cdc9217d3abb5dfd782c1a57ca63))
* **deps:** bump github.com/99designs/gqlgen ([c9fb06d](https://github.com/grafana/tanka/commit/c9fb06da2fa2ae0d4061337a26615b293ebd41b0))
* **deps:** bump github.com/99designs/gqlgen from 0.17.68 to 0.17.70 ([#1406](https://github.com/grafana/tanka/issues/1406)) ([4e04a2a](https://github.com/grafana/tanka/commit/4e04a2a6f401cdc9217d3abb5dfd782c1a57ca63))
* **deps:** bump github.com/99designs/gqlgen to 0.17.68 in /dagger ([#1392](https://github.com/grafana/tanka/issues/1392)) ([c9fb06d](https://github.com/grafana/tanka/commit/c9fb06da2fa2ae0d4061337a26615b293ebd41b0))
* **deps:** bump github.com/rs/zerolog from 1.33.0 to 1.34.0 ([#1404](https://github.com/grafana/tanka/issues/1404)) ([39b5ed4](https://github.com/grafana/tanka/commit/39b5ed48e8c805b97ce7e1a3135a728aa69ac288))
* **deps:** bump github.com/vektah/gqlparser/v2 ([1aa3b1e](https://github.com/grafana/tanka/commit/1aa3b1e1512b70b92929eabd7d8722160871b104))
* **deps:** bump github.com/vektah/gqlparser/v2 from 2.5.23 to 2.5.24 ([#1417](https://github.com/grafana/tanka/issues/1417)) ([1aa3b1e](https://github.com/grafana/tanka/commit/1aa3b1e1512b70b92929eabd7d8722160871b104))
* **deps:** bump golang from 1.24.1 to 1.24.2 ([#1411](https://github.com/grafana/tanka/issues/1411)) ([3b6b0ed](https://github.com/grafana/tanka/commit/3b6b0ed93c46aa71de5e9623ac38f29ef45bb471))
* **deps:** bump golang.org/x/crypto from 0.31.0 to 0.35.0 ([#1424](https://github.com/grafana/tanka/issues/1424)) ([14242d4](https://github.com/grafana/tanka/commit/14242d40bb4162de568d67be9ed143ab3f306df6))
* **deps:** bump golang.org/x/net from 0.33.0 to 0.36.0 in /acceptance-tests ([#1388](https://github.com/grafana/tanka/issues/1388)) ([b036484](https://github.com/grafana/tanka/commit/b0364844f66c920fe6e8920ca1dd502655efd64b))
* **deps:** bump golang.org/x/net from 0.35.0 to 0.36.0 in /dagger ([#1389](https://github.com/grafana/tanka/issues/1389)) ([c97ec16](https://github.com/grafana/tanka/commit/c97ec1643fc04eda1ae6ac98838d3f927b60d257))
* **deps:** bump golang.org/x/net from 0.36.0 to 0.38.0 in /acceptance-tests ([#1426](https://github.com/grafana/tanka/issues/1426)) ([7c95553](https://github.com/grafana/tanka/commit/7c95553839c41fe45d3ec2eab2c8f61d097220a0))
* **deps:** bump golang.org/x/net from 0.37.0 to 0.38.0 in /dagger ([#1427](https://github.com/grafana/tanka/issues/1427)) ([298940f](https://github.com/grafana/tanka/commit/298940fe618c9cb16f79d248379dea05ffc8f434))
* **deps:** bump golang.org/x/net in /acceptance-tests ([7c95553](https://github.com/grafana/tanka/commit/7c95553839c41fe45d3ec2eab2c8f61d097220a0))
* **deps:** bump golang.org/x/net in /acceptance-tests ([b036484](https://github.com/grafana/tanka/commit/b0364844f66c920fe6e8920ca1dd502655efd64b))
* **deps:** bump golang.org/x/term from 0.30.0 to 0.31.0 ([#1413](https://github.com/grafana/tanka/issues/1413)) ([a193121](https://github.com/grafana/tanka/commit/a19312141a36b3ec480c3e3e24de5cf430bd2544))
* **deps:** bump golang.org/x/text from 0.23.0 to 0.24.0 ([#1412](https://github.com/grafana/tanka/issues/1412)) ([89d0c8d](https://github.com/grafana/tanka/commit/89d0c8df7943b8a89c58fd5f0b15067fee285e8d))
* **deps:** bump k8s.io/apimachinery from 0.32.2 to 0.32.3 ([#1395](https://github.com/grafana/tanka/issues/1395)) ([f229afe](https://github.com/grafana/tanka/commit/f229afe07738784f12afbd27ce056adc10a15c02))
* **deps:** bump renovatebot/github-action from 41.0.14 to 41.0.16 ([#1396](https://github.com/grafana/tanka/issues/1396)) ([e496dab](https://github.com/grafana/tanka/commit/e496dab7146f3b8678b4848e4592dcbd1f05b0b1))
* **deps:** bump renovatebot/github-action from 41.0.16 to 41.0.17 ([#1401](https://github.com/grafana/tanka/issues/1401)) ([0a913d4](https://github.com/grafana/tanka/commit/0a913d45576a3a54bf12bf6da92fba97d3cd57b7))
* **deps:** bump renovatebot/github-action from 41.0.17 to 41.0.18 ([#1407](https://github.com/grafana/tanka/issues/1407)) ([52b1a0f](https://github.com/grafana/tanka/commit/52b1a0fb16a7ad08a378dea0c80cd129a13921e6))
* **deps:** bump renovatebot/github-action from 41.0.18 to 41.0.20 ([#1420](https://github.com/grafana/tanka/issues/1420)) ([c6fbf8a](https://github.com/grafana/tanka/commit/c6fbf8ad0609ef18f0b05d5201c5376b88a78217))
* **deps:** bump renovatebot/github-action from 41.0.20 to 41.0.21 ([#1430](https://github.com/grafana/tanka/issues/1430)) ([b698943](https://github.com/grafana/tanka/commit/b6989430b29286a1703293b7b68233f4ce346f19))
* **deps:** bump rossjrw/pr-preview-action from 1.6.0 to 1.6.1 ([#1421](https://github.com/grafana/tanka/issues/1421)) ([b19ca92](https://github.com/grafana/tanka/commit/b19ca9251bf9f91d41c157ef24b4c8c956a13f6a))
* **deps:** bump the acceptance-tests-dependencies group ([6f395af](https://github.com/grafana/tanka/commit/6f395affdc383fa340cf695f079de33737dafa8f))
* **deps:** bump the acceptance-tests-dependencies group with 2 updates ([#1393](https://github.com/grafana/tanka/issues/1393)) ([6f395af](https://github.com/grafana/tanka/commit/6f395affdc383fa340cf695f079de33737dafa8f))
* **deps:** bump the dagger-dependencies group ([ff10be3](https://github.com/grafana/tanka/commit/ff10be30cbf23be3426b95af59e25cb40d1d3ad2))
* **deps:** bump the dagger-dependencies group in /dagger with 2 updates ([#1415](https://github.com/grafana/tanka/issues/1415)) ([ff10be3](https://github.com/grafana/tanka/commit/ff10be30cbf23be3426b95af59e25cb40d1d3ad2))
* **deps:** bump the dagger-dependencies group in /dagger with 2 updates ([#1429](https://github.com/grafana/tanka/issues/1429)) ([73e201e](https://github.com/grafana/tanka/commit/73e201e3ce1102d9e9a57052f355184c8e56e00e))
* **deps:** bump the docs-dependencies group in /docs with 3 updates ([#1394](https://github.com/grafana/tanka/issues/1394)) ([aa57c47](https://github.com/grafana/tanka/commit/aa57c47fae97e3a83c111622fe2d1e8845e99d7b))
* **deps:** bump the docs-dependencies group in /docs with 3 updates ([#1418](https://github.com/grafana/tanka/issues/1418)) ([924e875](https://github.com/grafana/tanka/commit/924e87522105fe00c2df8e8e41974bf5a26cdf50))
* **deps:** bump the docs-dependencies group in /docs with 4 updates ([#1405](https://github.com/grafana/tanka/issues/1405)) ([02c0aa4](https://github.com/grafana/tanka/commit/02c0aa47486e8df84452457d51e22c17537b6a9f))
* **deps:** bump the docs-dependencies group in /docs with 5 updates ([#1403](https://github.com/grafana/tanka/issues/1403)) ([0cd2506](https://github.com/grafana/tanka/commit/0cd25068522f77e2387293329ec6b7d02715336d))
* **deps:** bump the docs-dependencies group in /docs with 5 updates ([#1428](https://github.com/grafana/tanka/issues/1428)) ([366f67e](https://github.com/grafana/tanka/commit/366f67e4206c2f953b8021f494ed856b20fd711a))
* **deps:** bump the docs-dependencies group in /docs with 6 updates ([#1410](https://github.com/grafana/tanka/issues/1410)) ([d2f6a87](https://github.com/grafana/tanka/commit/d2f6a87be6995d8dd759fb7989431c2e25232495))


### 🔧 Miscellaneous Chores

* **deps:** update dependency helm to v3.17.2 ([#1390](https://github.com/grafana/tanka/issues/1390)) ([9ae944f](https://github.com/grafana/tanka/commit/9ae944f2a1c3f82fe1d129d558c36bf14810104b))
* **deps:** update dependency helm to v3.17.3 ([#1416](https://github.com/grafana/tanka/issues/1416)) ([3fe52eb](https://github.com/grafana/tanka/commit/3fe52eb3d7f449dd6d608fdca972d7aebd4509c1))
* **deps:** update dependency kubectl to v1.32.3 ([#1387](https://github.com/grafana/tanka/issues/1387)) ([90158a3](https://github.com/grafana/tanka/commit/90158a35b560520ededea18a70bb9e27603053eb))
* **deps:** update dependency kubectl to v1.32.4 ([#1431](https://github.com/grafana/tanka/issues/1431)) ([bfc9e15](https://github.com/grafana/tanka/commit/bfc9e15b51bd6348584942f6f5cffeffc81b9771))

## [0.31.3](https://github.com/grafana/tanka/compare/v0.31.2...v0.31.3) (2025-03-10)


### 🐛 Bug Fixes

* mimic --tla-code behavior from jsonnet for functions in main.jsonnet in env discovery ([#1251](https://github.com/grafana/tanka/issues/1251)) ([3065778](https://github.com/grafana/tanka/commit/3065778d03f9cecb4896fc0275af510c836e991d))


### 📝 Documentation

* add note about Tanka deploying test resources ([#1329](https://github.com/grafana/tanka/issues/1329)) ([d54c97f](https://github.com/grafana/tanka/commit/d54c97faf168dab7c51f08597e1a1505ade3761e))


### 🏗️ Build System

* **deps:** bump actions/cache from 4.2.0 to 4.2.1 ([#1362](https://github.com/grafana/tanka/issues/1362)) ([210ee51](https://github.com/grafana/tanka/commit/210ee5194b69e4373fa99893422a7b7029aec871))
* **deps:** bump actions/cache from 4.2.1 to 4.2.2 ([#1371](https://github.com/grafana/tanka/issues/1371)) ([fbfa04f](https://github.com/grafana/tanka/commit/fbfa04fd4ce43c9526a120d82fc7f14ab21fcec3))
* **deps:** bump actions/create-github-app-token from 1.11.0 to 1.11.1 ([#1323](https://github.com/grafana/tanka/issues/1323)) ([be354cc](https://github.com/grafana/tanka/commit/be354cca593e07d17f32262ae7b81ffb6690a5c4))
* **deps:** bump actions/create-github-app-token from 1.11.1 to 1.11.2 ([#1330](https://github.com/grafana/tanka/issues/1330)) ([0e930c6](https://github.com/grafana/tanka/commit/0e930c6432ba97687d7d5e6e36825d5d76239acf))
* **deps:** bump actions/create-github-app-token from 1.11.2 to 1.11.3 ([#1341](https://github.com/grafana/tanka/issues/1341)) ([aa5d4d1](https://github.com/grafana/tanka/commit/aa5d4d180d704fc008c0f37fefdedc446118c697))
* **deps:** bump actions/create-github-app-token from 1.11.3 to 1.11.5 ([#1355](https://github.com/grafana/tanka/issues/1355)) ([06b3df4](https://github.com/grafana/tanka/commit/06b3df46e6ec4cc36138e527acb2b03498fd06e3))
* **deps:** bump actions/create-github-app-token from 1.11.5 to 1.11.6 ([#1370](https://github.com/grafana/tanka/issues/1370)) ([e3e6046](https://github.com/grafana/tanka/commit/e3e60468e9eed82f52e265f948a5a0bc06b49c8b))
* **deps:** bump actions/download-artifact from 4.1.8 to 4.1.9 ([#1385](https://github.com/grafana/tanka/issues/1385)) ([e90062a](https://github.com/grafana/tanka/commit/e90062ae01d7ad963c8c7c37e9040f95e61f9d98))
* **deps:** bump actions/setup-node from 4.1.0 to 4.2.0 ([#1321](https://github.com/grafana/tanka/issues/1321)) ([1067607](https://github.com/grafana/tanka/commit/106760704673bf8e8a61e64e3b08120677251d65))
* **deps:** bump actions/upload-artifact from 4.6.0 to 4.6.1 ([#1360](https://github.com/grafana/tanka/issues/1360)) ([cc3c4a3](https://github.com/grafana/tanka/commit/cc3c4a3b66f79f1e33f32c8252ddfb359dd5431f))
* **deps:** bump astro ([e75bbf8](https://github.com/grafana/tanka/commit/e75bbf888c4fcfe1fb933fc60e947c35b3dca603))
* **deps:** bump astro from 5.1.7 to 5.1.10 in /docs ([#1328](https://github.com/grafana/tanka/issues/1328)) ([e75bbf8](https://github.com/grafana/tanka/commit/e75bbf888c4fcfe1fb933fc60e947c35b3dca603))
* **deps:** bump azure/setup-helm from 4.2.0 to 4.3.0 ([#1361](https://github.com/grafana/tanka/issues/1361)) ([2f870c2](https://github.com/grafana/tanka/commit/2f870c20494727f13b79baa496bda6d9479087fd))
* **deps:** bump dagger/dagger-for-github from 7.0.4 to 7.0.5 ([#1340](https://github.com/grafana/tanka/issues/1340)) ([5645dfd](https://github.com/grafana/tanka/commit/5645dfdf23d929fbc73b62205dcbbf832832dadb))
* **deps:** bump dagger/dagger-for-github from 7.0.5 to 7.0.6 ([#1356](https://github.com/grafana/tanka/issues/1356)) ([816fc4b](https://github.com/grafana/tanka/commit/816fc4b1e4f2ab77f83bdffe920e16c98e7e8b59))
* **deps:** bump dagger/dagger-for-github from 7.0.6 to 8.0.0 ([#1383](https://github.com/grafana/tanka/issues/1383)) ([65d55c9](https://github.com/grafana/tanka/commit/65d55c9c42c4c8e5ee8cf7b119a5e450033719a2))
* **deps:** bump docker/build-push-action from 6.10.0 to 6.13.0 ([#1320](https://github.com/grafana/tanka/issues/1320)) ([fb3d545](https://github.com/grafana/tanka/commit/fb3d545762daa11bd0fdd8874a8b410eda674f79))
* **deps:** bump docker/build-push-action from 6.13.0 to 6.14.0 ([#1363](https://github.com/grafana/tanka/issues/1363)) ([a71fd1b](https://github.com/grafana/tanka/commit/a71fd1b71ef882d6e2769886360bbcb73fb6baf0))
* **deps:** bump docker/build-push-action from 6.14.0 to 6.15.0 ([#1381](https://github.com/grafana/tanka/issues/1381)) ([63aee73](https://github.com/grafana/tanka/commit/63aee73667250e1207ff715e772465d4c364ff13))
* **deps:** bump docker/metadata-action from 5.6.1 to 5.7.0 ([#1369](https://github.com/grafana/tanka/issues/1369)) ([8fdda37](https://github.com/grafana/tanka/commit/8fdda3780cb37768f3a357fa9d07c004e2a655fb))
* **deps:** bump docker/setup-buildx-action from 3.7.1 to 3.8.0 ([#1332](https://github.com/grafana/tanka/issues/1332)) ([b6ffaa9](https://github.com/grafana/tanka/commit/b6ffaa9f151e211ec8051a906bc51998a1d111a6))
* **deps:** bump docker/setup-buildx-action from 3.8.0 to 3.9.0 ([#1343](https://github.com/grafana/tanka/issues/1343)) ([65c0b67](https://github.com/grafana/tanka/commit/65c0b67c1361715088ca4055d19e0bae56a074e0))
* **deps:** bump github.com/99designs/gqlgen ([e0ad1a5](https://github.com/grafana/tanka/commit/e0ad1a5fa404789ed7c6ba23527becf56e05fcab))
* **deps:** bump github.com/99designs/gqlgen from 0.17.64 to 0.17.66 ([#1353](https://github.com/grafana/tanka/issues/1353)) ([e0ad1a5](https://github.com/grafana/tanka/commit/e0ad1a5fa404789ed7c6ba23527becf56e05fcab))
* **deps:** bump github.com/google/go-cmp from 0.6.0 to 0.7.0 ([#1364](https://github.com/grafana/tanka/issues/1364)) ([5daa8a8](https://github.com/grafana/tanka/commit/5daa8a841bb6f87980a0fbdfb624e11c3a1fc5dd))
* **deps:** bump github.com/spf13/pflag from 1.0.5 to 1.0.6 ([#1333](https://github.com/grafana/tanka/issues/1333)) ([64c51f9](https://github.com/grafana/tanka/commit/64c51f996ec8ac41ce0a627b337eebc98dc9f654))
* **deps:** bump github.com/vektah/gqlparser/v2 ([bc3e6d1](https://github.com/grafana/tanka/commit/bc3e6d183a0b35c878def9b89ab812de173ca9f9))
* **deps:** bump github.com/vektah/gqlparser/v2 from 2.5.22 to 2.5.23 ([#1372](https://github.com/grafana/tanka/issues/1372)) ([bc3e6d1](https://github.com/grafana/tanka/commit/bc3e6d183a0b35c878def9b89ab812de173ca9f9))
* **deps:** bump golang from 1.23.5 to 1.23.6 ([#1344](https://github.com/grafana/tanka/issues/1344)) ([04acba0](https://github.com/grafana/tanka/commit/04acba05c14923044fb335bbb82ac09cccd6efb1))
* **deps:** bump golang from 1.23.6 to 1.24.0 ([#1350](https://github.com/grafana/tanka/issues/1350)) ([65c8b12](https://github.com/grafana/tanka/commit/65c8b1277b6ef9fb87a006c2478051e33121cc41))
* **deps:** bump golang from 1.24.0 to 1.24.1 ([#1380](https://github.com/grafana/tanka/issues/1380)) ([426b010](https://github.com/grafana/tanka/commit/426b0106672aeb4ecc92415e5d7d680fcc71ec1b))
* **deps:** bump golang.org/x/sync ([b0938b8](https://github.com/grafana/tanka/commit/b0938b82f38d639110708b05dc820df9525191db))
* **deps:** bump golang.org/x/sync from 0.10.0 to 0.11.0 in the dagger-dependencies group ([#1346](https://github.com/grafana/tanka/issues/1346)) ([b0938b8](https://github.com/grafana/tanka/commit/b0938b82f38d639110708b05dc820df9525191db))
* **deps:** bump golang.org/x/term from 0.28.0 to 0.29.0 ([#1337](https://github.com/grafana/tanka/issues/1337)) ([7357261](https://github.com/grafana/tanka/commit/73572618605a9b4fc976524c5fab3be9f288fb15))
* **deps:** bump golang.org/x/term from 0.29.0 to 0.30.0 ([#1376](https://github.com/grafana/tanka/issues/1376)) ([e149906](https://github.com/grafana/tanka/commit/e149906a74e42157c41aedc697b9b7beb9de980e))
* **deps:** bump golang.org/x/text from 0.21.0 to 0.22.0 ([#1338](https://github.com/grafana/tanka/issues/1338)) ([bf90b60](https://github.com/grafana/tanka/commit/bf90b601b41474317d42bb916f2fe5f46116c734))
* **deps:** bump golang.org/x/text from 0.22.0 to 0.23.0 ([#1377](https://github.com/grafana/tanka/issues/1377)) ([444d4ee](https://github.com/grafana/tanka/commit/444d4ee07a50e815175390b8c57d807c763edc4f))
* **deps:** bump google.golang.org/grpc ([d349a7a](https://github.com/grafana/tanka/commit/d349a7a8437db9fa696127a290b70d4430d2cbed))
* **deps:** bump google.golang.org/grpc from 1.69.4 to 1.70.0 ([#1326](https://github.com/grafana/tanka/issues/1326)) ([d349a7a](https://github.com/grafana/tanka/commit/d349a7a8437db9fa696127a290b70d4430d2cbed))
* **deps:** bump googleapis/release-please-action from 4.1.3 to 4.2.0 ([#1384](https://github.com/grafana/tanka/issues/1384)) ([ead7027](https://github.com/grafana/tanka/commit/ead70279180afdc4dc821262a4210b7ea914c7bc))
* **deps:** bump JamesIves/github-pages-deploy-action ([8fc36b6](https://github.com/grafana/tanka/commit/8fc36b6d2f678b04dc68d8be8c3b32286733bd34))
* **deps:** bump JamesIves/github-pages-deploy-action from 4.7.2 to 4.7.3 ([#1367](https://github.com/grafana/tanka/issues/1367)) ([8fc36b6](https://github.com/grafana/tanka/commit/8fc36b6d2f678b04dc68d8be8c3b32286733bd34))
* **deps:** bump k8s.io/apimachinery from 0.32.1 to 0.32.2 ([#1354](https://github.com/grafana/tanka/issues/1354)) ([b5bb9ce](https://github.com/grafana/tanka/commit/b5bb9cec513e53811f34b6470ed28cf1754ad300))
* **deps:** bump ncipollo/release-action from 1.15.0 to 1.16.0 ([#1368](https://github.com/grafana/tanka/issues/1368)) ([9f92ae2](https://github.com/grafana/tanka/commit/9f92ae2add9ea4b48766551fd1ec648756ed0d41))
* **deps:** bump pnpm/action-setup from 4.0.0 to 4.1.0 ([#1339](https://github.com/grafana/tanka/issues/1339)) ([7ca7ab1](https://github.com/grafana/tanka/commit/7ca7ab1810c3fc8109a66c8985bfdbc3a3b1848f))
* **deps:** bump renovatebot/github-action from 41.0.11 to 41.0.12 ([#1331](https://github.com/grafana/tanka/issues/1331)) ([98f7b1d](https://github.com/grafana/tanka/commit/98f7b1dadfe5b6601162370f00fef04e244aa5d2))
* **deps:** bump renovatebot/github-action from 41.0.12 to 41.0.13 ([#1342](https://github.com/grafana/tanka/issues/1342)) ([18c6f45](https://github.com/grafana/tanka/commit/18c6f45b82bc42f80289404623812ec9203df675))
* **deps:** bump renovatebot/github-action from 41.0.13 to 41.0.14 ([#1359](https://github.com/grafana/tanka/issues/1359)) ([d2fa103](https://github.com/grafana/tanka/commit/d2fa103f162e9310c307f7c92433bef2253487e4))
* **deps:** bump renovatebot/github-action from 41.0.6 to 41.0.11 ([#1322](https://github.com/grafana/tanka/issues/1322)) ([d46c9bb](https://github.com/grafana/tanka/commit/d46c9bb26d187c4185df2549608b403360171334))
* **deps:** bump the acceptance-tests-dependencies group ([#1352](https://github.com/grafana/tanka/issues/1352)) ([8102deb](https://github.com/grafana/tanka/commit/8102debf3cee8f7e4e1ceb02e887e3dc8625758b))
* **deps:** bump the dagger-dependencies group ([05dfa38](https://github.com/grafana/tanka/commit/05dfa38aff1cd0cb56071696f0013c953fe6aca1))
* **deps:** bump the dagger-dependencies group ([3d19732](https://github.com/grafana/tanka/commit/3d197322d1760859709b2de2ffef571ffcfb810e))
* **deps:** bump the dagger-dependencies group in /dagger with 11 updates ([#1379](https://github.com/grafana/tanka/issues/1379)) ([05dfa38](https://github.com/grafana/tanka/commit/05dfa38aff1cd0cb56071696f0013c953fe6aca1))
* **deps:** bump the dagger-dependencies group in /dagger with 3 updates ([#1335](https://github.com/grafana/tanka/issues/1335)) ([3d19732](https://github.com/grafana/tanka/commit/3d197322d1760859709b2de2ffef571ffcfb810e))
* **deps:** bump the docs-dependencies group in /docs with 3 updates ([#1334](https://github.com/grafana/tanka/issues/1334)) ([50b0b27](https://github.com/grafana/tanka/commit/50b0b278e1c0948030f62b1ba5dd330230a0cc1f))
* **deps:** bump the docs-dependencies group in /docs with 3 updates ([#1378](https://github.com/grafana/tanka/issues/1378)) ([ebe3764](https://github.com/grafana/tanka/commit/ebe37644de10ed81701beecf0eee4a15e6c230b2))
* **deps:** bump the docs-dependencies group in /docs with 4 updates ([#1345](https://github.com/grafana/tanka/issues/1345)) ([cd614ed](https://github.com/grafana/tanka/commit/cd614ed72c026813115315479c788f7aa6f1fc17))
* **deps:** bump the docs-dependencies group in /docs with 4 updates ([#1358](https://github.com/grafana/tanka/issues/1358)) ([28068dc](https://github.com/grafana/tanka/commit/28068dcf8ee6451389d83d853bc338155521f506))
* **deps:** bump the docs-dependencies group in /docs with 5 updates ([#1351](https://github.com/grafana/tanka/issues/1351)) ([fa1c248](https://github.com/grafana/tanka/commit/fa1c248d49abc7caab8dd218c377a2507480e492))
* **deps:** bump the docs-dependencies group in /docs with 7 updates ([#1373](https://github.com/grafana/tanka/issues/1373)) ([1b1f030](https://github.com/grafana/tanka/commit/1b1f030f56b5bcbf73a4779c5f339d00d7331e35))


### 🤖 Continuous Integration

* use ubuntu-24.04 and ubuntu-24.04-arm runners ([#1357](https://github.com/grafana/tanka/issues/1357)) ([656b9c0](https://github.com/grafana/tanka/commit/656b9c0435252d155338b1824fbb99ceb9d758a2))


### 🔧 Miscellaneous Chores

* **deps:** update dependency helm to v3.17.1 ([#1348](https://github.com/grafana/tanka/issues/1348)) ([d0df7f1](https://github.com/grafana/tanka/commit/d0df7f1f8bfdc5400b8a500fb38eb177f7803f90))
* **deps:** update dependency kubectl to v1.32.2 ([#1349](https://github.com/grafana/tanka/issues/1349)) ([a71826d](https://github.com/grafana/tanka/commit/a71826de254863af2af27f71468c2cdfa9822ebf))
* **docs:** bump to tailwind 4.0 ([#1327](https://github.com/grafana/tanka/issues/1327)) ([6c5d340](https://github.com/grafana/tanka/commit/6c5d340ef9cdd8992f9e96f421e4f5ae7ee81ef1))
* pin login-to-dockerhub action ([#1365](https://github.com/grafana/tanka/issues/1365)) ([3d87962](https://github.com/grafana/tanka/commit/3d879625b5a61ecd7fbe34df55b61fc35b26c7ba))


### ✅ Tests

* add acceptance test for tk export -l ([#1347](https://github.com/grafana/tanka/issues/1347)) ([3109dc9](https://github.com/grafana/tanka/commit/3109dc9d63da175d95646c955c34ff9934ea97da))

## [0.31.2](https://github.com/grafana/tanka/compare/v0.31.1...v0.31.2) (2025-01-20)


### 🐛 Bug Fixes

* `Unexpected input(s) 'github-token'` in `release-please` job ([#1301](https://github.com/grafana/tanka/issues/1301)) ([e465a31](https://github.com/grafana/tanka/commit/e465a3123ea9b18f6b3afe4414f7bb80b57efa32))


### 🏗️ Build System

* **deps:** bump actions/upload-artifact from 4.4.3 to 4.6.0 ([#1315](https://github.com/grafana/tanka/issues/1315)) ([bb482d9](https://github.com/grafana/tanka/commit/bb482d927062d2fe0f5a53b482dd36353c50520b))
* **deps:** bump astro from 5.1.1 to 5.1.2 in /docs in the docs-dependencies group ([#1303](https://github.com/grafana/tanka/issues/1303)) ([27991f4](https://github.com/grafana/tanka/commit/27991f4c9cfab28bf366e6c3991bbfa12dac374e))
* **deps:** bump dagger/dagger-for-github from 7.0.3 to 7.0.4 ([#1314](https://github.com/grafana/tanka/issues/1314)) ([e7acea4](https://github.com/grafana/tanka/commit/e7acea427c7fb4441e5796c0530a337c6f6e7b6e))
* **deps:** bump github.com/99designs/gqlgen from 0.17.61 to 0.17.62 in /dagger ([#1302](https://github.com/grafana/tanka/issues/1302)) ([59b78ed](https://github.com/grafana/tanka/commit/59b78ed994966256025b69b381c3376e5acc3ac6))
* **deps:** bump golang from 1.23.4 to 1.23.5 ([#1312](https://github.com/grafana/tanka/issues/1312)) ([d6e7417](https://github.com/grafana/tanka/commit/d6e74172984dfb268e887ccb94d8f68c0c50dc49))
* **deps:** bump golang.org/x/term from 0.27.0 to 0.28.0 ([#1304](https://github.com/grafana/tanka/issues/1304)) ([c071693](https://github.com/grafana/tanka/commit/c071693977b19aa35d05179f33313426f4c88ce2))
* **deps:** bump k8s.io/apimachinery from 0.32.0 to 0.32.1 ([#1318](https://github.com/grafana/tanka/issues/1318)) ([d8ba4dd](https://github.com/grafana/tanka/commit/d8ba4dd02e3e620e29dc60bd2e5dbbfa250e83f0))
* **deps:** bump ncipollo/release-action from 1.14.0 to 1.15.0 ([#1313](https://github.com/grafana/tanka/issues/1313)) ([8504473](https://github.com/grafana/tanka/commit/85044735ab2932f46095fe392411ce155f2fa88d))
* **deps:** bump rossjrw/pr-preview-action from 1.4.8 to 1.6.0 ([#1316](https://github.com/grafana/tanka/issues/1316)) ([40ac63d](https://github.com/grafana/tanka/commit/40ac63dda4481cf6080d0b83b09f5209a6abbed2))
* **deps:** bump the acceptance-tests-dependencies group with 2 updates ([#1317](https://github.com/grafana/tanka/issues/1317)) ([8821f83](https://github.com/grafana/tanka/commit/8821f832624d394ec17dc1ec5f02c744b033c593))
* **deps:** bump the dagger-dependencies group in /dagger with 3 updates ([#1306](https://github.com/grafana/tanka/issues/1306)) ([8d77eb3](https://github.com/grafana/tanka/commit/8d77eb3646193b93c1445272e1a7e5a873640c21))
* **deps:** bump the dagger-dependencies group in /dagger with 9 updates ([#1319](https://github.com/grafana/tanka/issues/1319)) ([41228bb](https://github.com/grafana/tanka/commit/41228bb023f02d54fe432a6ba6b3ebafad01d5e8))
* **deps:** bump the docs-dependencies group in /docs with 2 updates ([#1311](https://github.com/grafana/tanka/issues/1311)) ([dcc213d](https://github.com/grafana/tanka/commit/dcc213ddde50e06c1efe9bdfddb3eb45b50455d0))
* **deps:** bump the docs-dependencies group in /docs with 3 updates ([#1307](https://github.com/grafana/tanka/issues/1307)) ([7c745e1](https://github.com/grafana/tanka/commit/7c745e1fd1f5357637aaa18f2b3afef1992fac1b))


### 🔧 Miscellaneous Chores

* **deps:** update dependency helm to v3.17.0 ([#1310](https://github.com/grafana/tanka/issues/1310)) ([9811551](https://github.com/grafana/tanka/commit/9811551e0d030e07900935d5a429e56fa72cfeee))
* **deps:** update dependency kubectl to v1.32.1 ([#1309](https://github.com/grafana/tanka/issues/1309)) ([2a6ae21](https://github.com/grafana/tanka/commit/2a6ae21326cc3550ac33276f214520d18abd76ab))
* **deps:** update dependency kustomize to v5.6.0 ([#1308](https://github.com/grafana/tanka/issues/1308)) ([43069eb](https://github.com/grafana/tanka/commit/43069ebb99fa51aab9eeb825a0db1987617ddc30))

## [0.31.1](https://github.com/grafana/tanka/compare/v0.31.0...v0.31.1) (2025-01-02)


### 🏗️ Build System

* **deps:** bump astro from 5.0.5 to 5.0.8 in /docs ([#1293](https://github.com/grafana/tanka/issues/1293)) ([060d5e8](https://github.com/grafana/tanka/commit/060d5e88b733b3792e23fa98945d3c82451450ac))
* **deps:** bump the dagger-dependencies group across 1 directory with 3 updates ([#1297](https://github.com/grafana/tanka/issues/1297)) ([d7857f0](https://github.com/grafana/tanka/commit/d7857f0ab75384aab5c6399c07f3c1d8e17b4565))
* **deps:** bump the docs-dependencies group across 1 directory with 5 updates ([#1296](https://github.com/grafana/tanka/issues/1296)) ([cb353f8](https://github.com/grafana/tanka/commit/cb353f8c6a21e230e8ca12cc771be93d2b69aa02))


### 🤖 Continuous Integration

* bump x/net to v0.33 in acceptance-tests ([#1298](https://github.com/grafana/tanka/issues/1298)) ([50f7149](https://github.com/grafana/tanka/commit/50f714975b06d8df6362a84703d9fa1187f534f3))
* use ncipollo/release-action for uploading release artifacts ([#1292](https://github.com/grafana/tanka/issues/1292)) ([4df6ff7](https://github.com/grafana/tanka/commit/4df6ff7c347b01a177eb730cb9368d4f1d9ec4e1))


### 🔧 Miscellaneous Chores

* **deps:** update dependency helm to v3.16.4 ([#1290](https://github.com/grafana/tanka/issues/1290)) ([336b926](https://github.com/grafana/tanka/commit/336b926b117bcb2e3c52facc66a5647ab42d6aa1))

## [0.31.0](https://github.com/grafana/tanka/compare/v0.30.2...v0.31.0) (2024-12-16)


### 🎉 Features

* support --{tla,ext}-{code,str}-file flag in "tk eval" ([#1238](https://github.com/grafana/tanka/issues/1238)) ([a93627a](https://github.com/grafana/tanka/commit/a93627ab3abb165f3d2323abb277fda5bda1fb46))


### 🏗️ Build System

* **deps:** bump actions/cache from 4.1.2 to 4.2.0 ([#1267](https://github.com/grafana/tanka/issues/1267)) ([c3f9ceb](https://github.com/grafana/tanka/commit/c3f9ceb35dd22056302a24c0460bd10da4ba932f))
* **deps:** bump alpine from 3.20 to 3.21 ([#1265](https://github.com/grafana/tanka/issues/1265)) ([b9f4911](https://github.com/grafana/tanka/commit/b9f49116b87764636f4fa26aa29f786f9a83bbef))
* **deps:** bump dagger/dagger-for-github from 7.0.1 to 7.0.3 ([#1285](https://github.com/grafana/tanka/issues/1285)) ([a5ec928](https://github.com/grafana/tanka/commit/a5ec928aa7b793b67f7f6599fbb23e977ca90327))
* **deps:** bump github.com/99designs/gqlgen from 0.17.57 to 0.17.60 in /dagger ([#1276](https://github.com/grafana/tanka/issues/1276)) ([71defaa](https://github.com/grafana/tanka/commit/71defaa3eeb0a836b5d6944fd5aaebb081489123))
* **deps:** bump golang from 1.23.3 to 1.23.4 ([#1266](https://github.com/grafana/tanka/issues/1266)) ([7f18b87](https://github.com/grafana/tanka/commit/7f18b87f291dfa6d7e6c8d12f63024f394637e0c))
* **deps:** bump golang.org/x/crypto from 0.26.0 to 0.31.0 ([#1284](https://github.com/grafana/tanka/issues/1284)) ([6885695](https://github.com/grafana/tanka/commit/68856959a6abc32d5d0a28f9f9879fb32632d553))
* **deps:** bump golang.org/x/term from 0.26.0 to 0.27.0 ([#1264](https://github.com/grafana/tanka/issues/1264)) ([dc946ad](https://github.com/grafana/tanka/commit/dc946ad3228c31d33efa16e7f3aaa80de0569557))
* **deps:** bump golang.org/x/text from 0.20.0 to 0.21.0 ([#1263](https://github.com/grafana/tanka/issues/1263)) ([95258f7](https://github.com/grafana/tanka/commit/95258f75ee28c4defcc8c759af2231db807fdac5))
* **deps:** bump JamesIves/github-pages-deploy-action from 4.7.1 to 4.7.2 ([#1269](https://github.com/grafana/tanka/issues/1269)) ([5b59c97](https://github.com/grafana/tanka/commit/5b59c9758bab3a26cdf21c6afd0a3b3bfd81a8a9))
* **deps:** bump k8s.io/apimachinery from 0.31.3 to 0.31.4 ([#1275](https://github.com/grafana/tanka/issues/1275)) ([333fc0d](https://github.com/grafana/tanka/commit/333fc0d18f52d6839ff53ee19ce34053689f7461))
* **deps:** bump k8s.io/apimachinery from 0.31.4 to 0.32.0 ([#1283](https://github.com/grafana/tanka/issues/1283)) ([b475bca](https://github.com/grafana/tanka/commit/b475bca24e40c830316ffbcbbf1fdbfb9383aa18))
* **deps:** bump renovatebot/github-action from 41.0.5 to 41.0.6 ([#1268](https://github.com/grafana/tanka/issues/1268)) ([bf679bf](https://github.com/grafana/tanka/commit/bf679bf09e4aab27c5ce7fc08fb965ce397bee54))
* **deps:** bump the acceptance-tests-dependencies group with 2 updates ([#1277](https://github.com/grafana/tanka/issues/1277)) ([7b5140c](https://github.com/grafana/tanka/commit/7b5140c1e421f524131238dc17ae9ccc8fd89e4c))
* **deps:** bump the acceptance-tests-dependencies group with 2 updates ([#1288](https://github.com/grafana/tanka/issues/1288)) ([9b33ff5](https://github.com/grafana/tanka/commit/9b33ff5a5450e0321932f4bf2acdc9350217de77))
* **deps:** bump the dagger-dependencies group in /dagger with 10 updates ([#1287](https://github.com/grafana/tanka/issues/1287)) ([5952a38](https://github.com/grafana/tanka/commit/5952a38a3cd15c81fc18c8a115913e0fa3d3865d))
* **deps:** bump the dagger-dependencies group in /dagger with 3 updates ([#1271](https://github.com/grafana/tanka/issues/1271)) ([ddb7d4e](https://github.com/grafana/tanka/commit/ddb7d4e59e6db2e806ed8097cc2069d642b69731))
* **deps:** bump the docs-dependencies group across 1 directory with 3 updates ([#1289](https://github.com/grafana/tanka/issues/1289)) ([7df2d2b](https://github.com/grafana/tanka/commit/7df2d2bf1b0d93c86f4183b3dbf2591c951dc3cc))
* **deps:** bump the docs-dependencies group in /docs with 4 updates ([#1278](https://github.com/grafana/tanka/issues/1278)) ([7aba4bd](https://github.com/grafana/tanka/commit/7aba4bd84d97682d2a86489ac24b1dcff5b88563))


### 🤖 Continuous Integration

* add renovate ([#1262](https://github.com/grafana/tanka/issues/1262)) ([3c9a48d](https://github.com/grafana/tanka/commit/3c9a48d04ee48ef6c1f6dbd7b11c28c71c8ed5a2))
* ignore Astro 5 for now as Starlight does not support it yet ([#1274](https://github.com/grafana/tanka/issues/1274)) ([30d907e](https://github.com/grafana/tanka/commit/30d907e08374f196a64ad241fecce8618c5ea6eb))


### 🔧 Miscellaneous Chores

* **deps:** update dependency kubectl to v1.31.4 ([#1273](https://github.com/grafana/tanka/issues/1273)) ([1fbf2a2](https://github.com/grafana/tanka/commit/1fbf2a2d78f3431cda5a0e8f7e1f743c894fb851))
* **deps:** update dependency kubectl to v1.32.0 ([#1280](https://github.com/grafana/tanka/issues/1280)) ([feac755](https://github.com/grafana/tanka/commit/feac755c7e353136f92bd345b8bfa4ba24205128))


### ♻️ Code Refactoring

* define jsonnet-implementation flag in a single place ([#1260](https://github.com/grafana/tanka/issues/1260)) ([d30882b](https://github.com/grafana/tanka/commit/d30882bcd28e77976f7028365851f4911eeb5a1e))

## [0.30.2](https://github.com/grafana/tanka/compare/v0.30.1...v0.30.2) (2024-12-02)


### 🏗️ Build System

* **deps:** bump docker/build-push-action from 6.9.0 to 6.10.0 ([#1255](https://github.com/grafana/tanka/issues/1255)) ([2118b15](https://github.com/grafana/tanka/commit/2118b153ed24ae5440c89fa552a5430d2f6741df))
* **deps:** bump github.com/vektah/gqlparser/v2 from 2.5.19 to 2.5.20 ([#1253](https://github.com/grafana/tanka/issues/1253)) ([9b531c9](https://github.com/grafana/tanka/commit/9b531c96c095038593765af187bc8230f6d45a70))
* **deps:** bump JamesIves/github-pages-deploy-action from 4.6.9 to 4.7.1 ([#1256](https://github.com/grafana/tanka/issues/1256)) ([b3dc764](https://github.com/grafana/tanka/commit/b3dc7645e9ac136a4dc0e270ecb2f2af9978fb99))
* **deps:** bump the docs-dependencies group in /docs with 2 updates ([#1254](https://github.com/grafana/tanka/issues/1254)) ([b9db0ce](https://github.com/grafana/tanka/commit/b9db0ce6d1a6d480534c5e7a4ee2509d29ecb0c9))


### 🔧 Miscellaneous Chores

* update location from where kubectl is downloaded from ([#1257](https://github.com/grafana/tanka/issues/1257)) ([c18e134](https://github.com/grafana/tanka/commit/c18e134590d09e331f2cba3467d6399a005f1bc9))

## [0.30.1](https://github.com/grafana/tanka/compare/v0.30.0...v0.30.1) (2024-11-26)


### 🐛 Bug Fixes

* handle quotes in --tla-str and --ext-str in "tk eval" ([#1237](https://github.com/grafana/tanka/issues/1237)) ([7cba21d](https://github.com/grafana/tanka/commit/7cba21d3ea83b20f359516b7dc2e91424c8f48da))


### 🏗️ Build System

* **deps:** bump docker/metadata-action from 5.5.1 to 5.6.1 ([#1245](https://github.com/grafana/tanka/issues/1245)) ([e16af88](https://github.com/grafana/tanka/commit/e16af885811ec4302fbce34223529f4907357dd0))
* **deps:** bump github.com/99designs/gqlgen from 0.17.56 to 0.17.57 in /dagger ([#1244](https://github.com/grafana/tanka/issues/1244)) ([c03cb00](https://github.com/grafana/tanka/commit/c03cb0098c1079f72ae56d5a69cf3160c5bdef48))
* **deps:** bump github.com/stretchr/testify from 1.9.0 to 1.10.0 ([#1243](https://github.com/grafana/tanka/issues/1243)) ([ec8ec69](https://github.com/grafana/tanka/commit/ec8ec690057666ee6aeef8d67236d0e9e450d44f))
* **deps:** bump k8s.io/apimachinery from 0.31.2 to 0.31.3 ([#1242](https://github.com/grafana/tanka/issues/1242)) ([42663ac](https://github.com/grafana/tanka/commit/42663acd25ddc43a9b1e9ad6028ed9318663f86a))
* **deps:** bump the acceptance-tests-dependencies group with 3 updates ([#1241](https://github.com/grafana/tanka/issues/1241)) ([7fdc5e1](https://github.com/grafana/tanka/commit/7fdc5e16123ff89871e076a0dffd34f815af7c73))
* **deps:** bump the docs-dependencies group in /docs with 3 updates ([#1240](https://github.com/grafana/tanka/issues/1240)) ([48e2c12](https://github.com/grafana/tanka/commit/48e2c121b2f7b6a720a1e9a9246b6762749b7ec2))


### 🤖 Continuous Integration

* create release docker image through workflow-call ([#1246](https://github.com/grafana/tanka/issues/1246)) ([fb6380f](https://github.com/grafana/tanka/commit/fb6380fb0e46bef6ab1657e9f3bdeeea3997aa35))
* inject dockerfile dependency versions from workflow ([#1247](https://github.com/grafana/tanka/issues/1247)) ([eb9aac0](https://github.com/grafana/tanka/commit/eb9aac0f9fa393d9b010d68289cc3981cc7c5a1f))
* relevant workflows should react also to ready_for_review ([#1248](https://github.com/grafana/tanka/issues/1248)) ([3183efa](https://github.com/grafana/tanka/commit/3183efa8cb38abc13db1d8a8e4d585f3d8d6c1fb))
* run lint-pr-title workflow on ready_for_review ([#1249](https://github.com/grafana/tanka/issues/1249)) ([45c822e](https://github.com/grafana/tanka/commit/45c822ed39bef4a50dfc024d6507b5096dd42f71))
* run lint-pr-title workflow on ready-for-review ([45c822e](https://github.com/grafana/tanka/commit/45c822ed39bef4a50dfc024d6507b5096dd42f71))

## [0.30.0](https://github.com/grafana/tanka/compare/v0.29.0...v0.30.0) (2024-11-22)


### 🎉 Features

* new `tk tool importers-count` ([#1232](https://github.com/grafana/tanka/issues/1232)) ([5dcb6c5](https://github.com/grafana/tanka/commit/5dcb6c5bb56a704ed806c74d37beede93352415a))


### 🐛 Bug Fixes

* delete command supports kinds that do not match singular/plural names ([#1236](https://github.com/grafana/tanka/issues/1236)) ([bf702ef](https://github.com/grafana/tanka/commit/bf702ef1fb562be8f1e998e0468dd7e178f20cac))


### 🏗️ Build System

* **deps:** bump actions/checkout from 4.2.0 to 4.2.2 ([#1233](https://github.com/grafana/tanka/issues/1233)) ([cb5d0c8](https://github.com/grafana/tanka/commit/cb5d0c8cafc0d7b855e4210f0e64a205e3cec163))
* **deps:** bump dagger/dagger-for-github from 6.14.0 to 7.0.1 ([#1224](https://github.com/grafana/tanka/issues/1224)) ([932e7ce](https://github.com/grafana/tanka/commit/932e7ceecf85aa15b9f855eec47d62c4e8cd254f))
* **deps:** bump golang from 1.23.2 to 1.23.3 ([#1227](https://github.com/grafana/tanka/issues/1227)) ([576bfe5](https://github.com/grafana/tanka/commit/576bfe561c39c783cfe6e1b92918d5483954a060))
* **deps:** bump golang.org/x/term from 0.25.0 to 0.26.0 ([#1223](https://github.com/grafana/tanka/issues/1223)) ([70d96f8](https://github.com/grafana/tanka/commit/70d96f8c1590563aa33a9ce054d484f22e150cc5))
* **deps:** bump golang.org/x/text from 0.19.0 to 0.20.0 ([#1222](https://github.com/grafana/tanka/issues/1222)) ([b8119ad](https://github.com/grafana/tanka/commit/b8119adc6a5a893d755e01653682dc7bec754f32))
* **deps:** bump JamesIves/github-pages-deploy-action from 4.6.8 to 4.6.9 ([#1225](https://github.com/grafana/tanka/issues/1225)) ([e754340](https://github.com/grafana/tanka/commit/e754340c4fc6a8ed7b0f12830b1b573bf591f9b4))
* **deps:** bump the dagger-dependencies group in /dagger with 3 updates ([#1235](https://github.com/grafana/tanka/issues/1235)) ([7023072](https://github.com/grafana/tanka/commit/70230726ab7e42f8716597174f1b8d2ef9eb5bce))
* **deps:** bump the dagger-dependencies group in /dagger with 9 updates ([#1221](https://github.com/grafana/tanka/issues/1221)) ([ef52a66](https://github.com/grafana/tanka/commit/ef52a662b6c7dfb4b833115ad082323566e1eae7))
* **deps:** bump the docs-dependencies group in /docs with 2 updates ([#1226](https://github.com/grafana/tanka/issues/1226)) ([24eeca3](https://github.com/grafana/tanka/commit/24eeca32610d1cf668930558ac970161956d2393))
* **deps:** bump the docs-dependencies group in /docs with 2 updates ([#1234](https://github.com/grafana/tanka/issues/1234)) ([fe13459](https://github.com/grafana/tanka/commit/fe134590c8a0efd25ad2fe916dd7917b5be2d5a5))


### 🤖 Continuous Integration

* prevent breaking change from creating major release &lt; 1.0.0 ([#1231](https://github.com/grafana/tanka/issues/1231)) ([1f34a6e](https://github.com/grafana/tanka/commit/1f34a6e5693af10bf0a0d243b51e87be4d017969))
* add release-please for release-automation ([#1195](https://github.com/grafana/tanka/issues/1195)) ([6918cec](https://github.com/grafana/tanka/commit/6918ceccee590e225deb1466fa202211a8a554a6))


## 0.23.1 (2022-09-28)

### Bug Fixes/Enhancements

- **export**: Fix `getSnippetHash` not considering all files
  **[#765](https://github.com/grafana/tanka/pull/765)**

## 0.23.0 (2022-09-26)

### Features

- **cli/tanka**: Add new `--auto-approve=(always|never|if-no-changes)` option to the `apply` command
  **[#754](https://github.com/grafana/tanka/pull/754)**
- **cli/export**: Expand merging capabilities with new `--merge-strategy` flag
  **[#760](https://github.com/grafana/tanka/pull/760)**

### Bug Fixes/Enhancements

- **cli/tanka**: Use exact match to find context from API server
  **[#750](https://github.com/grafana/tanka/pull/750)**
- **helm**: Handle dirs missing the `Chart.yaml` file
  **[#752](https://github.com/grafana/tanka/pull/752)**
- **export**: `getSnippetHash`: Use regexp instead of parsing whole AST for performance
  **[#758](https://github.com/grafana/tanka/pull/758)**

## 0.22.1 (2022-06-15)

### Bug Fixes/Enhancements

- **helm**: Fix `vendor --prune` deleting charts with a custom directory
  **[#717](https://github.com/grafana/tanka/pull/717)**
- **helm**: Add validation at vendoring time for invalid chart names
  **[#718](https://github.com/grafana/tanka/pull/718)**
- **helm**: Fix cross-device link error when tmp is mounted on a different device
  **[#720](https://github.com/grafana/tanka/pull/720)**

## 0.22.0 (2022-06-03)

### Features

- **cli**: Add lint command
  **[#592](https://github.com/grafana/tanka/pull/592)**
- **cli**: Support a diff-strategy of "none" for "tk apply" to suppress diffing
  **[#700](https://github.com/grafana/tanka/pull/700)** (**jphx**)
- **cli**: Add a fallback to inline environment when path doesn't exist
  **[#637](https://github.com/grafana/tanka/pull/637)** (**josephglanville**)
- **kubectl**: Support interactive diff utilities
  **[#690](https://github.com/grafana/tanka/pull/690)** (**partcyborg**)
- **helm**: Allow defining a custom dir for each chart
  **[#706](https://github.com/grafana/tanka/pull/706)**
- **helm**: Add `--prune` option to the vendor command
  **[#707](https://github.com/grafana/tanka/pull/707)**
- **helm**: Check for output dir conflicts
  **[#710](https://github.com/grafana/tanka/pull/710)**
- **cli/tanka**: Adds support for contextNames in tk env subcommands
  **[#704](https://github.com/grafana/tanka/pull/704)** (**Nashluffy**)

### Bug Fixes/Enhancements

- **helm**: Compare semvers when checking if existing chart is up-to-date
  **[#702](https://github.com/grafana/tanka/pull/702)** (**kklimonda-fn**)
- **tanka**: Omit empty `apiServer` or `contextNames` when listing environments
  **[#709](https://github.com/grafana/tanka/pull/709)**
- **export**: Fix caching in case of missing import
  **[#712](https://github.com/grafana/tanka/pull/712)**
- **helm**: Tighten validations for `add` and `add-repo` commands
  **[#713](https://github.com/grafana/tanka/pull/713)**
- **cli/export**: Un-hide the memory ballast setting
  **[#714](https://github.com/grafana/tanka/pull/714)**

## 0.21.0 (2022-04-28)

### Features

- **cli**: Add Apple Silicon binary
  **[#685](https://github.com/grafana/tanka/pull/685)** (**BeyondEvil**)
- **tanka/cli**: Add server-side apply mode
  **[#651](https://github.com/grafana/tanka/pull/651)** (**smuth4**)
- **tanka**: Adds support for specifying valid context names for an environment
  **[#674](https://github.com/grafana/tanka/pull/674)** (**Nashluffy**)

### Bug Fixes/Enhancements

- **cli**: Remove backticks from -inject-labels flag desc
  **[#688](https://github.com/grafana/tanka/pull/688)** (**colega**)
- **tanka**: Fix target must be a non-nil pointer
  **[#684](https://github.com/grafana/tanka/pull/684)** (**maoueh**)
- **tanka**: Upgrade to Go 1.18 + Upgrade dependencies
  **[#697](https://github.com/grafana/tanka/pull/697)**

## 0.20.0 (2022-02-01)

### Features

- **jsonnet**: Update `go-jsonnet` to version 0.18.0
  **[#660](https://github.com/grafana/tanka/pull/660)**
- **cli**: Add `--dry-run` kubectl option
  **[#667](https://github.com/grafana/tanka/pull/667)**
- **helm**: Add option to pass `--skip-tests`
  **[#654](https://github.com/grafana/tanka/pull/654)** (**jouve**)
- **export**: Introduce a configurable memory ballast
  **[#669](https://github.com/grafana/tanka/pull/669)**

## 0.19.0 (2021-11-22)

### Notice

The go.yaml library's version lock was removed. Sequence items in YAML generated from the `manifestYamlFromJson` native function will have a different indent level.

If you are exporting manifests from multiple environments with `tk export` and you wish to do it gradually, you can do it using the `--selector` argument. Here's an example where environments have a `cluster` label:

```console
// Export the dev cluster with the new version
tk-new export outputs-dir tanka-dir --merge --selector cluster=dev
// Export other clusters with the old version
tk export outputs-dir tanka-dir --merge --selector cluster!=dev
```

### Bug Fixes

- **helm**: match `Add()` and `AddRepos()` and correct typos
  **[#641](https://github.com/grafana/tanka/pull/641)** (**redradrat**)
- **yaml**: Remove yaml.v3's version lock
  **[#643](https://github.com/grafana/tanka/pull/643)**

## 0.18.2 (2021-10-14)

### Features

- **cli**: Add `--max-stack` jsonnet option
  **[#619](https://github.com/grafana/tanka/pull/619)**

### Bug Fixes/Enhancements

- **cli**: If there's a full match on an inline environment name, use it
  **[#620](https://github.com/grafana/tanka/pull/620)**
- **cli**: Add instructions to use `--name` on multiple envs error
  **[#621](https://github.com/grafana/tanka/pull/621)**
- **export**: Remove unnecessary `os.Stat` in eval cache
  **[#624](https://github.com/grafana/tanka/pull/624)**
- **tanka**: Upgrade to Go 1.17
  **[#625](https://github.com/grafana/tanka/pull/625)**
- **jsonnet**: Fix `std.thisFile`
  **[#626](https://github.com/grafana/tanka/pull/626)**

## 0.18.1 (2021-10-04)

### Bug Fixes

- **kubernetes**: Fix api-resources table parsing
  **[#605](https://github.com/grafana/tanka/pull/605)**
- **yaml**: Revert yaml.v3 bump due to changes to indent
  **[#616](https://github.com/grafana/tanka/pull/616)**

## 0.18.0 (2021-10-01)

### Features

- **export**: Implement environment caching for `tk export`
  **[#603](https://github.com/grafana/tanka/pull/603)**
- **cli**: Allow partial matches in the --name option
  **[#613](https://github.com/grafana/tanka/pull/613)**

### Bug Fixes

- **tanka**: Check executable prefix before calling stat
  **[#601](https://github.com/grafana/tanka/pull/601)**  (**neerolyte**)
- **cli**: Add hint to inline environment error
  **[#606](https://github.com/grafana/tanka/pull/606)**
- **cli**: Bump cli to `0.2.0`
  **[#611](https://github.com/grafana/tanka/pull/611)**
- **cli**: Add check to prevent using `spec.json` and inline envs simultaneously
  **[#614](https://github.com/grafana/tanka/pull/614)**

## 0.17.3 (2021-08-16)

### Features

- **docker**: Add Kustomize binary
  **([#597](https://github.com/grafana/tanka/pull/597))**

## 0.17.2 (2021-08-10)

### Bug Fixes

- **export**: Add more context when extract fails
  **([#583](https://github.com/grafana/tanka/pull/583))**
- **tanka**: Do not remove `data`, hide it
  **([#585](https://github.com/grafana/tanka/pull/585))**

## 0.17.1 (2021-07-08)

### Bug Fixes

- **cli**: Preserve compatibility for `tk init --k8s=false`
  **([#582](https://github.com/grafana/tanka/pull/582))** (**harmjanblok**)

## 0.17.0 (2021-07-02)

:tada: Big shout out to the community in this release, well done!

### Features

- **helm**: Add support to specify `--kube-version`
  **([#578](https://github.com/grafana/tanka/pull/578))** (**@olegmayko**)
- **kubectl**: Add "validate" diff strategy with `kubectl diff --server-side`
  **([#538](https://github.com/grafana/tanka/pull/538))**

### Bug Fixes

- **helm**: Pass multiple `--api-versions` flags
  **([#576](https://github.com/grafana/tanka/pull/576))** (**@jtdoepke**)
- **jsonnet**: Handle TLA code properly
  **([#574](https://github.com/grafana/tanka/pull/574))** (**@mihaitodor**)
- **export**: Make `--format` respect "/" in template actions
  **([#572](https://github.com/grafana/tanka/pull/572))** (**@dewe**)


## 0.16.0 (2021-06-01)

#### :sparkles: Tanka now defaults to [`k8s-alpha`](https://github.com/jsonnet-libs/k8s-alpha)

`tk init` will now install `k8s-alpha` as the default library for `k.libsonnet`. It is currently defaults to Kubernetes v1.20 however you can pick your own version or disable it:

```console
tk init --k8s=1.18
tk init --k8s=false
```

### Features

- **cli** :sparkles:: `tk init` now defaults to [`k8s-alpha`](https://github.com/jsonnet-libs/k8s-alpha)
  **([#563](https://github.com/grafana/tanka/pull/563))**

### Bug Fixes

- **kubernetes**: Remove resources with altered state
  **([#539](https://github.com/grafana/tanka/pull/539))** (**@StevenPG**)


## 0.15.1 (2021-04-27)

### Features

- **helm**: Add support for `--no-hooks` switch in Helm template
  **([#545](https://github.com/grafana/tanka/pull/545))** (**@PatTheSilent**)
- **export**: Only call FindEnvs once
  **([#553](https://github.com/grafana/tanka/pull/553))**

### Bug Fixes

- **kubernetes**: Don't fail on listing namespaces
  **([#549](https://github.com/grafana/tanka/pull/549))**

## 0.15 (2021-03-22)

Half the changes introduced in this version come from the community, great job y'all!

#### :warning: Pruning label changed

With enabling pruning on inline environments
([#511](https://github.com/grafana/tanka/pull/511)) we fixed pruning. Instead of just
setting the prune label `tanka.dev/environment` to the environment name, Tanka now sets it
to a hash of the environment name and path it is on.

This solves 2 problems:

* Ensures pruning works properly on inline environments.
* Label values in Kubernetes have a 63 characters limit, environment names can be longer.

The effect of this is that all environments using `spec.injectLabels` will show a diff
on the `tanka.dev/environment` label. To ensure a proper migration, execute `tk apply` and
`tk prune` with Tanka v0.14 before running v0.15 so all stale objects are pruned before
the label changes.

Thanks **@craigfurman** for pulling this together.

### Features

- **cli**: Add  `tk env add|set --inject-labels` flag
  **([#505](https://github.com/grafana/tanka/pull/505))** (**@curusarn**)
- **cli**: Add `tk diff --exit-zero` flag
  **([#506](https://github.com/grafana/tanka/pull/506))** (**@craigfurman**)
- **cli**: `tk env list` sorts environments by name
  **([#521](https://github.com/grafana/tanka/pull/521))**
- **cli**: Pruning warns before deleting namespaces
  **([#531](https://github.com/grafana/tanka/pull/531))**
- **cli**: Add `tk status --name` flag and sort Spec.data
  **([#533](https://github.com/grafana/tanka/pull/533))**

* **tooling**: `tk tool imports` works on both files and paths
  **([#517](https://github.com/grafana/tanka/pull/517))**
* **kubernetes**: support .metadata.generateName
  **([#529](https://github.com/grafana/tanka/pull/529))** (**@wojciechka**)
* **helm**: Only update helm repositories when necessary
  **([#535](https://github.com/grafana/tanka/pull/535))** (**@craigfurman**)

### Bug Fixes

- **cli** :sparkles:: Enable pruning on inline environments
  **([#511](https://github.com/grafana/tanka/pull/511))** (**@craigfurman**)
- **cli**: Do not silently fail on find/List
  **([#515](https://github.com/grafana/tanka/pull/515))**
- **cli**: Split diff and non-diff output
  **([#537](https://github.com/grafana/tanka/pull/537))** (**@craigfurman**)

* **tooling**: `tk tool imports` shows path info to error message
  **([#518](https://github.com/grafana/tanka/pull/518))**
* **jsonnet**: TLA in export panic
  **([#519](https://github.com/grafana/tanka/pull/519))** (**@morlay**)

## 0.14 (2021-02-03)

#### :building_construction: Multiple inline environments

As a next step in the inline environment area, this release supports multiple inline
environments. In case there are multiple environments in your workflow, you can use
`--name` to specify the environment you want to diff or apply.

```console
tk apply --name us-central1 environments/dev
tk diff --name europe-west2 environments/prod
```

#### :hammer: Export multiple environments

As part of Grafana Labs' continuous delivery setup, we developed a fast and effective way
to export all our environments. In v0.14, we have built this into `tk export`.

> :warning: breaking change: the arguments for `tk export` have switched places!

`path` to an environment can be added multiple times:

```console
tk export <outputDir> <path> [<path>...] [flags]
```

Some examples:

```bash
# Format based on environment {{env.<...>}}
$ tk export exportDir environments/dev/ --format '{{env.metadata.labels.cluster}}/{{env.spec.namespace}}//{{.kind}}-{{.metadata.name}}'
# Export multiple environments
$ tk export exportDir environments/dev/ environments/qa/
# Recursive export
$ tk export exportDir environments/ --recursive
# Recursive export with labelSelector
$ tk export exportDir environments/ -r -l team=infra
```

### Features

- **tanka** :sparkles:: Handle multiple inline environments
  **([#476](https://github.com/grafana/tanka/pull/476))**
- **jsonnet**: Vendor jsonnet v0.17.0
  **([#445](https://github.com/grafana/tanka/pull/445))**

* **cli**: Extend Tanka with scripts through `tk-` prefix on PATH
  **([#412](https://github.com/grafana/tanka/pull/412))**
* **cli** :sparkles:: Export multiple environments with a single `tk export` command
  **([#450](https://github.com/grafana/tanka/pull/450))**
* **cli**: Initialize inline environments
  **([#451](https://github.com/grafana/tanka/pull/451))**
* **cli**: Add Helm Chart repositories with `tk tool charts add-repo`
  **([#455](https://github.com/grafana/tanka/pull/455))**
* **cli**: Add `--with-prune` option for `tk diff`
  **([#469](https://github.com/grafana/tanka/pull/469))** (**@curusarn**)

- **api**: `Loader` interface
  **([#459](https://github.com/grafana/tanka/pull/459),
  [#467](https://github.com/grafana/tanka/pull/467))**
- **api**: Faster environment discovery and faster `tk env list`
  **([#468](https://github.com/grafana/tanka/pull/468))**

### Bug Fixes

- **jpath**: Support nested calling again
  **([#456](https://github.com/grafana/tanka/pull/456))**
- **cli**: Ensure TLACode works with `EvalScript`
  **([#464](https://github.com/grafana/tanka/pull/464))**
- **jsonnet**: Restore tk.env
  **([#482](https://github.com/grafana/tanka/pull/482),
  [#498](https://github.com/grafana/tanka/pull/498))**

### BREAKING

- **cli**: The argument order of `tk export` changed due to 
  **[#450](https://github.com/grafana/tanka/pull/450)**:

```console
# old:
$ tk export <environment> <outputDir>

# new:
$ tk export <outputDir> <environment> [<environment...>]
```

## 0.13 (2020-12-11)

#### :building_construction: Inline environments

One of the most debated features of the past months has landed: defining Tanka
Environments inline. It is now possible to leverage all powerful Jsonnet
concepts to modify your Tanka Environments. See
https://tanka.dev/inline-environments for more details.

#### :wheel_of_dharma: Kustomize support

In 0.12 we brought in [Helm support](#wheel_of_dharma-helm-support), similarly
Tanka now also comes with Kustomize support.

* We have refactored `helm-util` into
  [`tanka-util`](https://github.com/grafana/jsonnet-libs/blob/master/tanka-util)
  to support both `helm.template()` and `kustomize.build()` use cases from a
  common base.
* Jsonnet-native overwriting of Kustomizations

Have a look at https://tanka.dev/kustomize on how to use all this goodness.
Also https://tanka.dev/helm has been updated to match the library changes.

> This feature is currently experimental. We believe it is feature complete, but
> further usage in the field may lead to adjustments

#### :sparkles: Export `JSONNET_PATH`

Tanka :heart: Jsonnet, and so do you. With this release, you can now access the
`JSONNET_PATH` that Tanka uses to find all libraries. Try something this in your
environment:

```console
$ JSONNET_PATH=$(tk tool jpath environments/prometheus) jsonnet-lint environments/prometheus/main.jsonnet
```

#### :speech_balloon: Github Discussions

The Tanka project is trying out GitHub Discussions as the primary support channel:

- :mag: It is searchable, so information never gets lost in Slack again
- :busts_in_silhouette: No longer sign-up for two platforms
- :mega: Reach both, the team and other community members

Head over to https://github.com/grafana/tanka/discussions and start the discussion!

### Features

- **jsonnet**: Allow alternative entrypoints
  **([#389](https://github.com/grafana/tanka/pull/389))**
- **jsonnet** :sparkles:: Support for inline environment
  **([#403](https://github.com/grafana/tanka/pull/403))**
- **jsonnet, cli** :sparkles:: `tk tool jpath` can be used to export `JSONNET_PATH`
  **([#427](https://github.com/grafana/tanka/pull/427))**
- **jsonnet, docker**: Add `openssh-client` to Docker image
  **([#429](https://github.com/grafana/tanka/pull/429))** (**@xvzf**)

* **k8s** :sparkles:: Render Kustomize into Jsonnet
  **([#422](https://github.com/grafana/tanka/pull/422))**
* **k8s**: Add `metadata.Namespace` directive, always the path relative to the project root
  **([#435](https://github.com/grafana/tanka/pull/435))**

- **helm**: Chart tool: Check chart versions and update accordingly
  **([#420](https://github.com/grafana/tanka/pull/420))** (**@craigfurman**)
- **helm,docker**: Add `helm` client to Docker image
  **([#430](https://github.com/grafana/tanka/pull/430))** (**@ducharmemp**)

* **api**: Introduce the concept of Evaluators
  **([#431](https://github.com/grafana/tanka/pull/431))**


### Bug Fixes

- **helm**: Chart tool: Detect already pulled charts
  **([#402](https://github.com/grafana/tanka/pull/402))** (**justinwalz**)
- **helm**: Chart tool: Use new URL for stable helm repo
  **([#425](https://github.com/grafana/tanka/pull/425))**

* **cli**: Environment path as name relative to the project root
  **([#404](https://github.com/grafana/tanka/pull/404))** (**mwasilew2**)
* **cli**: Normalize `tk fmt` paths on Windows
  **([#411](https://github.com/grafana/tanka/pull/411))** (**nlowe**)
* **cli**: Confirmation prompts on Windows
  **([#413](https://github.com/grafana/tanka/pull/413))** (**nlowe**)


## 0.12 (2020-10-05)

Like good wine, some things need time. After 3 months of intense development we
have another Tanka release ready:

#### :wheel_of_dharma: Helm support

This one is huge! Tanka can now **load Helm Charts**:

- [`helm-util`](https://github.com/grafana/jsonnet-libs/tree/master/helm-util)
  provides `helm.template()` to load them from inside Jsonnet
- Declarative vendoring using `tk tool charts`
- Jsonnet-native overwriting of chart contents

Just by upgrading to 0.12, you have access to every single Helm chart on the
planet, right inside of Tanka! Read more on https://tanka.dev/helm

> This feature is currently experimental. We believe it is feature complete, but
> further usage in the field may lead to adjustments

#### :house: Top Level Arguments

Tanka now supports the `--tla-str` and `--tla-code` flags from the `jsonnet` cli
to late-bind data into the evaluation in a well-defined way. See
https://tanka.dev/jsonnet/injecting-values for more details.

#### :sparkles: Inline Eval

Ever wanted to pull another value out of Jsonnet that does not comply to the
Kubernetes object rules Tanka imposes onto everything? Wait no longer and use
`tk eval -e`:

```console
$ tk eval environments/prometheus -e prometheus_rules
```

Above returns `$.prometheus_rules` as JSON. Every Jsonnet selector is supported:

```console
$ tk eval environments/prometheus -e 'foo.bar[0]'
```

### Features

- **k8s, jsonnet** :sparkles:: Support for [Helm](https://helm.sh). In combination with
  [`helm-util`](https://github.com/grafana/jsonnet-libs/tree/master/helm-util),
  Tanka can now load resources from Helm Charts.
  **([#336](https://github.com/grafana/tanka/pull/336))**
- **k8s**: Default metadata from `spec.json`
  **([#366](https://github.com/grafana/tanka/pull/366))**

* **helm**: Charttool: Adds `tk tool charts` for easy management of vendored
  Helm charts **([#367](https://github.com/grafana/tanka/pull/367))**,
  **([#369](https://github.com/grafana/tanka/pull/369))**
* **helm**: Require Helm Charts to be available locally
  **([#370](https://github.com/grafana/tanka/pull/370))**
* **helm**: Configurable name format
  **([#381](https://github.com/grafana/tanka/pull/381))**

- **cli**: Filtering (`-t`) now supports negative expressions (`-t !deployment/.*`) to exclude resources
  **([#339](https://github.com/grafana/tanka/pull/339))**
- **cli** :sparkles:: Inline eval (Use `tk eval -e` to extract nested fields)
  **([#378](https://github.com/grafana/tanka/pull/378))**
- **cli**: Custom paging (`PAGER` env var)
  **([#373](https://github.com/grafana/tanka/pull/373))**
- **cli**: Predict plain directories if outside a project
  **([#357](https://github.com/grafana/tanka/pull/357))**

* **jsonnet** :sparkles:: Top Level Arguments can now be specified using `--tla-str` and
  `--tla-code` **([#340](https://github.com/grafana/tanka/pull/340))**

### Bug Fixes

- **yaml**: Pin yaml library to v2.2.8 to avoid whitespace changes
  **([#386](https://github.com/grafana/tanka/pull/386))**
- **cli**: Actually respect `TANKA_JB_PATH`
  **([#350](https://github.com/grafana/tanka/pull/350))**
- **k8s**: Update `kubectl v1.18.0` warning
  **([#371](https://github.com/grafana/tanka/pull/371))**

* **jsonnet**: Load `main.jsonnet` using full path. This makes `std.thisFile`
  usable **([#370](https://github.com/grafana/tanka/pull/370))**
* **jsonnet**: Import path resolution now works on Windows
  **([#331](https://github.com/grafana/tanka/pull/331))**
* **jsonnet**: Arrays are now supported at the top level
  **([#321](https://github.com/grafana/tanka/pull/321))**

### BREAKING

- **api**: Struct based Go API: Modifies our Go API
  (`github.com/grafana/tanka/pkg/tanka`) to be based on structs instead of
  variadic arguments. This has no impact on daily usage of Tanka.
  **([#376](https://github.com/grafana/tanka/pull/376))**
- **jsonnet**: ExtVar flags are now `--ext-str` and `--ext-code` (were `--extVar` and `--extCode`)
  **([#340](https://github.com/grafana/tanka/pull/340))**

## 0.11.1 (2020-07-17)

This is a minor release with one bugfix and one minor feature.

### Features

- **process**: With 0.11.0, tanka started automatically adding namespaces to _all_ manifests it processed. We updated this to _not_
  add a namespace to cluster-wide object types in order to make handling of these resources more consistent in different workflows. **([#320](https://github.com/grafana/tanka/pull/320))**

### Bug Fixes

- **export**: Fix inverted logic while checking if a file already exists. This broke `tk export` entirely.
  **([#317](https://github.com/grafana/tanka/pull/317))**

## 0.11.0 (2020-07-07)

2 months later and here we are with another release! Packed with many
detail-improvements, this is what we want to highlight:

#### :sparkles: Enhanced Kubernetes resource handling

From now on, Tanka handles the resources it extracts from your Jsonnet output in
an enhanced way:

1. **Lists**: Contents of lists, such as `RoleBindingList` are automatically
   flattened into the resource stream Tanka works with. This makes sure they are
   properly labeled for garbage collection, etc.
2. **Default namespaces**: While you could always define the default namespace
   (the one for resources without an explicit one) in `spec.json`, this
   information is now also persisted into the YAML returned by `tk show` and `tk export`.
   See https://tanka.dev/namespaces for more information.

#### :hammer: More powerful exporting

`tk export` can now do even more than just writing YAML files to disk:

1. `--extension` can be used to control the file-extension (defaults to `.yaml`)
2. When you put a `/` in your `--format` for the filename, Tanka creates a
   directory or you. This allows e.g. sorting by namespace:
   `--format='{{.metadata.namespace}}/{{.kind}}-{{.metadata.name}}'`
3. Using `--merge`, you can export multiple environments into the same directory
   tree, so you get the full YAML picture of your entire cluster!

#### :fax: Easier shell scripting

The `tk env list` command now has a `--names` option making it easy to operate on multiple environments:

```bash
# diff all environments:
for e in $(tk env list --names); do
  tk diff $e;
done
```

Also, to use a more granular subset of your environments, you can now use
`--selector` / `-l` to match against `metadata.labels` of defined in your
`spec.json`:

```bash
$ tk env list -l status=dev
```

### Features

- **cli**: `tk env list` now supports label selectors, similar to `kubectl get -l` **([#295](https://github.com/grafana/tanka/pull/295))**
- **cli**: If `spec.apiServer` of `spec.json` lacks a protocol, it now defaults
  to `https` **([#289](https://github.com/grafana/tanka/pull/289))**
- **cli**: `tk delete` command to teardown environments
  **([#313](https://github.com/grafana/tanka/pull/313))**

* **cli**: Support different file-extensions than `.yaml` for `tk export`
  **([#294](https://github.com/grafana/tanka/pull/394))** (**@marthjod**)
* **cli**: Support creating sub-directories in `tk export`
  **([#300](https://github.com/grafana/tanka/pull/300))** (**@simonfrey**)
* **cli**: Allow writing into existing folders during `tk export`
  **([#314](https://github.com/grafana/tanka/pull/314))**

- **tooling**: `tk tool imports` now follows symbolic links
  **([#302](https://github.com/grafana/tanka/pull/302))**,
  **([#303](https://github.com/grafana/tanka/pull/303))**

* **process**: `List` types are now unwrapped by Tanka itself
  **([#306](https://github.com/grafana/tanka/pull/306))**
* **process**: Automatically set `metadata.namespace` to the value of
  `spec.namespace` if not set from Jsonnet
  **([#312](https://github.com/grafana/tanka/pull/312))**

### Bug Fixes

- **jsonnet**: Using `import "tk"` twice no longer panics
  **([#290](https://github.com/grafana/tanka/pull/290))**
- **tooling**: `tk tool imports` no longer gets stuck when imports are recursive
  **([#298](https://github.com/grafana/tanka/pull/298))**
- **process**: Fully deterministic recursion, so that error messages are
  consistent **([#307](https://github.com/grafana/tanka/pull/307))**

## 0.10.0 (2020-05-07)

New month, new release! And this one ships with a long awaited feature:

#### :sparkles: Garbage collection

Tanka can finally clean up behind itself. By optionally attaching a
`tanka.dev/environment` label to each resource it creates, we can find these
afterwards and purge those removed from the Jsonnet code. No more dangling
resources!

> :warning: Keep in mind this is still experimental!

To get started, enable labeling in your environment's `spec.json`:

```diff
  "spec": {
+   "injectLabels": true,
  }
```

Don't forget to `tk apply` afterwards! From now on, Tanka can clean up using `tk prune`.

Docs: https://tanka.dev/garbage-collection

#### :boat: Logo

Tanka now has it's very own logo, and here it is:

<img src="docs/img/logo.svg" width="400px" />

#### :package: Package managers

Tanka is now present in some package managers, notably `brew` for macOS and the
AUR of ArchLinux! See the updated [install
instructions](https://tanka.dev/install#using-a-package-manager-recommended) to
make sure to use these if possible.

### Features:

- **cli**: `TANKA_JB_PATH` environment variable introduced to set the `jb`
  binary if required **([#272](https://github.com/grafana/tanka/pull/272))**.
  Thanks [@qckzr](https://github.com/qckzr)

* **kubernetes**: Garbage collection
  **([#251](https://github.com/grafana/tanka/pull/251))**

### Bug Fixes

- **kubernetes**: Resource sorting is now deterministic
  **([#259](https://github.com/grafana/tanka/pull/259))**

## 0.9.2 (2020-04-19)

Mini-release to fix an issue with our Makefile (required for packaging). No
changes in functionality.

### Bug Fixes

- **build**: Enable `static` Makefile target on all operating systems
  ([#262](https://github.com/grafana/tanka/pull/262))

## 0.9.1 (2020-04-08)

Small patch release to fix a `panic` issue with `tk apply`.

### Bug Fixes

- **kubernetes**: don't panic on failed diff
  **([#256](https://github.com/grafana/tanka/pull/256))**

## 0.9.0 (2020-04-07)

**This release includes a critical fix, update ASAP**.

Another Tanka release is here, just in time for Easter. Enjoy the built-in
[formatter](#sparkles-highlight-jsonnet-formatter-tk-fmt), much [more
intelligent apply](#rocket-highlight-sorting-during-apply) and several important
bug fixes.

#### :rotating_light: Alert: `kubectl diff` changes resources :rotating_light:

The recently released `kubectl` version `v1.18.0` includes a **critical issue**
that causes `kubectl diff` (and so `tk diff` as well) to **apply** the changes.

This can be very **harmful**, so Tanka decided to require you to **downgrade**
to `v1.17.x`, until the fix in `kubectl` version `v1.18.1` is released.

- Upstream issue: https://github.com/kubernetes/kubernetes/issues/89762)
- Unreleased fix: https://github.com/kubernetes/kubernetes/pull/89795

#### :sparkles: Highlight: Jsonnet formatter (`tk fmt`)

Since `jsonnetfmt` was [rewritten in Go
recently](https://github.com/google/go-jsonnet/pull/388), Tanka now ships it as
`tk fmt`. Just run `tk fmt .` to keep all Jsonnet files recursively formatted.

#### :rocket: Highlight: Sorting during apply

When using `tk apply`, Tanka now automatically **sorts** your objects
based on **dependencies** between them, so that for example
`CustomResourceDefinitions` created before being used, all in the same run. No
more partly failed applies!

### Features

- **kubernetes** :sparkles:: Objects are now sorted by dependency before `apply`
  **([#244](https://github.com/grafana/tanka/pull/244))**
- **cli**: Env var `TANKA_KUBECTL_PATH` can now be used to set a custom
  `kubectl` binary
  **([#221](https://github.com/grafana/tanka/pull/221))**
- **jsonnet** :sparkles: : Bundle `jsonnetfmt` as `tk fmt`
  **([#241](https://github.com/grafana/tanka/pull/241))**

* **docker**: The Docker image now includes GNU `less`, instead of the BusyBox
  one **([#232](https://github.com/grafana/tanka/pull/232))**
* **docker**: Added `kubectl`, `jsonnet-bundler`, `coreutils`, `git` and
  `diffutils` to the Docker image, so Tanka can be fully used in there.
  **([#243](https://github.com/grafana/tanka/pull/243))**

### Bug Fixes

- **cli**: The diff shown on `tk apply` is now colored again
  **([#216](https://github.com/grafana/tanka/pull/216))**

* **client**: The namespace patch file saved to a temporary location is now
  removed after run **([#225](https://github.com/grafana/tanka/pull/225))**
* **client**: Scanning for the correct context won't panic anymore, but print a
  proper error **([#228](https://github.com/grafana/tanka/pull/228))**
* **client**: Use `os.PathListSeparator` during context patching, so that Tanka
  also works on non-UNIX platforms (e.g. Windows)
  **([#242](https://github.com/grafana/tanka/pull/242))**

- **kubernetes** :rotating_light:: Refuse to diff on `kubectl` version `v1.18.0`, because of
  above mentioned unfixed issue
  **([#254](https://github.com/grafana/tanka/pull/254))**
- **kubernetes**: Apply no longer aborts when diff fails
  **([#231](https://github.com/grafana/tanka/pull/231))**
- **kubernetes** :sparkles:: Namespaces that will be created in the same run are now
  properly handled during `diff`
  **([#237](https://github.com/grafana/tanka/pull/237))**

### Other

- **cli**: Migrates from `spf13/cobra` to much smaller `go-clix/cli`. This cuts
  our dependencies to a minimum.
  **([#235](https://github.com/grafana/tanka/pull/235))**

## 0.8.0 (2020-02-13)
 (**@xvzf**)
The next big one is here! Feature packed with environment overriding and `tk export`. Furthermore lots of bugs were fixed, so using Tanka should be much
smoother now!

#### Highlight: Overriding `vendor` per Environment **([#198](https://github.com/grafana/tanka/pull/198))**

It is now possible, to have a `vendor/` directory managed by `jb` on an
environment basis: https://tanka.dev/libraries/overriding. This means you can
test out changes in libraries in single environments (like `dev`), without
affecting others (like `prod`).

#### Notice:

Changes done in the last release (v0.7.1) can cause indentation changes when
using `std.manifestYAMLFromJSON()`, related to bumping `gopkg.in/yaml.v2` to
`gopkg.in/yaml.v3`.  
Please encourage all your teammembers to upgrade to at least v0.7.1 to avoid
whitespace-only diffs on your projects.

### Features

- **cli**: `tk export` can be used to write all generated Kubernetes resources
  to `.yaml` files

### Bug Fixes

- **kubernetes**: Fail on `diff` when `kubectl` had an internal error
  **([#213](https://github.com/grafana/tanka/pull/213))**
- **kubernetes**: Stop injecting namespaces into wrong places:  
  Tanka was injecting the default namespace into resources of all kinds,
  regardless of whether they actually took one. This caused errors, so we
  stopped doing this. From now on, the default namespace will only be injected
  when the resource is actually namespaced.
  **([#208](https://github.com/grafana/tanka/pull/208))**

* **cli**: `tk diff` colors:  
  Before, the coloring was unstable when scrolling up and down. We fixed this by
  pressing CAPS-LOCK.  
  Furthermore, the output of `tk diff` now also works on light color schemes,
  without messing up the background color.
  **([#210](https://github.com/grafana/tanka/pull/210))**
* **cli**: Proper `--version` output:  
  The release binaries now show the real semver on `tk --version`, instead of
  the git commit sha. **([#201](https://github.com/grafana/tanka/pull/201))**
* **cli**: Print diff on apply again:  
  While refactoring, we accidentally forgot to dereference a pointer, so that
  `tk apply` showed a memory address instead of the actual differences, which
  was kinda pointless. **([#200](https://github.com/grafana/tanka/pull/200))**

## 0.7.1 (2020-02-06)

This is a smaller release focused on critical bug fixes and some other minor
enhancements. While features are included, none of them are significant, meaning
they are part of a patch release.

#### Critical: `parseYaml` works now

Before, `std.native('parseYaml')` did not work at all, a line of code got lost
during merge/rebase, resulting in `parseYaml` returning invalid data, that
Jsonnet could not process. This issue has been fixed in
**([#195](https://github.com/grafana/tanka/pull/195))**.

#### Jsonnet update

The built-in Jsonnet compiler has been upgraded to the lastest master
[`07fa4c0`](https://github.com/google/go-jsonnet/commit/07fa4c037b4ff8b5e601546cb5de4abecaf2651d).
In some cases, this should provide up to 50% more speed, especially when
`base64` is involved, which is now natively implemented.
**([#196](https://github.com/grafana/tanka/pull/196))**

### Features

- **cli**: `tk env set|add` has been extended by `--server-from-context`, which
  allows to parse `$KUBECONFIG` to find the apiServer's IP directly from that
  file, instead of having to manually specify it by hand.
  **([#184](https://github.com/grafana/tanka/pull/184))**
- **jsonnet**: `vendor` overrides:  
  It is now possible to have a `vendor/` directory per environment, so that
  updating upstream libraries can be done gradually.
  **([#185](https://github.com/grafana/tanka/pull/185))**
- **kubernetes**: disable `kubectl` validation:
  `tk apply` now takes `--validate=false` to pass that exact flag to `kubectl`
  as well, for disabling the integrated schema validation.
  **([#186](https://github.com/grafana/tanka/pull/186))**

### Bug Fixes

- **jsonnet, cli**: Stable environment name: The value of `(import "tk").env.name`
  does not anymore depend on how Tanka was invoked, but will
  always be the relative path from `<rootDir>` to the environment's directory.
  **([#182](https://github.com/grafana/tanka/pull/182))**
- **jsonnet**: The nativeFunc `parseYaml` has been fixed to actually return a
  valid result **([#195](https://github.com/grafana/tanka/pull/195))**

## 0.7.0 (2020-01-21)

The promised big update is here! In the last couple of weeks a lot has happened.

Grafana Labs [announced Tanka to the
public](https://grafana.com/blog/2020/01/09/introducing-tanka-our-way-of-deploying-to-kubernetes/),
and the project got a lot of positive feedback, shown both on HackerNews and in
a 500+ increase in GitHub stars!

While we do not ship big new features this time, we ironed out many annoyances
and made the overall experience a lot better:

#### Better website + tutorial ([#134](https://github.com/grafana/tanka/pull/134))

Our [new website](https://tanka.dev) is published! It does not only look super
sleek and performs like a supercar, we also revisited (and rewrote) the most of
the content, to provide especially new users a good experience.

This especially includes the **[new
tutorial](https://tanka.dev/tutorial/overview)**, which gives new and probably
even more experienced users a good insight into how Tanka is meant to be used.

#### :rotating_light::rotating_light: Disabling `import ".yaml"` ([#176](https://github.com/grafana/tanka/pull/176)) :rotating_light::rotating_light:

Unfortunately, we **had to disable the feature** that allowed to directly import
YAML files using the familiar `import` syntax, introduced in v0.6.0, because it
caused serious issues with `importstr`, which became unusable.

While our extensions to the Jsonnet language are cool, it is a no-brainer that
compatibility with upstream Jsonnet is more important. We will work with the
maintainers of Jsonnet to find a solution to enable both, `importstr` and
`import ".yaml"`

**Workaround:**

```diff
- import "foo.yaml"
+ std.parseYaml(importstr "foo.yaml")
```

#### `k.libsonnet` installation ([#140](https://github.com/grafana/tanka/pull/140))

Previously, installing `k.libsonnet` was no fun. While the library is required
for nearly every Tanka project, it was not possible to install it properly using
`jb`, manual work was required.

From now on, **Tanka automatically takes care of this**. A regular `tk init`
installs everything you need. In case you prefer another solution, disable this
new thing using `tk init --k8s=false`.

### Features

- **cli**, **kubernetes**: `k.libsonnet` is now automatically installed on `tk init` **([#140](https://github.com/grafana/tanka/pull/140))**:  
  Before, installing `k.libsonnet` was a time consuming manual task. Tanka now
  takes care of this, as long as `jb` is present on the `$PATH`. See
  https://tanka.dev/tutorial/k-lib#klibsonnet for more details.
- **cli**: `tk env --server-from-context`:  
  This new flag allows to infer the cluster IP from an already set up `kubectl`
  context. No need to remember IP's anymore – and they are even autocompleted on
  the shell. **([#145](https://github.com/grafana/tanka/pull/145))**
- **cli**, **jsonnet**: extCode, extVar:  
  `-e` / `--extCode` and `--extVar` allow using `std.extVar()` in Tanka as well.
  In general, `-e` is the flag to use, because it correctly handles all Jsonnet
  types (string, int, bool). Strings need quoting!
  **([#178](https://github.com/grafana/tanka/pull/178))**

* **jsonnet**: The contents of `spec.json` are now accessible from Jsonnet using
  `(import "tk").env`. **([#163](https://github.com/grafana/tanka/pull/163))**
* **jsonnet**: Lists (`[ ]`) are now fully supported, at an arbitrary level of
  nesting! **([#166](https://github.com/grafana/tanka/pull/166))**

### Bug Fixes

- **jsonnet**: `nil` values are ignored from the output. This allows to disable
  objects using the `if ... then {}` pattern, which returns nil if `false`
  **([#162](https://github.com/grafana/tanka/pull/162))**.
- **cli**: `-t` / `--target` is now case-insensitive
  **([#130](https://github.com/grafana/tanka/pull/130))**

---

## 0.6.1 (2020-01-06)

First release of the new year! This one is a quick patch that lived on master
for some time, fixing an issue with the recent "missing namespaces" enhancement
leading to `apply` being impossible when no namespace is included in Jsonnet.

More to come soon :D

---

## 0.6.0 (2019-11-27)

It has been quite some time since the last release during which Tanka has become
much more mature, especially regarding the code quality and structure.

Furthermore, Tanka has just hit the 100 Stars :tada:

Notable changes include:

#### API ([#97](https://github.com/grafana/tanka/commit/c5edb8b0153ef991765f2f555c839b0f9a487e75))

The most notable change is probably the **Go API**, available at
`https://godoc.org/github.com/grafana/tanka/pkg/tanka`, which allows to use all
features of Tanka directly from any other Golang application, without needing to
exec the binary. The API is inspired by the command line parameters and should
feel very similar.

#### Importing YAML ([#106](https://github.com/grafana/tanka/commit/8029efa44461b5f7ba83a218ccc45bd758c8a322))

It is now possible to import `.yaml` documents directly from Jsonnet. Just use
the familiar syntax `import "foo.yaml"` like you would with JSON.

#### Missing Namespaces ([#120](https://github.com/grafana/tanka/commit/3b9fac1563a75a571b512887602eb53f82e565bf))

Tanka now handles namespaces that are not yet created, in a more user friendly
way than `kubectl\*\* does natively.  
During diff, all objects of an in-existent namespace are shown as new and when
applying, namespaces are applied first to allow applying in a single step.

### Features

- **tool/imports**: import analysis using upstream jsonnet: Due to recent
  changes to google/jsonnet, we can now use the upstream compiler for static
  import analysis
  ([#84](https://github.com/grafana/tanka/commit/394cb12b28beb0ea05d065594b6cf5c3f92de5e4))
- **Array output**: The output of Jsonnet may now be an array of Manifests.
  Nested arrays are not supported yet.
  ([#112](https://github.com/grafana/tanka/commit/eb647793ff5515bc828e4f91186655c143bb6a04))

### Bug Fixes

- **Command Usage Guidelines**: Tanka now uses the [command description
  syntax](https://en.wikipedia.org/wiki/Command-line_interface#Command_description_syntax)
  ([#94](https://github.com/grafana/tanka/commit/13238e5941bd6e68f410d3938d1a285224c2f91d))
- **cli/env** resolved panic on missing `spec.json`
  ([#108](https://github.com/grafana/tanka/commit/9bd15e6b4226164efe45f50c9ed41c4a5673ea2d))

---

## 0.5.0 (2019-09-20)

This version adds a set of commands to manipulate environments (`tk env add, rm, set, list`) ([#73](https://github.com/grafana/tanka/pull/73)). The commands are
mostly `ks env` compatible, allowing `tk env` be used as a drop-in replacement
in scripts.

Furthermore, an error message has been improved, to make sure users can
differentiate between parse issues in `.jsonnet` and `spec.json`
([#71](https://github.com/grafana/tanka/pull/71)).

---

## 0.4.0 (2019-09-06)

After nearly a month, the next feature packed release of Tanka is ready!
Highlights include the new documentation website https://tanka.dev, regular
expression support for targets, diff histograms and several bug-fixes.

### Features

- **cli**: `tk show` now aborts by default, when invoked in a non-interactive
  session. Use `--dangerous-allow-redirect` to disable this safe-guard
  ([#47](https://github.com/grafana/tanka/issues/47)).
- **kubernetes**: Regexp Targets: It is now possible to use regular expressions
  when specifying the targets using `--target` / `-t`. Use it to easily select
  multiple objects at once: https://tanka.dev/targets/#regular-expressions
  ([#64](https://github.com/grafana/tanka/issues/64)).
- **kubernetes**: Diff histogram: Tanka now allows to summarize the differences
  between the live configuration and the local one, by using the unix
  `diffstat(1)` utility. Gain a sneek peek at a change using `tk diff -s .`!
  ([#67](https://github.com/grafana/tanka/issues/67))

### Bug Fixes

- **kubernetes**: Tanka does not fail anymore, when the configuration file
  `spec.json` is missing from an Environment. While you cannot apply or diff,
  the show operation works totally fine
  ([#56](https://github.com/grafana/tanka/issues/56),
  [#63](https://github.com/grafana/tanka/issues/63)).
- **kubernetes**: Errors from `kubectl` are now correctly passed to the user
  ([#61](https://github.com/grafana/tanka/issues/61)).
- **cli**: `tk diff` does not output useless empty lines (`\n`) anymore
  ([#62](https://github.com/grafana/tanka/issues/62)).

---

## 0.3.0 (2019-08-13)

Tanka v0.3.0 is here!

This version includes lots of tiny fixes and detail improvements, to make it easier for everyone to configure their Kubernetes clusters.

Enjoy target support, enhancements to the diff UX and an improved CLI experience.

### Features

The most important feature is **target support** ([#30](https://github.com/tbraack/tanka/issues/30)) ([caf205a](https://github.com/tbraack/tanka/commit/caf205a)): Using `--target=kind/name`, you can limit your working set to a subset of the objects, e.g. to do a staged rollout.

There where some other features added:

- **cli:** autoApprove, forceApply ([#35](https://github.com/tbraack/tanka/issues/35)) ([626b097](https://github.com/tbraack/tanka/commit/626b097)): allows to skip the interactive verification. Furthermore, `kubectl` can now be invoked with `--force`.
- **cli:** print deprecated warnings in verbose mode. ([#39](https://github.com/tbraack/tanka/issues/39)) ([6de170d](https://github.com/tbraack/tanka/commit/6de170d)): Warnings about the deprecated configs are only printed in verbose mode
- **kubernetes:** add namespace to apply preamble ([#23](https://github.com/tbraack/tanka/issues/23)) ([9e2d927](https://github.com/tbraack/tanka/commit/9e2d927)): The interactive verification now shows the `metadata.namespace` as well.
- **cli:** diff UX enhancements ([#34](https://github.com/tbraack/tanka/issues/34)) ([7602a19](https://github.com/tbraack/tanka/commit/7602a19)): The user experience of the `tk diff` subcommand has been improved:
  - if the output is too long to fit on a single screen, the systems `PAGER` is invoked
  - if differences are found, the exit status is set to `16`.
  - When `tk apply` is invoked, the diff is shown again, to make sure you apply what you want

### Bug Fixes

- **cli:** invalid command being executed twice ([#42](https://github.com/tbraack/tanka/issues/42)) ([28c6898](https://github.com/tbraack/tanka/commit/28c6898)): When the command failed, it was executed twice, due to an error in the error handling of the CLI.
- **cli**: config miss ([#22](https://github.com/tbraack/tanka/issues/22)) ([32bc8a4](https://github.com/tbraack/tanka/commit/32bc8a4)): It was not possible to use the new configuration format, due to an error in the config parsing.
- **cli:** remove datetime from log ([#24](https://github.com/tbraack/tanka/issues/24)) ([1e37b20](https://github.com/tbraack/tanka/commit/1e37b20))
- **kubernetes:** correct diff type on 1.13 ([#31](https://github.com/tbraack/tanka/issues/31)) ([574f946](https://github.com/tbraack/tanka/commit/574f946)): On kubernetes 1.13.0, `subset` was used, although `native` is already supported.
- **kubernetes:** Nil pointer deference in subset diff. ([#36](https://github.com/tbraack/tanka/issues/36)) ([f53c2b5](https://github.com/tbraack/tanka/commit/f53c2b5))
- **kubernetes:** sort during reconcile ([#33](https://github.com/tbraack/tanka/issues/33)) ([ab9c43a](https://github.com/tbraack/tanka/commit/ab9c43a)): The output of the reconcilation phase is now stable in ordering

---

## [0.2.0](https://github.com/tbraack/tanka/compare/v0.1.0...v0.2.0) (2019-08-07)

### Features

- **cli:** Completions ([#7](https://github.com/tbraack/tanka/issues/7)) ([aea3bdf](https://github.com/tbraack/tanka/commit/aea3bdf)): Tanka is now able auto-complete most of the command line arguments and flags. Supported shells are `bash`, `zsh` and `fish`.
- **cmd:** allow the baseDir to be passed as an argument ([#6](https://github.com/tbraack/tanka/issues/6)) ([55adf80](https://github.com/tbraack/tanka/commit/55adf80)), ([#12](https://github.com/tbraack/tanka/issues/12)) ([3248bb9](https://github.com/tbraack/tanka/commit/3248bb9)): `tk` **breaks** with the current behaviour and requires the baseDir / environment to be passed explicitely on the command line, instead of assuming it as `pwd`. This is because it allows more `go`-like UX. It is also very handy for scripts not needing to switch the directory.
- **kubernetes:** subset-diff ([#11](https://github.com/tbraack/tanka/issues/11)) ([13f6fdd](https://github.com/tbraack/tanka/commit/13f6fdd)): `tk diff` support for version below Kubernetes `1.13` is here :tada:! The strategy is called _subset diff_ and effectively compares only the fields already present in the config. This allows the (hopefully) most bloat-free experience possible without server side diff.
- **tooling:** import analysis ([#10](https://github.com/tbraack/tanka/issues/10)) ([ce2b0d3](https://github.com/tbraack/tanka/commit/ce2b0d3)): Adds `tk tool imports`, which allows to list all imports of a single file (even transitive ones). Optionally pass a git commit hash, to check whether any of the changed files is imported, to figure out which environments need to be re-applied.

---

## 0.1.0 (2019-07-31)

This release marks the begin of tanka's history :tada:!

As of now, tanka aims to nearly seemlessly connect to the point where [ksonnet](https://github.com/ksonnet/ksonnet) left.
The current feature-set is basic, but usable: The three main workflow commands are available (`show`, `diff`, `apply`), environments are supported, code-sharing is done using [`jb`](https://github.com/jsonnet-bundler/jsonnet-bundler).

Stay tuned!

### Features

- **kubernetes:** Show ([7c4bee8](https://github.com/tbraack/tanka/commit/7c4bee8)): Equivalent to `ks show`, allows previewing the generated yaml.
- **kubernetes:** Diff ([a959f38](https://github.com/tbraack/tanka/commit/a959f38)): Uses the `kubectl diff` to obtain a sanitized difference betweent the current and the desired state. Requires Kubernetes 1.13+
- **kubernetes:** Apply ([8fcb4c1](https://github.com/tbraack/tanka/commit/8fcb4c1)): Applies the changes to the cluster (like `ks apply`)
- **kubernetes:** Apply approval ([4c6414f](https://github.com/tbraack/tanka/commit/4c6414f)): Requires a typed `yes` to apply, gives the user the chance to verify cluster and context.
- **kubernetes:** Smart context ([2b3fd3c](https://github.com/tbraack/tanka/commit/2b3fd3c)): Infers the correct context from the `spec.json`. Prevents applying the correct config to the wrong cluster.
- Init Command ([ff8857c](https://github.com/tbraack/tanka/commit/ff8857c)): Initializes a new repository with the suggested directory structure.
