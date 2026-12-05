# Code style

How code in this repository is written, and the checks that hold it there.

```
mise run lint      # golangci-lint, and terraform fmt for the examples; CI runs the same
mise run format    # gofmt and goimports, and terraform fmt
```

## Go

| Rule | Checked by |
|---|---|
| `gofmt` and `goimports` formatting | golangci-lint (formatters) |
| Errors are checked and wrapped with `%w` | errcheck, errorlint |
| HTTP response bodies are closed | bodyclose |
| `go vet`, staticcheck, unused code, misspellings, gosec | golangci-lint |

The settings are in `.golangci.yml`, with the reason for every rule turned off. Beyond the tools:

- **The admin API is the contract.** Each resource maps to one `/api/v1/admin` resource, keyed by its natural key
  (`key`, `name`, `id`), and imports by it. A new server field usually means a new attribute here; never rename or
  remove one in a minor release.
- **Secrets are write-only.** A secret attribute is `..._wo` with a `..._wo_version`, so it never reaches Terraform
  state.
- **Descriptions are documentation.** Every attribute has a `MarkdownDescription` that says what it is, its default,
  and what destroy does.
- **Diagnostics say what to do**, and name the attribute (`path.Root(...)`).

## Terraform examples

`terraform fmt` formatting; `example.com` addresses and `example-org` names.

## Commits

Imperative subjects ("Add ...", "Fix ..."), and a body that says what changed and why.
