# Security policy

Report suspected vulnerabilities privately through GitHub's "Report a
vulnerability" button on the Security tab, or by email to
`security@johanneskueber.com`. Do not open public issues for security reports.

Reports are acknowledged within a few days. The supported version is the latest
release.

This project talks to the all-inkl.com KAS API. Vulnerabilities in the KAS
service itself go to all-inkl.com directly.

## Release signing

Release checksums are signed with the GPG key in `GPG_PRIVATE_KEY`, unlocked by
`GPG_PASSPHRASE`. Both are secrets of the GitHub environment `release`, not of
the repository — the release job runs in that environment, so a workflow on
another branch or a pull request cannot read them. The environment requires a
reviewer to approve each run and admits only tags matching `v*`, and a tag
protection rule (repository ruleset) for `v*` restricts who can push such a
tag. Changing the key, the environment or the ruleset is a maintainer task in
the repository settings.
