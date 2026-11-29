# Contributing to terraform-provider-allinkl

Contributions are welcome. A few rules keep the licensing and quality clear.

## License of contributions

The project is MPL-2.0. By submitting a contribution you agree it is licensed
under the same terms. There is no CLA.

All commits must be signed off (`git commit -s`), which adds a
`Signed-off-by: Your Name <you@example.com>` trailer and asserts the
[Developer Certificate of Origin](https://developercertificate.org/): that you
have the right to submit the change under the project license.

## File headers

Every Go file carries the MPL-2.0 Exhibit A header; add it to new files:

```go
// Copyright (c) 2026 Johannes Küber
// SPDX-License-Identifier: MPL-2.0
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
```

## Working rules

- API logic belongs in the [kasapi library](https://github.com/johnnycube/kasapi)
  (Apache-2.0); this repository is only the Terraform layer. A new use case is a
  typed service in the library plus a resource here, the matching actions in
  `internal/fakekas`, and a lifecycle acceptance test.
- `make check` must pass: lint, unit tests, coverage of at least 75% over unit
  and acceptance tests, audit (govulncheck, licenses, `go mod tidy`, gitleaks),
  build and fleetlint. CI runs the same target; `make tools` installs the pinned
  linters, and `prek install` runs it before every push.
- Acceptance tests (`make testacc`) need a `terraform` or `tofu` binary but no
  real KAS credentials — they use the in-process fake server.
- Commit messages follow Conventional Commits; the commit-msg hook checks them.
- Releases are signed in the `release` environment, which holds the GPG
  secrets; pushing a `v*` tag starts the run, and a reviewer approves it.
  [SECURITY.md](SECURITY.md#release-signing) describes the setup.

## Prose

Documentation follows [STYLE.md](../STYLE.md): declarative, on point, no
marketing words, explain the why.
