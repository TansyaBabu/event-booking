// Package router wires middleware, handlers and routes.
package router

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"event-booking/internal/handler"
	"event-booking/internal/service"
)

func New(s *service.Services) *gin.Engine {
	handler.RegisterValidators()

	r := gin.New()
	r.HandleMethodNotAllowed = true
	r.Use(gin.Logger(), recovery())

	r.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })

	v1 := r.Group("/api/v1")
	handler.NewVenueHandler(s.Venues).Register(v1)
	handler.NewEventHandler(s.Events, s.Bookings).Register(v1)
	handler.NewAttendeeHandler(s.Attendees, s.Bookings).Register(v1)
	handler.NewBookingHandler(s.Bookings).Register(v1)
	handler.NewReportHandler(s.Reports).Register(v1)

	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, handler.ErrorBody{Error: handler.ErrorDetail{
			Code: "ROUTE_NOT_FOUND", Message: "no route for " + c.Request.Method + " " + c.Request.URL.Path}})
	})
	r.NoMethod(func(c *gin.Context) {
		c.JSON(http.StatusMethodNotAllowed, handler.ErrorBody{Error: handler.ErrorDetail{
			Code: "METHOD_NOT_ALLOWED", Message: c.Request.Method + " is not allowed on " + c.Request.URL.Path}})
	})
	return r
}

// recovery turns a panic into a JSON 500 instead of an HTML page.
func recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if v := recover(); v != nil {
				log.Printf("PANIC %s %s: %v", c.Request.Method, c.Request.URL.Path, v)
				c.AbortWithStatusJSON(http.StatusInternalServerError, handler.ErrorBody{Error: handler.ErrorDetail{
					Code: "INTERNAL_ERROR", Message: "an unexpected error occurred"}})
			}
		}()
		c.Next()
	}
}
