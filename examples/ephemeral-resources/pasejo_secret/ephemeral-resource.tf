# The first line of a secret, where pasejo keeps the password.
ephemeral "pasejo_secret" "github_token" {
  secret = "api/github.com/token"
}

# The value of the `username: …` line of a secret in another store.
ephemeral "pasejo_secret" "database_user" {
  secret = "db/prod"
  store  = "work"
  field  = "username"
}

# The last line of a secret.
ephemeral "pasejo_secret" "recovery_code" {
  secret = "accounts/example"
  line   = -1
}

# Ephemeral values may configure a provider; they never reach the state.
provider "github" {
  token = ephemeral.pasejo_secret.github_token.value
}
