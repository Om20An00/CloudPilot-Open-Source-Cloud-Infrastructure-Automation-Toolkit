terraform {
  required_providers {
    cloudpilot = {
      source = "om20an00/cloudpilot"
    }
  }
}

variable "api_token" {
  type      = string
  sensitive = true
  default   = "demo-token" # use a real token (or CLOUDPILOT_TOKEN) outside the demo
}

variable "api_url" {
  type    = string
  default = "https://api.linode.com/v4" # the demo points this at the local mock server
}

provider "cloudpilot" {
  token   = var.api_token
  api_url = var.api_url
}

resource "cloudpilot_instance" "web" {
  label  = "production-web"
  region = "us-east"
  type   = "g6-nanode-1"
  image  = "linode/ubuntu22.04"
  tags   = ["production", "web"]
}

resource "cloudpilot_domain" "site" {
  domain      = "example.com"
  soa_email   = "admin@example.com"
  description = "Managed by CloudPilot"
  tags        = ["production"]
}

# Data sources: look things up without managing them.
data "cloudpilot_instances" "production" {
  tag        = "production"
  depends_on = [cloudpilot_instance.web]
}

data "cloudpilot_instance" "web" {
  id = cloudpilot_instance.web.id
}

output "web_ipv4" {
  value = cloudpilot_instance.web.ipv4
}

output "web_status" {
  value = data.cloudpilot_instance.web.status
}

output "production_instance_labels" {
  value = [for i in data.cloudpilot_instances.production.instances : i.label]
}

output "root_password" {
  value     = cloudpilot_instance.web.root_pass
  sensitive = true
}
