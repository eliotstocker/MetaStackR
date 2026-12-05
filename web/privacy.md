# Privacy Policy for MetaStackr Browser Extension

Last updated: 2026-12-05

## What Data MetaStackr Processes

When you open a Pull Request page on GitHub or a Merge Request page on GitLab, the MetaStackr browser extension reads only the minimum context needed from that page to look up synchronized submodule status:

- Repository full name (`owner/repo`)
- Pull Request or Merge Request number
- Source branch name (when displayed on the page)
- Cascade auto-merge policy settings you explicitly edit and save in the MetaStackr tab (auto-merge enabled, root approval requirement, submodule-changes-only toggle, required status checks, and default merge method)

MetaStackr does **not** read source code diffs outside the PR/MR header, private messages, unrelated browser tabs, browsing history, cookies, passwords, or payment details.

## How Data Is Transmitted and Stored

- Repository, PR/MR, and branch identifiers are sent over encrypted HTTPS to the MetaStackr API (`https://api.metastac.kr`) solely to retrieve the submodule status matrix and parent/child PR links for that PR/MR.
- Policy rule changes are sent over encrypted HTTPS to `https://api.metastac.kr` only when you click **Save Policy Rules**.
- The extension does not use cookies, local analytics, third-party trackers, or browser telemetry, and does not sync user data to Google servers.

## Third-Party Services and Data Sharing

- MetaStackr does **not** sell user data, share data with advertisers or data brokers, or transfer user data for purposes unrelated to coordinating Git submodule pull and merge requests.
- Requests to `https://api.metastac.kr` interact with the MetaStackr orchestration backend, which queries GitHub or GitLab APIs for tracked repositories configured by repository administrators.

## Data Retention and Deletion

Synchronized PR metadata and repository policy configurations are retained only while a repository is tracked in MetaStackr and may be removed by repository administrators or upon request.

## Changes to This Policy

If MetaStackr's data practices change, this policy will be updated with a revised date before any corresponding extension update is released.

## Contact

For privacy questions or deletion requests, contact [eliot@piratemedia.tv](mailto:eliot@piratemedia.tv) or open an issue at [https://github.com/eliotstocker/MetaStackr/issues](https://github.com/eliotstocker/MetaStackr/issues).
