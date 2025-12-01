# Gitea Importer CLI

Gitea Importer CLI is a command-line tool for migrating repositories, organizations, or entire installations from third-party Git hosting providers into Gitea. It is designed to streamline large-scale migrations by providing a unified workflow, robust authentication options, and resumable data transfer.

## Key Features
- **Multi-provider support:** Import from GitHub, Gitea instances (cloud or self-hosted).
- **Flexible scopes:** Migrate single repositories, organization-wide projects, or full instances in one command.
- **Two-phase workflow:** Generate a persisted migration plan before executing transfers so large moves are predictable and resumable.

## Status
This project is in its early design phase. The CLI interface, data model, and provider implementations are under active development. Contributions, design discussions, and feedback are welcome.

## Getting Started
```bash
# Clone the repository
$ git clone https://gitea.com/gitea/importer.git
$ cd gitea-importer

# Build (placeholder command)
$ make build

# Run (placeholder command)
$ ./bin/gitea-importer --help
```

## Usage Overview

- Scan only

```
$ gitea-importer scan \
    --source-type github \
    --source-url https://github.com \
    --source-auth pat://GH_TOKEN \
    --repo example/repo \
    --plan ./plans/github-repo.json
```

- Run the importing

```
$ gitea-importer run \
    --source-type github \
    --source-url https://github.com \
    --source-auth pat://GH_TOKEN \
    --repo example/repo \
    --target-provider gitea-target \
    --target-url https://gitea.example.com \
    --target-auth pat://GITEA_TOKEN \
    --target-ref example \
    --plan ./plans/github-repo.json
```

### Migration Workflow
- `scan`: Enumerate source repositories, resolve dependencies (members, teams, webhooks, etc.), and write a migration plan to disk.
- `run`: Either execute a fresh scan followed by migration or replay an existing plan. Plans are always persisted so you can resume if the process is interrupted mid-stream.

### CLI Command Structure
- `scan`: Build a plan by specifying exactly one scope flag: `--repo`, `--org`, or `--instance`. Provide provider credentials via  `--source-type`, `--source-url`, `--source-auth`, and map the destination using `--target-type`, `--target-url`, `--target-auth`. Include or exclude repositories with repeated `--include`/`--exclude` flags and persist the result with `--plan ./plans/<name>.json`.
- `run`: Execute a scan immediately followed by migration **or** replay a saved plan. Supply either `--plan` or exactly one of `--repo/--org/--instance`; combining them exits with an error. When reusing a plan you still provide the target credentials (and optional source auth) via the same provider flags.

Common options shared across `scan` and `run`:
- `--source-type` / `--target-type`: Upstream platform type (`github`, `gitea`).
- `--source-url` / `--target-url`: API base URLs for SaaS or self-hosted deployments.
- `--source-auth` / `--target-auth`: Authentication URIs (e.g. `pat://TOKEN`) passed directly to the providers.
- `--plan`: Path to the persisted plan (JSON). Defaults to `./plans/<timestamp>-<scope>.json` when omitted. For `run --plan`, this is the input plan to replay.
- `--resume`: Continue from the last successful item recorded in the plan execution log.

### Supported Modes
- `import repo`: Migrate a single repository.
- `import org`: Migrate every repository and organization-level metadata.
- `import instance`: Migrate all repositories, organizations, and users from a source installation.

### Authentication
Authentication is configured through a unified URI scheme:
- `pat://TOKEN` for personal access tokens.

Providers may require additional configuration (e.g., scopes, API base URLs). Supply these values directly through CLI flags or environment variables.

## Roadmap
- Finalize CLI UX and argument parsing.
- Implement provider SDK abstraction for GitHub, Gitea.
- Add OAuth2 device and web flows.
- Support incremental sync & delta updates.
- Provide comprehensive logging, metrics, and audit trails.
- Ship Docker image and Homebrew tap.

## Contributing
1. Fork the repository and create a feature branch.
2. Run the test suite and lint checks.
3. Open a pull request with a detailed description of the change.

We follow the [Contributor Covenant](CODE_OF_CONDUCT.md) as our code of conduct.

## License
This project will be released under the MIT License (to be confirmed). Until the initial release, please treat the source as proprietary to the project maintainers.

## Resources
- [Gitea Documentation](https://docs.gitea.com)
- [GitHub REST API](https://docs.github.com/en/rest)
- [GitLab APIs](https://docs.gitlab.com/ee/api/)
- [Bitbucket Cloud REST API](https://developer.atlassian.com/cloud/bitbucket/rest/)
- [Bitbucket Server REST API](https://docs.atlassian.com/bitbucket-server/rest/latest/overview.html)
