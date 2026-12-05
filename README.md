# terraform-provider-credvane

A Terraform provider for managing a Credvane organization's **configuration** through its versioned admin API
(`/api/v1/admin`) — specs, identities, issuers, sources, workload-trust policies, notification settings and channels,
and audit retention and streams. It never manages credential *values*: those are read at runtime by a workload's token, never by Terraform.

It is built against the stable **`admin-v1` OpenAPI contract** (the `credvane-admin-api-v1-admin-v1.yml` the server
generates). The server lives in [`commitwisedev/credvane`](https://github.com/commitwisedev/credvane); when its
versioned admin API changes, the matching resources change here.

## Status

Resources implemented (each with create/read/update/delete + `terraform import` by natural key):

| Resource | Key | Notes |
|----------|-----|-------|
| `credvane_spec` | `key` | source is immutable |
| `credvane_identity` | `name` | destroy deactivates; re-create reactivates |
| `credvane_issuer` | `name` | family/address immutable; built-ins are read-only |
| `credvane_workload_trust` | `name` | references identity by name, specs by key, issuer by URL |
| `credvane_apikey_source` | `key` | named `apikey:<key>` source, full lifecycle |
| `credvane_source` | `id` | configures a built-in source; **destroy resets its config**, does not remove it |
| `credvane_notification_settings` | `notification-settings` | the SMTP server and owner emails, one per organization; the password is **write-only**; **destroy turns email off** |
| `credvane_notification_channel` | `name` | an email channel: address, events, enabled |
| `credvane_audit_settings` | `audit-settings` | how long the audit log is kept (at least 90 days, or forever); **destroy keeps it forever** |
| `credvane_audit_stream` | `name` | forwards the audit log to a SIEM over HTTP (JSON lines) or syslog; the header value is **write-only** |

Data sources:

| Data source | Looks up |
|-------------|----------|
| `credvane_issuer` / `credvane_issuers` | one issuer by name / all issuers as a map keyed by name |
| `credvane_source` / `credvane_sources` | one source by id / all sources as a map keyed by id |
| `credvane_notification_events` | the events a notification channel can subscribe to (`names`, `descriptions`) |

Use `data.credvane_issuer.github` to reference the built-in, read-only GitHub/GitLab issuers (e.g. their `url`) from a
`credvane_workload_trust`, or the plural map form: `data.credvane_issuers.all.issuers["GitHub Actions"].url`.

**Secrets are write-only.** `credvane_notification_settings.smtp_password_wo` and
`credvane_audit_stream.header_value_wo` are write-only attributes (Terraform **1.11 or later**): the value is sent to
Credvane, which keeps it in its own secret store, and is never written to Terraform state. Terraform cannot see whether
it changed, so bump the matching `*_wo_version` to send a new one. Use an `ephemeral` variable for it, as
[`examples/notifications.tf`](examples/notifications.tf) and [`examples/audit.tf`](examples/audit.tf) do. After `terraform import`
the first plan shows an update (the version is unknown until then, and addresses take your spelling); it settles after
one apply.

Planned next: **acceptance tests** against a Dockerized Credvane (the provider has been exercised end-to-end by hand —
apply/plan/destroy — but there is no automated `TF_ACC` suite yet).

## Build

Go is pinned in [`mise.toml`](mise.toml).

```
mise exec -- go build -o terraform-provider-credvane .
```

The binary **must** be named `terraform-provider-credvane` — Terraform only loads plugins with that prefix.

## Use it locally — `dev_overrides` (no registry)

The provider isn't published to a registry. For development, point Terraform at your local build in `~/.terraformrc`:

```hcl
provider_installation {
  dev_overrides {
    # The absolute path to the directory holding the built terraform-provider-credvane binary.
    "registry.terraform.io/commitwisedev/credvane" = "/ABSOLUTE/PATH/TO/terraform-provider-credvane"
  }
  direct {}
}
```

With `dev_overrides` you do **not** run `terraform init`; just `terraform plan` / `apply`. Set the key and URL in the
environment:

```
export CREDVANE_BASE_URL=http://localhost:9091
export CREDVANE_API_KEY=cat_...        # an admin API key from Admin -> Settings -> API keys
```

See [`examples/`](examples) for a runnable configuration.

## Distribution

- **Public Terraform Registry** (`commitwisedev/credvane`): pushing a tag `vX.Y.Z` builds every platform with
  GoReleaser, signs the checksums with the Registry's GPG key, attests build provenance, and creates the GitHub
  release the Registry installs from. The key and the Registry still have to be set up once; nothing is published
  yet. See [releasing](docs/releasing.md).
- **Self-hosted**: a filesystem mirror, a network mirror, or `dev_overrides`. Put a release's zips where your
  `.terraformrc` points.

## License

[Apache License 2.0](LICENSE).
