package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"event-booking/internal/service"
)

// ReportHandler exposes the "required queries" of the assessment.
type ReportHandler struct {
	svc service.ReportService
}

func NewReportHandler(svc service.ReportService) *ReportHandler {
	return &ReportHandler{svc: svc}
}

func (h *ReportHandler) Register(rg *gin.RouterGroup) {
	g := rg.Group("/reports")
	g.GET("/upcoming-events", h.Upcoming)
	g.GET("/events-with-available-tickets", h.Available)
	g.GET("/full-events", h.Full)
	g.GET("/tickets-per-event", h.TicketsPerEvent)
	g.GET("/top-attendees", h.TopAttendees)
}

func (h *ReportHandler) Upcoming(c *gin.Context) {
	errs := map[string]string{}
	p := pagination(c, errs)
	if queryErrors(c, errs) {
		return
	}
	page, err := h.svc.UpcomingEvents(c.Request.Context(), p)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, page)
}

func (h *ReportHandler) Available(c *gin.Context) {
	errs := map[string]string{}
	p := pagination(c, errs)
	if queryErrors(c, errs) {
		return
	}
	page, err := h.svc.EventsWithAvailableTickets(c.Request.Context(), p)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, page)
}

func (h *ReportHandler) Full(c *gin.Context) {
	errs := map[string]string{}
	p := pagination(c, errs)
	if queryErrors(c, errs) {
		return
	}
	page, err := h.svc.FullEvents(c.Request.Context(), p)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, page)
}

func (h *ReportHandler) TicketsPerEvent(c *gin.Context) {
	rows, err := h.svc.TicketsPerEvent(c.Request.Context())
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rows})
}

func (h *ReportHandler) TopAttendees(c *gin.Context) {
	top, err := h.svc.TopAttendees(c.Request.Context())
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, top)
}
