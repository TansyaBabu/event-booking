package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"event-booking/internal/model"
	"event-booking/internal/service"
)

type AttendeeHandler struct {
	svc      service.AttendeeService
	bookings service.BookingService
}

func NewAttendeeHandler(svc service.AttendeeService, bookings service.BookingService) *AttendeeHandler {
	return &AttendeeHandler{svc: svc, bookings: bookings}
}

func (h *AttendeeHandler) Register(rg *gin.RouterGroup) {
	g := rg.Group("/attendees")
	g.POST("", h.Create)
	g.GET("", h.List)
	g.GET("/:id", h.Get)
	g.PUT("/:id", h.Update)
	g.GET("/:id/bookings", h.Bookings)
}

func (r AttendeeRequest) toInput() model.AttendeeInput {
	return model.AttendeeInput{Name: r.Name, Email: r.Email, PhoneNumber: r.PhoneNumber}
}

func (h *AttendeeHandler) Create(c *gin.Context) {
	var req AttendeeRequest
	if !bindJSON(c, &req) {
		return
	}
	a, err := h.svc.Register(c.Request.Context(), req.toInput())
	if err != nil {
		writeError(c, err)
		return
	}
	c.Header("Location", "/api/v1/attendees/"+itoa(a.ID))
	c.JSON(http.StatusCreated, a)
}

func (h *AttendeeHandler) List(c *gin.Context) {
	errs := map[string]string{}
	f := model.AttendeeFilter{Search: c.Query("search"), Pagination: pagination(c, errs)}
	if queryErrors(c, errs) {
		return
	}
	page, err := h.svc.List(c.Request.Context(), f)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, page)
}

func (h *AttendeeHandler) Get(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	a, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, a)
}

func (h *AttendeeHandler) Update(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	var req AttendeeRequest
	if !bindJSON(c, &req) {
		return
	}
	a, err := h.svc.Update(c.Request.Context(), id, req.toInput())
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, a)
}

// Bookings: GET /api/v1/attendees/:id/bookings?status=&page=&limit=
func (h *AttendeeHandler) Bookings(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	errs := map[string]string{}
	f := model.BookingFilter{Status: c.Query("status"), Pagination: pagination(c, errs)}
	if queryErrors(c, errs) {
		return
	}
	page, err := h.bookings.ListByAttendee(c.Request.Context(), id, f)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, page)
}
