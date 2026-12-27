resource "limentin_limiter" "each_client" {
  name     = "each-client"
  by       = "$${client}" # Two dollars, or Terraform would look for something called client.
  requests = 100
}
