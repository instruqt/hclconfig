resource "container" "onboarding" {
  command = ["echo"]

  output = {
    TOKEN = "abc123"
  }
}

output "api_token" {
  value = resource.container.onboarding.output.TOKEN
}
