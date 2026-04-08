package proxy

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/valyala/fasthttp"
)

// client is a shared fasthttp client used for all proxy calls.
var client = &fasthttp.Client{
	ReadTimeout:  10 * time.Second,
	WriteTimeout: 10 * time.Second,
}

// Forward proxies the incoming Fiber request to targetURL and writes the response back.
// It preserves method, body, and relevant headers (including X-User-ID injected by JWT middleware).
func Forward(targetURL string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		req := fasthttp.AcquireRequest()
		resp := fasthttp.AcquireResponse()
		defer fasthttp.ReleaseRequest(req)
		defer fasthttp.ReleaseResponse(resp)

		// Build destination URL: targetURL + path (without the /api/v1/<service> prefix).
		req.SetRequestURI(targetURL + string(c.Request().RequestURI()))
		req.Header.SetMethodBytes(c.Request().Header.Method())
		req.SetBody(c.Body())

		// Copy selected request headers.
		c.Request().Header.VisitAll(func(key, val []byte) {
			k := string(key)
			// Forward content-type, authorization, and our custom header.
			switch k {
			case "Content-Type", "Accept", "X-User-ID", "X-Request-Id":
				req.Header.SetBytesKV(key, val)
			}
		})

		if err := client.Do(req, resp); err != nil {
			return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
				"error": fmt.Sprintf("upstream error: %v", err),
			})
		}

		// Copy response status + body.
		c.Status(resp.StatusCode())
		c.Set("Content-Type", string(resp.Header.ContentType()))
		return c.Send(resp.Body())
	}
}
