# Gitea Importer CLI

Gitea Importer CLI is a command-line tool for migrating repositories, organizations, or entire installations from third-party Git hosting providers into Gitea. It is designed to streamline large-scale migrations by providing a unified workflow, robust authentication options, and resumable data transfer.

## Key Features
- **Multi-provider support:** Import from GitHub, GitLab, or Gitea instances (cloud or self-hosted).
- **Flexible scopes:** Migrate single repositories, organization-wide projects, or full instances in one command.
- **Two-phase workflow:** Generate a persisted migration plan before executing transfers so large moves are predictable and resumable.

## Status
This project is in its early design phase. The CLI interface, data model, and provider implementations are under active development. Contributions, design discussions, and feedback are welcome.

## Getting Started
```bash
# Clone the repository
$ git clone https://gitea.com/gitea/importer.git
$ cd importer

# Build (placeholder command)
$ make build

# Run (placeholder command)
$ ./importer --help
```

## Usage Overview

- Scan only

```
$ importer scan \
    --source-type github \
    --source-url https://github.com \
    --source-auth pat://GH_TOKEN \
    --source-repos example1/repo1,example2/repo2
```

- Import some repositories

```
$ importer run \
    --source-type github \
    --source-url https://github.com \
    --source-auth pat://GH_TOKEN \
    --source-repos example1/repo1 \
    --target-type gitea \
    --target-url https://gitea.example.com \
    --target-auth pat://GITEA_TOKEN \
    --target-owners example
```

- Import some organizations

```
$ importer run \
    --source-type github \
    --source-url https://github.com \
    --source-auth pat://GH_TOKEN \
    --source-owners example1,example2 \
    --target-type gitea \
    --target-url https://gitea.example.com \
    --target-auth pat://GITEA_TOKEN \
    --target-owners example1,example2
```

- Import all the repositories you can visit

```
$ importer run \
    --source-type github \
    --source-url https://github.com \
    --source-auth pat://GH_TOKEN \
    --instance \
    --target-type gitea \
    --target-url https://gitea.example.com \
    --target-auth pat://GITEA_TOKEN
```

### Migration Workflow

- `scan`: Enumerate source repositories, resolve dependencies (members, teams, webhooks, etc.), and print a migration plan or write a migration plan to disk.
- `run`: Either execute a fresh scan followed by migration or replay an existing plan. Plans are always persisted so you can resume if the process is interrupted mid-stream.

### Supported Modes

- `import repo`: Migrate a single repository or mulitple repositories
- `import org`: Migrate every repository and organization-level metadata or mutliple organizations.
- `import instance`: Migrate all repositories, organizations, and users from a source installation can be accessed by the given TOKEN.

### Authentication

Authentication is configured through a unified URI scheme:
- `pat://TOKEN` for personal access tokens.

Providers may require additional configuration (e.g., scopes, API base URLs). Supply these values directly through CLI flags or environment variables.

## Roadmap

- [x] Finalize CLI UX and argument parsing.
- [x] Support GitHub -> Gitea
- [x] Support GitLab -> Gitea
- [x] Support Gitea -> Gitea.
- [ ] Support resume and error ignores.
- [ ] Ship Docker image and Homebrew tap.
- [ ] Support Bitbucket -> Gitea
- [ ] Support projects, packages

## Contributing

1. Fork the repository and create a feature branch.
2. Run the test suite and lint checks.
3. Open a pull request with a detailed description of the change.

## License

This project will be released under the MIT License. Until the initial release, please treat the source as proprietary to the project maintainers.

## Resources

- [Gitea Documentation](https://docs.gitea.com)
- [GitHub REST API](https://docs.github.com/en/rest)
- [GitLab APIs](https://docs.gitlab.com/ee/api/)
- [Bitbucket Cloud REST API](https://developer.atlassian.com/cloud/bitbucket/rest/)
- [Bitbucket Server REST API](https://docs.atlassian.com/bitbucket-server/rest/latest/overview.html)
