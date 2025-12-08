package usecase

import (
	"context"
	"time"
	"users-subscriptions/internal/entity"
)

type UserSubscriptionUseCase interface {
	AddNewSubscription(ctx context.Context, subscription entity.UserSubscription) error
	EditSubscription(ctx context.Context, subscription entity.UserSubscription) error
	DeleteSubscription(ctx context.Context, subscriptionId string) error
	GetAllSubscriptions(ctx context.Context) ([]entity.UserSubscription, error)
	FilteredSubscriptionsCost(ctx context.Context, userId string, serviceName string, filterStartDate time.Time, filterEndDate time.Time) (*int, error)
}
