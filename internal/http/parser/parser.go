package parser

import (
	"fmt"
	"strings"
	"time"
	"users-subscriptions/internal/entity"
	"users-subscriptions/internal/http/client_entity"
)

func ParseMonthYear(input string) (time.Time, error) {
	parts := strings.Split(input, "-")
	if len(parts) != 2 {
		return time.Time{}, fmt.Errorf("invalid date value: %s", input)
	}

	yearStr, monthStr := parts[1], parts[0]

	year, err := time.Parse("2006", yearStr)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid year value: %s", yearStr)
	}

	month, err := time.Parse("01", monthStr)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid month value: %s", monthStr)
	}

	t := time.Date(year.Year(), time.Month(month.Month()), 1, 0, 0, 0, 0, time.UTC)
	return t, nil
}

func ParseClientSubscriptionToEntity(clientSubscription client_entity.ClientSubscription) (*entity.UserSubscription, error) {
	subscription := entity.UserSubscription{
		Id:          clientSubscription.Id,
		ServiceName: clientSubscription.ServiceName,
		Price:       clientSubscription.Price,
		UserId:      clientSubscription.UserId,
	}

	startDate, err := ParseMonthYear(clientSubscription.StartDate)
	if err != nil {
		return nil, fmt.Errorf("invalid start date value")
	}

	if clientSubscription.EndDate != nil {
		endDate, err := ParseMonthYear(*clientSubscription.EndDate)
		if err != nil {
			return nil, fmt.Errorf("invalid end date value")
		}
		subscription.EndDate = &endDate
	}
	subscription.StartDate = startDate
	subscription.EndDate = nil

	return &subscription, nil
}
