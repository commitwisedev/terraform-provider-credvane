# A minimal configuration using the Credvane provider via dev_overrides (see ../README.md). With dev_overrides you do
# not run `terraform init`; set CREDVANE_BASE_URL and CREDVANE_API_KEY, then `terraform plan` / `apply`.
terraform {
  required_providers {
    credvane = {
      source = "commitwisedev/credvane"
    }
  }
}

provider "credvane" {
  # base_url = "http://localhost:9091"   # or CREDVANE_BASE_URL
  # api_key  = "cat_..."                 # or CREDVANE_API_KEY (an admin API key)
}

# Reference the built-in, read-only GitHub Actions issuer by name (don't hardcode its URL).
data "credvane_issuer" "github" {
  name = "GitHub Actions"
}

# A trust policy for GitHub Actions, using the data source's derived URL.
resource "credvane_workload_trust" "from_github" {
  name     = "deploy-from-github"
  issuer   = data.credvane_issuer.github.url
  audience = "credvane"
  identity = credvane_identity.ci_deploy.name
  specs    = [credvane_spec.deploy_token.key]
  claims = {
    repository = "example-org/app"
    ref        = "refs/heads/main"
  }
}

# A named API-key source (apikey:deploy), fully managed.
resource "credvane_apikey_source" "deploy" {
  key  = "deploy"
  name = "Deploy service"
  settings = {
    probeUrl = "https://deploy.example.com/probe"
  }
}

# Configure a built-in (pre-packaged) source — here GitHub Enterprise's base URL. Destroying this resets the config;
# it does not remove the github source.
resource "credvane_source" "github" {
  id       = "github"
  base_url = "https://github.example.com"
}

resource "credvane_spec" "deploy_token" {
  key              = "deploy-token"
  name             = "Deploy token"
  source           = credvane_apikey_source.deploy.id
  description      = "The token the deploy pipeline reads."
  allow_unverified = true
}

resource "credvane_identity" "ci_deploy" {
  name = "ci-deploy"
}

resource "credvane_issuer" "company_gitlab" {
  name    = "Company GitLab"
  family  = "gitlab"
  address = "https://gitlab.example.com"
}

resource "credvane_workload_trust" "from_main" {
  name     = "deploy-from-main"
  issuer   = credvane_issuer.company_gitlab.url      # referenced by URL
  audience = "credvane"
  identity = credvane_identity.ci_deploy.name        # referenced by name
  specs    = [credvane_spec.deploy_token.key]        # referenced by key
  claims = {
    project_path = "team/service"
  }
  enabled = true
}
