package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func commonHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Content-Security-Policy",
			"default-src 'self'; style-src 'self' fonts.googleapis.com; font-src fonts.gstatic.com")
		c.Writer.Header().Set("Referrer-Policy", "origin-when-cross-origin")
		c.Writer.Header().Set("X-Frame-Options", "DENY")
		c.Writer.Header().Set("X-XSS-Protection", "0")

		c.Next()
	}
}

func (app *application) logRequest() gin.HandlerFunc {
	return func(c *gin.Context) {
		var (
			ip     = c.Request.RemoteAddr
			proto  = c.Request.Proto
			uri    = c.Request.URL.RequestURI()
			method = c.Request.Method
			status = c.Writer.Status()
		)

		c.Next()
		app.logger.Info("received request", "ip", ip, "proto", proto,
			"uri", uri, "method", method, "status", status)
	}
}

func (app *application) recoverPanic() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			pv := recover()

			if pv != nil {
				c.Writer.Header().Set("Connection", "close")
				app.serverError(c, fmt.Errorf("%v", pv))
			}
		}()

		c.Next()
	}
}
