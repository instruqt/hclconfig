local "user_code" {
  value = ["abc", 123]
}

resource "container" "consul" {
  env = {
    GREETING  = "hello"
    USER_CODE = local.user_code
    FAREWELL  = "goodbye"
  }
}
