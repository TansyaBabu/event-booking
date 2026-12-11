package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"event-booking/internal/model"
	"event-booking/internal/service"
)

type EventHandler struct {
	svc      service.EventService
	bookings service.BookingService
}

func NewEventHandler(svc service.EventService, bookings service.BookingService) *EventHandler {
	return &EventHandler{svc: svc, bookings: bookings}
}

func (h *EventHandler) Register(rg *gin.RouterGroup) {
	g := rg.Group("/events")
	g.POST("", h.Create)
	g.GET("", h.List)
	g.GET("/:id", h.Get)
	g.PUT("/:id", h.Update)
	g.DELETE("/:id", h.Delete)
	g.GET("/:id/bookings", h.Bookings)
}

func itoa(n int) string { return strconv.Itoa(n) }

func (r EventRequest) toInput() model.EventInput {
	return model.EventInput{
		Name: r.Name, Description: r.Description, EventDate: r.EventDate,
		StartTime: r.StartTime, EndTime: r.EndTime, VenueID: r.VenueID,
		TotalTickets: r.TotalTickets, Status: r.Status,
	}
}

func (h *EventHandler) Create(c *gin.Context) {
	var req EventRequest
	if !bindJSON(c, &req) {
		return
	}
	e, err := h.svc.Create(c.Request.Context(), req.toInput())
	if err != nil {
		writeError(c, err)
		return
	}
	c.Header("Location", "/api/v1/events/"+itoa(e.ID))
	c.JSON(http.StatusCreated, e)
}

// List: GET /api/v1/events?search=&date=&from=&to=&status=&venue_id=&available=&sort=&page=&limit=
func (h *EventHandler) List(c *gin.Context) {
	errs := map[string]string{}
	f := model.EventFilter{
		Search:        c.Query("search"),
		Date:          queryDate(c, "date", errs),
		From:          queryDate(c, "from", errs),
		To:            queryDate(c, "to", errs),
		Status:        c.Query("status"),
		VenueID:       queryInt(c, "venue_id", errs),
		OnlyAvailable: queryBool(c, "available", errs),
		Sort:          c.Query("sort"),
		Pagination:    pagination(c, errs),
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

func (h *EventHandler) Get(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	e, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, e)
}

func (h *EventHandler) Update(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	var req EventRequest
	if !bindJSON(c, &req) {
		return
	}
	e, err := h.svc.Update(c.Request.Context(), id, req.toInput())
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, e)
}

func (h *EventHandler) Delete(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// Bookings: GET /api/v1/events/:id/bookings?status=&page=&limit=
func (h *EventHandler) Bookings(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	errs := map[string]string{}
	f := model.BookingFilter{Status: c.Query("status"), Pagination: pagination(c, errs)}
	if queryErrors(c, errs) {
		return
	}
	page, err := h.bookings.ListByEvent(c.Request.Context(), id, f)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, page)
}
