local "user_code" {
  value = ["abc", 123]
}

resource "container" "consul" {
  env = {
    GREETING  = "hello"
    USER_CODE = join("", local.user_code)
    FAREWELL  = "goodbye"
  }
}
