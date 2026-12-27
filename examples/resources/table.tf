resource "limentin_table" "moved" {
  name = "moved"
  by   = "$${path}"
  entries = {
    "/team" = "/about"
    "/jobs" = "https://jobs.example.com"
  }
}
