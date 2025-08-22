package model

import (
	"time"

	"github.com/google/uuid"
)

type Subscription struct {
	ID          int       `json:"id" db:"id"`
	ServiceName string    `json:"service_name" db:"service_name"`
	Price       int       `json:"price" db:"price"`
	UserID      uuid.UUID `json:"user_id" db:"user_id"`
	StartDate   string    `json:"start_date" db:"start_date"`
	EndDate     *string   `json:"end_date,omitempty" db:"end_date"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type CreateSubscriptionRequest struct {
	ServiceName string    `json:"service_name" validate:"required,min=1,max=255"`
	Price       int       `json:"price" validate:"required,min=0"`
	UserID      uuid.UUID `json:"user_id" validate:"required"`
	StartDate   string    `json:"start_date" validate:"required,date_format=MM-YYYY"`
	EndDate     *string   `json:"end_date,omitempty" validate:"omitempty,date_format=MM-YYYY"`
}

type UpdateSubscriptionRequest struct {
	ServiceName *string `json:"service_name,omitempty" validate:"omitempty,min=1,max=255"`
	Price       *int    `json:"price,omitempty" validate:"omitempty,min=0"`
	EndDate     *string `json:"end_date,omitempty" validate:"omitempty,date_format=MM-YYYY"`
}

type SummaryRequest struct {
	PeriodStart string     `json:"period_start" validate:"required,date_format=MM-YYYY"`
	PeriodEnd   string     `json:"period_end" validate:"required,date_format=MM-YYYY"`
	UserID      *uuid.UUID `json:"user_id,omitempty"`
	ServiceName *string    `json:"service_name,omitempty"`
}

type SummaryResponse struct {
	TotalCost   int        `json:"total_cost"`
	PeriodStart string     `json:"period_start"`
	PeriodEnd   string     `json:"period_end"`
	UserID      *uuid.UUID `json:"user_id,omitempty"`
	ServiceName *string    `json:"service_name,omitempty"`
}
