check "the_shop_works" {
  data "limentin_status" "now" {}

  assert {
    condition     = data.limentin_status.now.pools["web"].up > 0
    error_message = "No server of the pool web answers."
  }
}
