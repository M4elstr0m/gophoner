# Releasing steps

This document contains all the steps I used to create the releases of **gophoner** under [releases tab](https://github.com/M4elstr0m/gophoner/releases/latest).

> [!CAUTION]
> You may not be allowed to publish your own version of the **gophoner**, please refer to the project's license.
> In this case, the following information is provided for reference only.

## Pre-release testing

Use these commands to create dev builds and test it locally.

```sh
make run ARGS="help"
make run ARGS="interactive"
# ...

# or

make build
```

## Release

### System-level requirements

> [!IMPORTANT]
> The following steps are **one-time requirements** but still needed for [Project-specific requirements](#project-specific-requirements) (see below). 
> 
> You can skip these steps if you already setup everything for a previous project for example.

- Install the [GitHub CLI](https://cli.github.com/) and log in with the account that owns the repositories below (no personal access token to create, the credential stays in your system keyring).
```sh
gh auth login
```
- Fork `microsoft/winget-pkgs` to `M4elstr0m/winget-pkgs`.
- Create an empty `M4elstr0m/homebrew-tap` repository.

### Project-specific requirements

> [!IMPORTANT]
> The following requirements are specific to this project. Follow these steps carefully.

Install `goreleaser`
```sh
go install github.com/goreleaser/goreleaser/v2@latest
```

### On-release requirements

> [!IMPORTANT]
> The following steps are needed **on each new release**.
>
> The repository must be public.

Create a tag on the repository (obviously bump the version each release)
```sh
git tag -a v1.0.0 -m "v1.0.0"
git push origin v1.0.0
```

Publish a new release
```sh
GITHUB_TOKEN=$(gh auth token) goreleaser release --clean
```