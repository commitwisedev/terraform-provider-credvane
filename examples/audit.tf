# Audit retention and a stream to a SIEM (Settings -> Audit in the web app).

# The ingest token is ephemeral here and write-only on the resource, so it is never written to Terraform state.
# Pass it with TF_VAR_hec_token, and bump hec_token_version when it changes.
variable "hec_token" {
  type      = string
  sensitive = true
  ephemeral = true
}

variable "hec_token_version" {
  type    = number
  default = 1
}

resource "credvane_audit_settings" "this" {
  retention_days = 365
}

resource "credvane_audit_stream" "splunk" {
  name                    = "Splunk"
  kind                    = "HTTP"
  url                     = "https://splunk.example.com:8088/services/collector/raw"
  header_name             = "Authorization"
  header_value_wo         = "Splunk ${var.hec_token}"
  header_value_wo_version = var.hec_token_version
}

# Only warnings, to a syslog collector over TLS.
resource "credvane_audit_stream" "warnings" {
  name         = "Warnings to syslog"
  kind         = "SYSLOG"
  host         = "siem.example.com"
  port         = 6514
  transport    = "TLS"
  min_severity = "warning"
}
