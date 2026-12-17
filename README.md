# Today

> In development.

Simple aggregator platform... Just for fun.

## Branches and releases

- `dev` is the working branch and may be unstable.
- `master` is the stable release branch. It changes only through pull requests
  from `dev`, and only after the `test` workflow passes.
- Releases are tags on `master`: `bin/release.sh patch|minor|major|X.Y.Z`,
  then `git push origin vX.Y.Z`.
