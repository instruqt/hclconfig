module "base" {
  source = "./module"
}

resource "container" "consumer" {
  command = ["echo"]

  env = {
    TOKEN = module.base.output.api_token
  }
}
