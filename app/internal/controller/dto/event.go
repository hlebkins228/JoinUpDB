package dto

import (
	"JoinUp/internal/models"
	"strconv"
	"strings"
	"time"
)

type CreateEventRequest struct {
	Name            string         `json:"name" validate:"required,min=5,max=100"`
	Desc            string         `json:"desc,omitempty"`
	EventTime       time.Time      `json:"event_time" validate:"required"`
	TelegramChatURL string         `json:"telegram_chat_url,omitempty" validate:"omitempty,url"`
	City            string         `json:"city" validate:"required"`
	Location        *EventLocation `json:"location" validate:"required"`
	ImageID         *int           `json:"image_id,omitempty"`
}

type UpdateEventRequest struct {
	CategoryIDs     []int          `json:"category_ids" validate:"omitempty,unique,dive,gt=0"`
	ID              int            `param:"id" json:"-" validate:"required,gte=1"`
	Name            string         `json:"name" validate:"required,min=5,max=100"`
	Desc            string         `json:"desc,omitempty"`
	EventTime       time.Time      `json:"event_time" validate:"required"`
	TelegramChatURL string         `json:"telegram_chat_url,omitempty" validate:"omitempty,url"`
	City            string         `json:"city" validate:"required"`
	Location        *EventLocation `json:"location" validate:"required"`
	ImageID         *int           `json:"image_id,omitempty"`
}

type EventSearchRequest struct {
	Name        *string    `query:"name"`
	EventFrom   *time.Time `query:"event_from"`
	EventTo     *time.Time `query:"event_to"`
	City        *string    `query:"city"`
	CategoryIDs []int      `query:"category_id"`
}

type AddEventCategoryRequest struct {
	EventID    int `param:"id" validate:"required,gte=1"`
	CategoryID int `param:"categoryId" json:"-" validate:"required,gte=1"`
}

type EventLocation struct {
	Name      string   `json:"name" validate:"required"`
	Longitude *float64 `json:"longitude" validate:"required"`
	Latitude  *float64 `json:"latitude" validate:"required"`
	Address   string   `json:"address" validate:"required"`
}

type EventIDRequest struct {
	ID int `param:"id" validate:"required,gte=1"`
}

type EventResponse struct {
	EventDetails
	ImageID *int `json:"image_id,omitempty"`
}

type EventResponseV2 struct {
	EventDetails
	ImageID *int             `json:"image_id"`
	Creator *EventMemberV2   `json:"creator"`
	Members []*EventMemberV2 `json:"members,omitempty"`
}

type EventDetails struct {
	ID              int                 `json:"id"`
	CreatorID       int                 `json:"creator_id"`
	Name            string              `json:"name"`
	Desc            string              `json:"desc,omitempty"`
	CreatedAt       time.Time           `json:"created_at"`
	UpdatedAt       time.Time           `json:"updated_at"`
	EventTime       time.Time           `json:"event_time"`
	TelegramChatURL string              `json:"telegram_chat_url,omitempty"`
	City            string              `json:"city"`
	Creator         *EventMember        `json:"creator,omitempty"`
	Members         []*EventMember      `json:"members,omitempty"`
	Categories      []*CategoryResponse `json:"categories,omitempty"`
	Location        *EventLocation      `json:"location"`
	Deleted         bool                `json:"deleted"`
}

type EventIDResponse struct {
	ID int `json:"id"`
}

type EventsResponse struct {
	Events []*EventResponse `json:"events"`
}

type ImageIDResponse struct {
	ID int `json:"id"`
}

type CategoryResponse struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type EventMember struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	AvatarID *int   `json:"avatar_id,omitempty"`
}

type EventMemberV2 struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	ImageID *int   `json:"image_id,omitempty"`
}

type CategoriesResponse struct {
	Categories []*CategoryResponse `json:"categories"`
}

func (r *CreateEventRequest) ToModel() models.Event {
	return models.Event{
		Name:            r.Name,
		Desc:            r.Desc,
		EventTime:       r.EventTime.UTC(),
		TelegramChatURL: r.TelegramChatURL,
		City:            r.City,
		Location:        r.Location.ToModel(),
		ImageID:         r.ImageID,
	}
}

func (r *UpdateEventRequest) ToModel() models.Event {
	return models.Event{
		ID:              r.ID,
		Name:            r.Name,
		Desc:            r.Desc,
		EventTime:       r.EventTime.UTC(),
		TelegramChatURL: r.TelegramChatURL,
		City:            r.City,
		Location:        r.Location.ToModel(),
		ImageID:         r.ImageID,
	}
}

func (r *EventSearchRequest) ToModel() models.EventSearchFilter {
	return models.EventSearchFilter{
		Name:        emptyStringToNil(r.Name),
		EventFrom:   timeToUTC(r.EventFrom),
		EventTo:     timeToUTC(r.EventTo),
		City:        emptyStringToNil(r.City),
		CategoryIDs: r.CategoryIDs,
	}
}

func ParseCategoryIDs(values []string) ([]int, error) {
	ids := make([]int, 0)
	for _, value := range values {
		for _, part := range strings.Split(value, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			id, err := strconv.Atoi(part)
			if err != nil {
				return nil, err
			}
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func (l *EventLocation) ToModel() models.Location {
	return models.Location{
		Name:      l.Name,
		Longitude: *l.Longitude,
		Latitude:  *l.Latitude,
		Address:   l.Address,
	}
}

func emptyStringToNil(value *string) *string {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	return &trimmed
}

func timeToUTC(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	utc := value.UTC()
	return &utc
}

func EventsFromModels(events []*models.Event) *EventsResponse {
	response := &EventsResponse{Events: make([]*EventResponse, 0, len(events))}
	for _, event := range events {
		response.Events = append(response.Events, EventFromModel(event))
	}
	return response
}

func CategoriesFromModels(categories []*models.Category) *CategoriesResponse {
	response := &CategoriesResponse{Categories: make([]*CategoryResponse, 0, len(categories))}
	for _, category := range categories {
		response.Categories = append(response.Categories, &CategoryResponse{ID: category.ID, Name: category.Name})
	}
	return response
}

func EventFromModel(event *models.Event) *EventResponse {
	var creator *EventMember
	if event.Creator.ID != 0 {
		creator = modelMemberToDTO(event.Creator)
	}

	return &EventResponse{ImageID: event.ImageID, EventDetails: EventDetails{
		ID:              event.ID,
		CreatorID:       event.CreatorID,
		Name:            event.Name,
		Desc:            event.Desc,
		CreatedAt:       event.CreatedAt,
		UpdatedAt:       event.UpdatedAt,
		EventTime:       event.EventTime,
		TelegramChatURL: event.TelegramChatURL,
		City:            event.City,
		Creator:         creator,
		Members:         modelMembersToDTO(event.Members),
		Categories:      modelCategoriesToDTO(event.Categories),
		Location:        modelLocationToDTO(event.Location),
		Deleted:         event.Deleted,
	}}
}

func EventV2FromResponse(event *EventResponse) EventResponseV2 {
	response := EventResponseV2{
		EventDetails: event.EventDetails,
		ImageID:      event.ImageID,
		Members:      make([]*EventMemberV2, 0, len(event.Members)),
	}
	if event.Creator != nil {
		response.Creator = &EventMemberV2{ID: event.Creator.ID, Name: event.Creator.Name, ImageID: event.Creator.AvatarID}
	}
	for _, member := range event.Members {
		response.Members = append(response.Members, &EventMemberV2{ID: member.ID, Name: member.Name, ImageID: member.AvatarID})
	}
	return response
}

func modelCategoriesToDTO(categories []models.Category) []*CategoryResponse {
	resp := make([]*CategoryResponse, 0, len(categories))
	for _, category := range categories {
		resp = append(resp, &CategoryResponse{
			ID:   category.ID,
			Name: category.Name,
		})
	}
	return resp
}

func modelMembersToDTO(members []models.EventMember) []*EventMember {
	resp := make([]*EventMember, 0, len(members))
	for _, member := range members {
		resp = append(resp, modelMemberToDTO(member))
	}
	return resp
}

func modelMemberToDTO(member models.EventMember) *EventMember {
	return &EventMember{
		ID:       member.ID,
		Name:     member.Name,
		AvatarID: member.AvatarID,
	}
}

func modelLocationToDTO(loc models.Location) *EventLocation {
	return &EventLocation{
		Name:      loc.Name,
		Longitude: &loc.Longitude,
		Latitude:  &loc.Latitude,
		Address:   loc.Address,
	}
}
