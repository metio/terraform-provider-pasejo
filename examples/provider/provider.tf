terraform {
  required_providers {
    pasejo = {
      source = "metio/pasejo"
    }
  }
}

provider "pasejo" {
  # All arguments are optional.
  binary = "/usr/local/bin/pasejo"
  config = "/home/alice/.config/pasejo/config.toml"
  store  = "team"
}
