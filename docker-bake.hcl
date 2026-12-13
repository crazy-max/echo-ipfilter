variable "GO_VERSION" {
  default = null
}

variable "DESTDIR" {
  default = "./bin"
}

group "default" {
  targets = ["test"]
}

group "validate" {
  targets = ["lint", "gopls-analyze"]
}

target "test" {
  target = "test-coverage"
  output = ["${DESTDIR}/coverage"]
  args = {
    GO_VERSION = GO_VERSION
  }
}

target "lint" {
  target = "lint"
  output = ["type=cacheonly"]
}

target "gopls-analyze" {
  inherits = ["lint"]
  target = "gopls-analyze"
}
