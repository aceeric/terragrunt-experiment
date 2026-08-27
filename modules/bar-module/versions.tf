terraform {
  required_version = ">= 1.6"

  required_providers {
    local = {
      source  = "hashicorp/local"
      version = "~> 2.5"
    }

    clusterconn = {
      source  = "local/demo/clusterconn"
      version = "0.1.0"
    }
  }
}

