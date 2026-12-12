# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Login page where a registered neighbor can log in with a username and
  password, and a home page that greets them by name.
- `DEMO_USER` and `DEMO_PASSWORD` environment variables, which create one
  account to try the site with until there is a sign-up page.
- `make check`, which runs the tests, linters and this repository's own coding
  conventions. `make test`, `make lint` and `make conventions` run each alone.
- GitHub Actions workflow that runs the same checks on every pull request.
- `AGENTS.md`, which describes the coding conventions for agents and people.

[unreleased]: https://github.com/eric-s-s/friendly-neighborhood/commits/main
