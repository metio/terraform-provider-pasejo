<!--
SPDX-FileCopyrightText: The terraform-provider-pasejo Authors
SPDX-License-Identifier: 0BSD
-->

# terraform-provider-pasejo

[OpenTofu](https://opentofu.org/) provider that reads secrets from [pasejo](https://pasejo.org/) stores.

The ephemeral resource `pasejo_secret` reads a value that never reaches the state or the plan; the data source `pasejo_secret` reads a value that is stored in the state in plain text. Both run `pasejo secret resolve` on the machine that runs OpenTofu. See [docs/](docs/index.md) for the arguments, examples and current limitations.

```terraform
terraform {
  required_providers {
    pasejo = {
      source = "metio/pasejo"
    }
  }
}

ephemeral "pasejo_secret" "github_token" {
  secret = "api/github.com/token"
}

provider "github" {
  token = ephemeral.pasejo_secret.github_token.value
}
```

## Development

The tools come from [breto](https://github.com/metio/breto): run `eval "$(breto env)"` in the checkout.

- `go test ./...` runs the unit tests.
- `breto run acceptance` runs OpenTofu with the provider against a throwaway pasejo store.
- `breto run docs` regenerates `docs/` from the schema, `templates/` and `examples/`.
- `breto run ci-lint` runs the lints of the Lint job; the Golang job runs `go vet`, `staticcheck`, `gosec`, `gofumpt -l`, `modernize` and `govulncheck`.

## License

[0BSD](LICENSES/0BSD.txt).
