package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"event-booking/internal/model"
	"event-booking/internal/service"
)

// VenueHandler speaks HTTP only: bind, call the service, write the response.
type VenueHandler struct {
	svc service.VenueService
}

func NewVenueHandler(svc service.VenueService) *VenueHandler {
	return &VenueHandler{svc: svc}
}

func (h *VenueHandler) Register(rg *gin.RouterGroup) {
	g := rg.Group("/venues")
	g.POST("", h.Create)
	g.GET("", h.List)
	g.GET("/:id", h.Get)
	g.PUT("/:id", h.Update)
	g.DELETE("/:id", h.Delete)
}

func (r VenueRequest) toInput() model.VenueInput {
	return model.VenueInput{Name: r.Name, Address: r.Address, MaxCapacity: r.MaxCapacity}
}

// Create godoc: POST /api/v1/venues -> 201
func (h *VenueHandler) Create(c *gin.Context) {
	var req VenueRequest
	if !bindJSON(c, &req) {
		return
	}
	v, err := h.svc.Create(c.Request.Context(), req.toInput())
	if err != nil {
		writeError(c, err)
		return
	}
	c.Header("Location", "/api/v1/venues/"+itoa(v.ID))
	c.JSON(http.StatusCreated, v)
}

// List: GET /api/v1/venues?search=&page=&limit=
func (h *VenueHandler) List(c *gin.Context) {
	errs := map[string]string{}
	f := model.VenueFilter{Search: c.Query("search"), Pagination: pagination(c, errs)}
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

func (h *VenueHandler) Get(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	v, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, v)
}

func (h *VenueHandler) Update(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	var req VenueRequest
	if !bindJSON(c, &req) {
		return
	}
	v, err := h.svc.Update(c.Request.Context(), id, req.toInput())
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, v)
}

func (h *VenueHandler) Delete(c *gin.Context) {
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
