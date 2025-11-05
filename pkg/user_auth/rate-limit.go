package userauth

import (
	"fmt"
	"time"

	"github.com/didip/tollbooth/v8"
	"github.com/didip/tollbooth/v8/limiter"
	"github.com/gin-gonic/gin"
)

// create global limiter once
var lmt = tollbooth.NewLimiter(1, &limiter.ExpirableOptions{
	DefaultExpirationTTL: time.Hour,
})

func init() {
	// configure once
	lmt.SetIPLookup(limiter.IPLookup{
		Name:           "RemoteAddr",
		IndexFromRight: 0,
	})
	lmt.SetMessage("You've reached the maximum request limit.")
	lmt.SetMessageContentType("text/plain; charset=utf-8")
}

// Middleware uses global limiter
func RateLimiterMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		httpError := tollbooth.LimitByRequest(lmt, c.Writer, c.Request)
		if httpError != nil {
			fmt.Println("Rate limited:", c.Request.RemoteAddr)
			c.Header("Content-Type", lmt.GetMessageContentType())
			c.String(httpError.StatusCode, httpError.Message)
			c.Abort()
			return
		}
		c.Next()
	}
}
