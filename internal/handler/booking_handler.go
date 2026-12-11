package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"event-booking/internal/model"
	"event-booking/internal/service"
)

type BookingHandler struct {
	svc service.BookingService
}

func NewBookingHandler(svc service.BookingService) *BookingHandler {
	return &BookingHandler{svc: svc}
}

func (h *BookingHandler) Register(rg *gin.RouterGroup) {
	g := rg.Group("/bookings")
	g.POST("", h.Create)
	g.GET("", h.List)
	g.GET("/:id", h.Get)
	g.PATCH("/:id", h.Update)
}

func (h *BookingHandler) Create(c *gin.Context) {
	var req BookingRequest
	if !bindJSON(c, &req) {
		return
	}
	b, err := h.svc.Book(c.Request.Context(), model.BookingInput{
		AttendeeID: req.AttendeeID, EventID: req.EventID, NumberOfTickets: req.NumberOfTickets,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.Header("Location", "/api/v1/bookings/"+itoa(b.ID))
	c.JSON(http.StatusCreated, b)
}

// List: GET /api/v1/bookings?event_id=&attendee_id=&status=&page=&limit=
func (h *BookingHandler) List(c *gin.Context) {
	errs := map[string]string{}
	f := model.BookingFilter{
		EventID:    queryInt(c, "event_id", errs),
		AttendeeID: queryInt(c, "attendee_id", errs),
		Status:     c.Query("status"),
		Pagination: pagination(c, errs),
	}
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

func (h *BookingHandler) Get(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	b, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, b)
}

// Update: PATCH /api/v1/bookings/:id  {"status": "cancelled"}
// Cancels the booking and returns its tickets to the event.
func (h *BookingHandler) Update(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	var req UpdateBookingRequest
	if !bindJSON(c, &req) {
		return
	}
	b, err := h.svc.Cancel(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, b)
}
