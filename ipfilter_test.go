package ipfilter_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	ipfilter "github.com/crazy-max/echo-ipfilter/v2"
	jpillorafilter "github.com/jpillora/ipfilter"
	"github.com/labstack/echo/v5"
)

func TestMiddlewareInvalidRemoteAddr(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	req.RemoteAddr = "invalid"
	res := httptest.NewRecorder()
	e.Use(ipfilter.Middleware())
	e.GET("/", func(c *echo.Context) error {
		return c.NoContent(http.StatusNoContent)
	})
	e.ServeHTTP(res, req)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("got status %d, want %d", res.Code, http.StatusBadRequest)
	}
}

func TestMiddlewareWithConfig(t *testing.T) {
	cases := []struct {
		name   string
		config ipfilter.Config
		ip     string
		err    *echo.HTTPError
	}{
		{
			name: "allowed bare peer IP",
			config: ipfilter.Config{
				WhiteList:      []string{"192.0.2.1"},
				BlockByDefault: true,
			},
			ip: "192.0.2.1",
		},
		{
			name: "blocked with whitelist",
			config: ipfilter.Config{
				WhiteList: []string{
					"123.123.123.123",
				},
				BlockByDefault: true,
			},
			ip:  "223.123.123.123:1234",
			err: echo.NewHTTPError(http.StatusForbidden, fmt.Sprintf("IP address %s not allowed", "223.123.123.123")),
		},
		{
			name: "not blocked",
			config: ipfilter.Config{
				WhiteList: []string{
					"223.123.123.123",
				},
			},
			ip: "223.123.123.123:1234",
			// Not blocked.
			err: nil,
		},
		{
			name: "not blocked cidr",
			config: ipfilter.Config{
				WhiteList: []string{
					"223.123.123.0/24",
				},
			},
			ip:  "223.123.123.230:1234",
			err: nil,
		},
		{
			name: "blocked by blacklist",
			config: ipfilter.Config{
				WhiteList: []string{
					"223.123.123.0/24",
				},
				BlackList: []string{
					"223.123.123.230",
				},
			},
			ip:  "223.123.123.230:1234",
			err: echo.NewHTTPError(http.StatusForbidden, fmt.Sprintf("IP address %s not allowed", "223.123.123.230")),
		},
		{
			name:   "allowed by default whitelist",
			config: ipfilter.Config{},
			ip:     "123.123.123.123:1234",
			err:    nil,
		},
		{
			name: "allowed by whitelist",
			config: ipfilter.Config{
				WhiteList: []string{
					"10.1.2.0/24",
					"10.1.4.0/24",
				},
				BlockByDefault: true,
			},
			ip:  "10.1.4.1:80",
			err: nil,
		},
		{
			name: "dynamically allowed by whitelist",
			config: ipfilter.Config{
				WhiteList: []string{
					"10.1.2.0/24",
					// this will be dynamically added "10.1.4.0/24",
				},
				BlockByDefault: true,
				CreatedFilter: func(filter *jpillorafilter.IPFilter) {
					filter.AllowIP("10.1.4.0/24")
				},
			},
			ip:  "10.1.4.1:80",
			err: nil,
		},
		{
			name: "dynamically blocked",
			config: ipfilter.Config{
				WhiteList: []string{
					"10.1.2.0/24", // will be dynamically blocked
					"10.1.4.0/24",
				},
				BlockByDefault: true,
				CreatedFilter: func(filter *jpillorafilter.IPFilter) {
					filter.BlockIP("10.1.2.0/24")
				},
			},
			ip:  "10.1.2.7:80",
			err: echo.NewHTTPError(http.StatusForbidden, fmt.Sprintf("IP address %s not allowed", "10.1.2.7")),
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			e := echo.New()
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
			req.RemoteAddr = tt.ip
			req.Header.Set("X-Forwarded-For", "198.51.100.1")
			res := httptest.NewRecorder()
			c := e.NewContext(req, res)
			h := ipfilter.MiddlewareWithConfig(tt.config)(func(c *echo.Context) error {
				return c.NoContent(http.StatusOK)
			})
			err := h(c)
			if tt.err == nil {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if got, ok := err.(*echo.HTTPError); !ok || got.Code != tt.err.Code || got.Message != tt.err.Message {
				t.Fatalf("got %v, want %v", err, tt.err)
			}
		})
	}
}

func TestClientIP(t *testing.T) {
	cases := []struct {
		name      string
		extractor echo.IPExtractor
		want      int
	}{
		{
			name: "default uses peer",
			want: http.StatusForbidden,
		},
		{
			name:      "configured client IP",
			extractor: func(*http.Request) string { return "192.0.2.2" },
			want:      http.StatusNoContent,
		},
		{
			name:      "empty extractor result",
			extractor: func(*http.Request) string { return "" },
			want:      http.StatusBadRequest,
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			e := echo.New()
			e.IPExtractor = tt.extractor
			e.Use(ipfilter.MiddlewareWithConfig(ipfilter.Config{
				WhiteList:      []string{"192.0.2.2"},
				BlockByDefault: true,
			}))
			e.GET("/", func(c *echo.Context) error { return c.NoContent(http.StatusNoContent) })
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
			req.RemoteAddr = "192.0.2.1:1234"
			req.Header.Set("X-Forwarded-For", "192.0.2.2")
			res := httptest.NewRecorder()
			e.ServeHTTP(res, req)
			if res.Code != tt.want {
				t.Fatalf("got status %d, want %d", res.Code, tt.want)
			}
		})
	}
}
