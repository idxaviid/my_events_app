package handler

import (
	"errors"
	"net/http"
	"strconv"

	"rest-api-in-gin/internal/application"
	appattendee "rest-api-in-gin/internal/application/attendee"
	appevent "rest-api-in-gin/internal/application/event"

	"github.com/gin-gonic/gin"
)

type EventHandler struct {
	eventService    *appevent.Service
	attendeeService *appattendee.Service
}

func NewEventHandler(eventService *appevent.Service, attendeeService *appattendee.Service) *EventHandler {
	return &EventHandler{eventService: eventService, attendeeService: attendeeService}
}

type eventRequest struct {
	Name        string `json:"name" binding:"required,min=3"`
	Description string `json:"description" binding:"required,min=10"`
	Date        string `json:"date" binding:"required"`
	Location    string `json:"location" binding:"required,min=3"`
}

// GetAll returns all events
//
//	@Summary		Returns all events
//	@Description	Returns all events
//	@Tags			events
//	@Accept			json
//	@Produce		json
//	@Success		200	{object}	[]event.Event
//	@Router			/api/v1/events [get]
func (h *EventHandler) GetAll(c *gin.Context) {
	events, err := h.eventService.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve events"})
		return
	}
	c.JSON(http.StatusOK, events)
}

// Get returns a single event
//
//	@Summary		Returns a single event
//	@Description	Returns a single event
//	@Tags			events
//	@Accept			json
//	@Produce		json
//	@Param			id	path		int	true	"Event ID"
//	@Success		200	{object}	event.Event
//	@Router			/api/v1/events/{id} [get]
func (h *EventHandler) Get(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	event, err := h.eventService.Get(id)
	if err != nil {
		if errors.Is(err, application.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve event"})
		return
	}

	c.JSON(http.StatusOK, event)
}

// Create creates a new event
//
//	@Summary		Creates a new event
//	@Description	Creates a new event
//	@Tags			events
//	@Accept			json
//	@Produce		json
//	@Param			event	body		eventRequest	true	"Event data"
//	@Success		201		{object}	event.Event
//	@Router			/api/v1/events [post]
//	@Security		BearerAuth
func (h *EventHandler) Create(c *gin.Context) {
	var req eventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user := getUserFromContext(c)
	event, err := h.eventService.Create(user.ID, req.Name, req.Description, req.Date, req.Location)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create event"})
		return
	}

	c.JSON(http.StatusCreated, event)
}

// Update updates an existing event
//
//	@Summary		Updates an existing event
//	@Description	Updates an existing event
//	@Tags			events
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int				true	"Event ID"
//	@Param			event	body		eventRequest	true	"Event data"
//	@Success		200		{object}	event.Event
//	@Router			/api/v1/events/{id} [put]
//	@Security		BearerAuth
func (h *EventHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	var req eventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user := getUserFromContext(c)
	event, err := h.eventService.Update(id, user.ID, req.Name, req.Description, req.Date, req.Location)
	if err != nil {
		if errors.Is(err, application.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
			return
		}
		if errors.Is(err, application.ErrForbidden) {
			c.JSON(http.StatusForbidden, gin.H{"error": "You are not authorized to update this event"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update event"})
		return
	}

	c.JSON(http.StatusOK, event)
}

// Delete deletes an existing event
//
//	@Summary		Deletes an existing event
//	@Description	Deletes an existing event
//	@Tags			events
//	@Accept			json
//	@Produce		json
//	@Param			id	path	int	true	"Event ID"
//	@Success		204
//	@Router			/api/v1/events/{id} [delete]
//	@Security		BearerAuth
func (h *EventHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	user := getUserFromContext(c)
	if err := h.eventService.Delete(id, user.ID); err != nil {
		if errors.Is(err, application.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
			return
		}
		if errors.Is(err, application.ErrForbidden) {
			c.JSON(http.StatusForbidden, gin.H{"error": "You are not authorized to delete this event"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete event"})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

// GetAttendees returns all attendees for an event
//
//	@Summary		Returns all attendees for a given event
//	@Description	Returns all attendees for a given event
//	@Tags			attendees
//	@Accept			json
//	@Produce		json
//	@Param			id	path		int	true	"Event ID"
//	@Success		200	{object}	[]user.User
//	@Router			/api/v1/events/{id}/attendees [get]
func (h *EventHandler) GetAttendees(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	users, err := h.attendeeService.GetByEvent(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve attendees"})
		return
	}

	c.JSON(http.StatusOK, users)
}

// AddAttendee adds an attendee to an event
//
//	@Summary		Adds an attendee to an event
//	@Description	Adds an attendee to an event
//	@Tags			attendees
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int	true	"Event ID"
//	@Param			userId	path		int	true	"User ID"
//	@Success		201		{object}	attendee.Attendee
//	@Router			/api/v1/events/{id}/attendees/{userId} [post]
//	@Security		BearerAuth
func (h *EventHandler) AddAttendee(c *gin.Context) {
	eventID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	userID, err := strconv.Atoi(c.Param("userId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	requestingUser := getUserFromContext(c)
	attendee, err := h.attendeeService.AddAttendee(eventID, userID, requestingUser.ID)
	if err != nil {
		if errors.Is(err, application.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Event or user not found"})
			return
		}
		if errors.Is(err, application.ErrForbidden) {
			c.JSON(http.StatusForbidden, gin.H{"error": "You are not authorized to add an attendee"})
			return
		}
		if errors.Is(err, application.ErrConflict) {
			c.JSON(http.StatusConflict, gin.H{"error": "Attendee already exists"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add attendee"})
		return
	}

	c.JSON(http.StatusCreated, attendee)
}

// GetEventsByAttendee returns all events for a given attendee
//
//	@Summary		Returns all events for a given attendee
//	@Description	Returns all events for a given attendee
//	@Tags			attendees
//	@Accept			json
//	@Produce		json
//	@Param			id	path		int	true	"User ID"
//	@Success		200	{object}	[]event.Event
//	@Router			/api/v1/attendees/{id}/events [get]
func (h *EventHandler) GetEventsByAttendee(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid attendee ID"})
		return
	}

	events, err := h.attendeeService.GetEventsByUser(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get events"})
		return
	}

	c.JSON(http.StatusOK, events)
}

// DeleteAttendee removes an attendee from an event
//
//	@Summary		Deletes an attendee from an event
//	@Description	Deletes an attendee from an event
//	@Tags			attendees
//	@Accept			json
//	@Produce		json
//	@Param			id		path	int	true	"Event ID"
//	@Param			userId	path	int	true	"User ID"
//	@Success		204
//	@Router			/api/v1/events/{id}/attendees/{userId} [delete]
//	@Security		BearerAuth
func (h *EventHandler) DeleteAttendee(c *gin.Context) {
	eventID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	userID, err := strconv.Atoi(c.Param("userId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	requestingUser := getUserFromContext(c)
	if err := h.attendeeService.RemoveAttendee(eventID, userID, requestingUser.ID); err != nil {
		if errors.Is(err, application.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
			return
		}
		if errors.Is(err, application.ErrForbidden) {
			c.JSON(http.StatusForbidden, gin.H{"error": "You are not authorized to remove this attendee"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete attendee"})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}
