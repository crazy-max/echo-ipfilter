<p align="center"><img width="156" src="https://raw.githubusercontent.com/crazy-max/echo-ipfilter/master/.github/echo-ipfilter.png"></p>

<p align="center">
  <a href="https://github.com/crazy-max/echo-ipfilter/actions?workflow=ci"><img src="https://img.shields.io/github/actions/workflow/status/crazy-max/echo-ipfilter/ci.yml?label=ci&logo=github&style=flat-square" alt="CI workflow"></a>
  <a href="https://codecov.io/gh/crazy-max/echo-ipfilter"><img src="https://img.shields.io/codecov/c/github/crazy-max/echo-ipfilter?logo=codecov&style=flat-square" alt="Codecov"></a>
  <br /><a href="https://github.com/sponsors/crazy-max"><img src="https://img.shields.io/badge/sponsor-crazy--max-181717.svg?logo=github&style=flat-square" alt="Become a sponsor"></a>
  <a href="https://www.paypal.me/crazyws"><img src="https://img.shields.io/badge/donate-paypal-00457c.svg?logo=paypal&style=flat-square" alt="Donate Paypal"></a>
</p>

## About

IP filtering middleware for [Echo](https://echo.labstack.com), backed by
[jpillora/ipfilter](https://github.com/jpillora/ipfilter).

## Installation

```
go get github.com/crazy-max/echo-ipfilter/v2
```

## Usage

This example allows requests from `10.1.1.0/24` and `10.1.2.0/24`. Requests
from other addresses, including localhost, receive HTTP 403.

> [!IMPORTANT]
> By default, Echo uses the connection peer's IP. Behind a reverse proxy,
> configure Echo's `IPExtractor` for your trusted proxies so the middleware
> filters on the client's IP. See Echo's
> [IP address guide](https://echo.labstack.com/guide/ip-address/).

```go
package main

import (
	"log"
	"net/http"

	ipfilter "github.com/crazy-max/echo-ipfilter/v2"
	"github.com/labstack/echo/v5"
)

func main() {
	e := echo.New()

	e.Use(ipfilter.MiddlewareWithConfig(ipfilter.Config{
		WhiteList: []string{
			"10.1.1.0/24",
			"10.1.2.0/24",
		},
		BlockByDefault: true,
	}))

	e.GET("/", func(c *echo.Context) error {
		return c.String(http.StatusOK, "Hello, World!\n")
	})

	if err := e.Start(":1323"); err != nil {
		log.Fatal(err)
	}
}
```

## Contributing

Want to contribute? Awesome! The most basic way to show your support is to star the project, or to raise issues. You
can also support this project by [**becoming a sponsor on GitHub**](https://github.com/sponsors/crazy-max) or by making
a [Paypal donation](https://www.paypal.me/crazyws) to ensure this journey continues indefinitely!

Thanks again for your support, it is much appreciated! :pray:

## License

MIT. See `LICENSE` for more details.
