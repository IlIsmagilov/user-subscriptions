package usecase

import (
	"context"
	"fmt"
	"time"
	"users-subscriptions/internal/entity"
)

type UserSubscriptionsUseCase struct {
	subscriptionsRepo *SubscriptionsRepo
}

func New(repo *SubscriptionsRepo) *UserSubscriptionsUseCase {
	return &UserSubscriptionsUseCase{
		subscriptionsRepo: repo,
	}
}

func (us *UserSubscriptionsUseCase) AddNewSubscription(ctx context.Context, subscription entity.UserSubscription) error {
	err := us.subscriptionsRepo.AddNewSubscription(ctx, subscription)

	if err != nil {
		return fmt.Errorf("UserSubscriptionsUseCase - AddNewSubscription - us.subscriptionsRepo.AddNewSubscription: %w", err)
	}

	return nil
}

func (us *UserSubscriptionsUseCase) EditSubscription(ctx context.Context, subscription entity.UserSubscription) error {
	err := us.subscriptionsRepo.EditSubscription(ctx, subscription)

	if err != nil {
		return fmt.Errorf("UserSubscriptionsUseCase - EditSubscription - us.subscriptionsRepo.EditSubscription: %w", err)
	}

	return nil
}

func (us *UserSubscriptionsUseCase) DeleteSubscription(ctx context.Context, subscriptionId string) error {
	err := us.subscriptionsRepo.DeleteSubscription(ctx, subscriptionId)

	if err != nil {
		return fmt.Errorf("UserSubscriptionsUseCase - DeleteSubscription - us.subscriptionsRepo.DeleteSubscription: %w", err)
	}

	return nil
}

func (us *UserSubscriptionsUseCase) GetAllSubscriptions(ctx context.Context) ([]entity.UserSubscription, error) {
	results, err := us.subscriptionsRepo.GetAllSubscriptions(ctx)

	if err != nil {
		return nil, fmt.Errorf("UserSubscriptionsUseCase - GetAllSubscriptions - us.subscriptionsRepo.GetAllSubscriptions: %w", err)
	}

	return results, nil
}

func (us *UserSubscriptionsUseCase) FilteredSubscriptionsCost(ctx context.Context, userId string, serviceName string, filterStartDate time.Time, filterEndDate time.Time) (*int, error) {
	result, err := us.subscriptionsRepo.FilteredSubscriptionsCost(ctx, userId, serviceName, filterStartDate, filterEndDate)

	if err != nil {
		return nil, fmt.Errorf("UserSubscriptionsUseCase - SubscriptionsCostByUserIdServiceName - us.subscriptionsRepo.FilteredSubscriptionsCost: %w", err)
	}

	return result, nil
}
