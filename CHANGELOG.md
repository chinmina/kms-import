# Changelog

## [2.0.0](https://github.com/chinmina/kms-import/compare/v1.2.4...v2.0.0) (2026-12-24)


### ⚠ BREAKING CHANGES

* The CLI now deletes the `--key-file` file after a successful import. Pass `--no-delete-key-material` to keep it. If the file cannot be deleted, the command exits with code 3 even though the import succeeded.

### Features

* delete the private key file after a successful import ([#92](https://github.com/chinmina/kms-import/issues/92)) ([c69b560](https://github.com/chinmina/kms-import/commit/c69b5609f0203bbf17b88939758ae736fa01ba17))

  The downloaded key still grants every permission of the app after it has been
  imported, and removing it was an easily forgotten manual step.

  - The file is kept if the import fails.
  - This is an ordinary delete, not a secure erase. `--no-delete-key-material` is there as an escape hatch if you need something different.
  - Applications that mount `cli.Command()` get the new default too.
  - Use the escape hatch if you use `--expires` and will need to reimport the same key.


### Bug Fixes

* **deps:** update go dependencies ([#90](https://github.com/chinmina/kms-import/issues/90)) ([e1461b5](https://github.com/chinmina/kms-import/commit/e1461b57f7a8f9020fb9cbe023d070f71c193af0))
* **deps:** update golangci/golangci-lint-action action to v10 ([#96](https://github.com/chinmina/kms-import/issues/96)) ([6e0501c](https://github.com/chinmina/kms-import/commit/6e0501c5572ed3919b2178a72f6e07dcd9bcfc1d))
* **deps:** update jdx/mise-action action to v5.6.2 ([#91](https://github.com/chinmina/kms-import/issues/91)) ([7da6cbe](https://github.com/chinmina/kms-import/commit/7da6cbe0f3ed9ca15ceb4b0348c498236ebed7f8))
* **deps:** update jdx/mise-action action to v5.7.0 ([#95](https://github.com/chinmina/kms-import/issues/95)) ([f05e527](https://github.com/chinmina/kms-import/commit/f05e527681de19e89d953556af8c16ce659b6e1f))
* **deps:** update mise packages ([#94](https://github.com/chinmina/kms-import/issues/94)) ([8c440ae](https://github.com/chinmina/kms-import/commit/8c440aeb63cdf6f36c74e1e24719331458e6c1cf))

## [1.2.4](https://github.com/chinmina/kms-import/compare/v1.2.3...v1.2.4) (2026-12-16)


### Bug Fixes

* **deps:** update dependency golangci-lint to v2.16.0 ([#87](https://github.com/chinmina/kms-import/issues/87)) ([8d092c4](https://github.com/chinmina/kms-import/commit/8d092c42f24b4d6fb58f56161e9c057f1ced6040))
* **deps:** update dependency goreleaser to v2.20.6 ([#88](https://github.com/chinmina/kms-import/issues/88)) ([da72963](https://github.com/chinmina/kms-import/commit/da72963b46bd037734032eb0a85c3b6f19a674e9))
* **deps:** update go dependencies ([#86](https://github.com/chinmina/kms-import/issues/86)) ([2ae4b35](https://github.com/chinmina/kms-import/commit/2ae4b3549abe63b41f8be87f5e5f53f96524b1d3))
* **deps:** update go dependencies ([#89](https://github.com/chinmina/kms-import/issues/89)) ([9be7ab6](https://github.com/chinmina/kms-import/commit/9be7ab6fad3e970d7025b469ba6f0f350984ede3))
* **deps:** update jdx/mise-action action to v5.6.0 ([#84](https://github.com/chinmina/kms-import/issues/84)) ([72749ca](https://github.com/chinmina/kms-import/commit/72749ca590acd4ceb7de562042f317a38e29923a))

## [1.2.3](https://github.com/chinmina/kms-import/compare/v1.2.2...v1.2.3) (2026-12-12)


### Bug Fixes

* **deps:** update dependency go to v1.27.5 ([#81](https://github.com/chinmina/kms-import/issues/81)) ([fc222ed](https://github.com/chinmina/kms-import/commit/fc222ed3e1916b85931a4518ddadfea290af7b32))
* **deps:** update dependency goreleaser to v2.20.5 ([#79](https://github.com/chinmina/kms-import/issues/79)) ([1a1d8e3](https://github.com/chinmina/kms-import/commit/1a1d8e35ab438895787a593ed20bdfdc5695e656))
* **deps:** update github actions ([#80](https://github.com/chinmina/kms-import/issues/80)) ([28feea4](https://github.com/chinmina/kms-import/commit/28feea4e5e33120b068f78d9591ffbf355d9c516))
* **deps:** update go dependencies ([#78](https://github.com/chinmina/kms-import/issues/78)) ([1059e10](https://github.com/chinmina/kms-import/commit/1059e1034026cb8c9a9205eb07594cf245079d20))
* **deps:** update go dependencies ([#83](https://github.com/chinmina/kms-import/issues/83)) ([8133fc2](https://github.com/chinmina/kms-import/commit/8133fc2883f235f95d0b27c1d5811ccd5ef50039))

## [1.2.2](https://github.com/chinmina/kms-import/compare/v1.2.1...v1.2.2) (2026-11-12)


### Bug Fixes

* **deps:** update dependency go to v1.27.4 ([#77](https://github.com/chinmina/kms-import/issues/77)) ([5f37bc8](https://github.com/chinmina/kms-import/commit/5f37bc8cf8ae038b2c17d2e7d7371b8f3b89085c))
* **deps:** update dependency goreleaser to v2.19.0 ([#70](https://github.com/chinmina/kms-import/issues/70)) ([710ff39](https://github.com/chinmina/kms-import/commit/710ff39d20cbf53348d88903ffa85989955d1508))
* **deps:** update dependency goreleaser to v2.20.0 ([#75](https://github.com/chinmina/kms-import/issues/75)) ([03768e9](https://github.com/chinmina/kms-import/commit/03768e921ebac6be40828612e4351bb5a11f5b40))
* **deps:** update go dependencies ([#69](https://github.com/chinmina/kms-import/issues/69)) ([ba58f26](https://github.com/chinmina/kms-import/commit/ba58f263c301cb36134556bb50cd9c7b89da2b16))
* **deps:** update go dependencies ([#73](https://github.com/chinmina/kms-import/issues/73)) ([3990f57](https://github.com/chinmina/kms-import/commit/3990f57a9f40f512e637d512517c3ef6af6ddfea))
* **deps:** update go dependencies ([#74](https://github.com/chinmina/kms-import/issues/74)) ([20c6718](https://github.com/chinmina/kms-import/commit/20c67186c741482924dfb4e4bb7055b14427edcf))
* **deps:** update jdx/mise-action action to v5.2.3 ([#67](https://github.com/chinmina/kms-import/issues/67)) ([dc29aaa](https://github.com/chinmina/kms-import/commit/dc29aaa699fdb65a596984490ae4dd17a916b139))
* **deps:** update jdx/mise-action action to v5.2.6 ([#72](https://github.com/chinmina/kms-import/issues/72)) ([70d62ab](https://github.com/chinmina/kms-import/commit/70d62ab59ef6171410714087e6033ac15d31bfe9))
* **deps:** update jdx/mise-action action to v5.2.7 ([#76](https://github.com/chinmina/kms-import/issues/76)) ([dd8a610](https://github.com/chinmina/kms-import/commit/dd8a6104c55cbef23d1c4fe6acf5e3eac63debcf))

## [1.2.1](https://github.com/chinmina/kms-import/compare/v1.2.0...v1.2.1) (2026-10-22)


### Bug Fixes

* **deps:** update dependency go to v1.27.3 ([#65](https://github.com/chinmina/kms-import/issues/65)) ([4503ddf](https://github.com/chinmina/kms-import/commit/4503ddf097390a9f5304f9ec7d35d51d8175a3c8))
* **deps:** update dependency golangci-lint to v2.15.0 ([#60](https://github.com/chinmina/kms-import/issues/60)) ([b0922c4](https://github.com/chinmina/kms-import/commit/b0922c423034336b5407af28bb8ebafeff8a3264))
* **deps:** update go dependencies ([#66](https://github.com/chinmina/kms-import/issues/66)) ([307caaa](https://github.com/chinmina/kms-import/commit/307caaa6e6c3102f835577eee117ae82922cf527))
* **deps:** update jdx/mise-action action to v5.2.0 ([#61](https://github.com/chinmina/kms-import/issues/61)) ([105cd1d](https://github.com/chinmina/kms-import/commit/105cd1d665fb50c69c085fa811c1e2ff11326360))

## [1.2.0](https://github.com/chinmina/kms-import/compare/v1.1.4...v1.2.0) (2026-10-20)


### Features

* **release:** publish Homebrew and Nix recipes ([#59](https://github.com/chinmina/kms-import/issues/59)) ([0c432fe](https://github.com/chinmina/kms-import/commit/0c432fe93cdfa2920158c2c5ab92a5095fc53866))


### Bug Fixes

* **deps:** pin dependencies ([#54](https://github.com/chinmina/kms-import/issues/54)) ([36fb099](https://github.com/chinmina/kms-import/commit/36fb099646037c8bd52f4d883c113464b19cf5b3))
* **deps:** update dependency go to v1.27.2 ([#57](https://github.com/chinmina/kms-import/issues/57)) ([50be716](https://github.com/chinmina/kms-import/commit/50be716921d48f6ed007b1069cb7654f76d4ad5d))
* **deps:** update go dependencies ([#52](https://github.com/chinmina/kms-import/issues/52)) ([d7142e8](https://github.com/chinmina/kms-import/commit/d7142e880b37ec1bf38204f5aed913c28938f54c))
* **deps:** update jdx/mise-action action to v5 ([#53](https://github.com/chinmina/kms-import/issues/53)) ([b16efb8](https://github.com/chinmina/kms-import/commit/b16efb890f5dc197f96d119d053e8d4756695482))
* **deps:** update mise packages ([#51](https://github.com/chinmina/kms-import/issues/51)) ([2bfa20a](https://github.com/chinmina/kms-import/commit/2bfa20a5fe0f4f4715c4f97f485ad23266638b9c))
* **deps:** update mise packages ([#58](https://github.com/chinmina/kms-import/issues/58)) ([3c976e0](https://github.com/chinmina/kms-import/commit/3c976e03ff711972ffd33f3cd666822fa055b2fc))

## [1.1.4](https://github.com/chinmina/kms-import/compare/v1.1.3...v1.1.4) (2026-09-21)


### Bug Fixes

* **deps:** update dependency goreleaser to v2.18.1 ([#49](https://github.com/chinmina/kms-import/issues/49)) ([48d6d5c](https://github.com/chinmina/kms-import/commit/48d6d5c3e987c4f1b41ebc53f65dd538347811d4))
* **deps:** update go dependencies ([#48](https://github.com/chinmina/kms-import/issues/48)) ([28ded99](https://github.com/chinmina/kms-import/commit/28ded99048b301bc87adcc9044d51e7a71914f21))

## [1.1.3](https://github.com/chinmina/kms-import/compare/v1.1.2...v1.1.3) (2026-09-06)


### Bug Fixes

* **cli:** clarify import success output ([#41](https://github.com/chinmina/kms-import/issues/41)) ([0a6d2f9](https://github.com/chinmina/kms-import/commit/0a6d2f991d18ad16b3e3ed4c7847ba749d081ff4))
* **deps:** update dependency go to v1.27.0 ([#38](https://github.com/chinmina/kms-import/issues/38)) ([f6a1990](https://github.com/chinmina/kms-import/commit/f6a199055745253f7d3b6bd815fded991dc4b175))
* **deps:** update dependency go to v1.27.1 ([#43](https://github.com/chinmina/kms-import/issues/43)) ([fe3f1f9](https://github.com/chinmina/kms-import/commit/fe3f1f912ee660f7824cca2be8b12916878b4686))
* **deps:** update go dependencies ([#40](https://github.com/chinmina/kms-import/issues/40)) ([287fbbb](https://github.com/chinmina/kms-import/commit/287fbbbacf00f0fc8199025eb408324ef5c08d20))
* **deps:** update go dependencies ([#42](https://github.com/chinmina/kms-import/issues/42)) ([2dac8e8](https://github.com/chinmina/kms-import/commit/2dac8e822bd90529bcab39dfa8e7cea234bbb12a))
* **deps:** update jdx/mise-action action to v4.3.0 ([#45](https://github.com/chinmina/kms-import/issues/45)) ([f70607f](https://github.com/chinmina/kms-import/commit/f70607f74788c8af264c83439e5aff79433d6d4f))
* **deps:** update mise ([#39](https://github.com/chinmina/kms-import/issues/39)) ([f85bb5e](https://github.com/chinmina/kms-import/commit/f85bb5ec9e9ea3ed4ce714c233ca7530e9365221))

## [1.1.2](https://github.com/chinmina/kms-import/compare/v1.1.1...v1.1.2) (2026-08-22)


### Bug Fixes

* **deps:** configure renovate ([#28](https://github.com/chinmina/kms-import/issues/28)) ([c832729](https://github.com/chinmina/kms-import/commit/c832729609569d8bfdc06247f9040eb3db412c19))
* **deps:** update dependency go to v1.26.6 ([#29](https://github.com/chinmina/kms-import/issues/29)) ([fb57da2](https://github.com/chinmina/kms-import/commit/fb57da223f9dbb03084ad6f963aa4c4e9029eef9))
* **deps:** update github actions ([#30](https://github.com/chinmina/kms-import/issues/30)) ([85663e5](https://github.com/chinmina/kms-import/commit/85663e5da494c6ff010778d628760b8a25611d0f))
* **deps:** update github actions ([#35](https://github.com/chinmina/kms-import/issues/35)) ([385f253](https://github.com/chinmina/kms-import/commit/385f253998222681b839434d9a57a00b0e191d8e))
* **deps:** update go dependencies ([#32](https://github.com/chinmina/kms-import/issues/32)) ([5c07a78](https://github.com/chinmina/kms-import/commit/5c07a78652a799734eec5b52b4ac410f64f82192))
* **deps:** update mise dependencies ([#31](https://github.com/chinmina/kms-import/issues/31)) ([6842240](https://github.com/chinmina/kms-import/commit/6842240250d09546723bdd7f70d526177ca5025e))
* **deps:** update module github.com/urfave/cli/v3 to v3.11.0 ([#36](https://github.com/chinmina/kms-import/issues/36)) ([78f7073](https://github.com/chinmina/kms-import/commit/78f707339bc9554dc720d948688fc69fb0de72ef))

## [1.1.1](https://github.com/chinmina/kms-import/compare/v1.1.0...v1.1.1) (2026-07-17)


### Bug Fixes

* **docs:** record the [#24](https://github.com/chinmina/kms-import/issues/24) dependency upgrade in the changelog ([#25](https://github.com/chinmina/kms-import/issues/25)) ([6bfd8c8](https://github.com/chinmina/kms-import/commit/6bfd8c82244087ae1a0cc20235ca0175c5e28d27))

### Dependencies

* upgrade Go, modules, and GitHub Actions ([#24](https://github.com/chinmina/kms-import/issues/24)) ([fdb8ca2](https://github.com/chinmina/kms-import/commit/fdb8ca2c64e7ef77f8e620eabed8af28c40ed2f4))

## [1.1.0](https://github.com/chinmina/kms-import/compare/v1.0.0...v1.1.0) (2026-06-10)


### Features

* publish attested install script and document installation methods ([#20](https://github.com/chinmina/kms-import/issues/20)) ([6eb41cf](https://github.com/chinmina/kms-import/commit/6eb41cfaff3f2587db5e7061a0aa264f7a695e84))

## [1.0.0](https://github.com/chinmina/kms-import/compare/v0.1.0...v1.0.0) (2026-06-10)


### Bug Fixes

* make CLI help and code comments the durable reference; drop plan docs ([#18](https://github.com/chinmina/kms-import/issues/18)) ([099d832](https://github.com/chinmina/kms-import/commit/099d832a387da4f75d3cd3e49f291aa36e242f0a))

## 0.1.0 (2026-06-09)


### Features

* add --json output mode ([#8](https://github.com/chinmina/kms-import/issues/8)) ([6eabe7b](https://github.com/chinmina/kms-import/commit/6eabe7b4463be09b8405cd447ebc937ad9cdfe7f))
* add KMS import library core ([#2](https://github.com/chinmina/kms-import/issues/2)) ([f845945](https://github.com/chinmina/kms-import/commit/f845945ef5acf3346aa9ff7158a1a2b26f46ea20))
* automated attested releases ([#13](https://github.com/chinmina/kms-import/issues/13)) ([be36872](https://github.com/chinmina/kms-import/commit/be368726806ebd66c81820501ebb16230e328986))
* drop the --alias target flag ([#11](https://github.com/chinmina/kms-import/issues/11)) ([ea36f7f](https://github.com/chinmina/kms-import/commit/ea36f7fe7dd191ad8f074095dda137f2508d8631))
* key-material expiry support (Phase 7) ([#7](https://github.com/chinmina/kms-import/issues/7)) ([80f29a9](https://github.com/chinmina/kms-import/commit/80f29a9296efbc3da6821b8a39dbdd7312ce6c5c))
* PEM format coverage and input errors (Phase 5) ([#5](https://github.com/chinmina/kms-import/issues/5)) ([a81e8d2](https://github.com/chinmina/kms-import/commit/a81e8d2828d62914c4287eed45c17135d3a64fec))
* Phase 6 — KMS key identification + AWS config flags ([#6](https://github.com/chinmina/kms-import/issues/6)) ([4d00f08](https://github.com/chinmina/kms-import/commit/4d00f084e9b214ca323a1e614900ccca0d671183))
* runnable CLI to import GitHub App keys into AWS KMS ([#3](https://github.com/chinmina/kms-import/issues/3)) ([55db095](https://github.com/chinmina/kms-import/commit/55db095f6510bee014acf33b03ef06189b68836e))
* scaffold Phase 1 tracer-bullet build and tooling ([02a91aa](https://github.com/chinmina/kms-import/commit/02a91aa3205e3827a476d096a65db11391a45b62))
* signed, multi-platform releases with build-provenance attestations (Phase 9) ([#9](https://github.com/chinmina/kms-import/issues/9)) ([53b11f2](https://github.com/chinmina/kms-import/commit/53b11f25e8fa34cb26af0290386bbee624292ed8))


### Bug Fixes

* bound the in-memory lifetime of secrets handled by the import library ([#12](https://github.com/chinmina/kms-import/issues/12)) ([f905a3e](https://github.com/chinmina/kms-import/commit/f905a3ea92bc5781267624c5662299683a53ec45))
* create release tag explicitly in release-please flow ([#16](https://github.com/chinmina/kms-import/issues/16)) ([36393eb](https://github.com/chinmina/kms-import/commit/36393eb3b3884117b20a67006cb9c10aa26afcd8))
