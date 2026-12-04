resource "container" "base" {
  default = "base"
}

resource "container" "consul" {
  env = {
    GREETING = "hello"
    BASE     = resource.container.base.meta.name
  }
}
