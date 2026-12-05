# The value is stored in the state in plain text.
data "pasejo_secret" "database_user" {
  secret = "db/prod"
  field  = "username"
}

output "database_user" {
  value     = data.pasejo_secret.database_user.value
  sensitive = true
}
