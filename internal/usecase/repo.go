package usecase

import (
	"context"
	"fmt"
	"time"
	"users-subscriptions/db/postgres"
	"users-subscriptions/internal/entity"
)

type SubscriptionsRepo struct {
	*postgres.Postgres
}

func NewSubscriptionsRepo(pg *postgres.Postgres) *SubscriptionsRepo {
	return &SubscriptionsRepo{pg}
}

func (r *SubscriptionsRepo) GetAllSubscriptions(ctx context.Context) ([]entity.UserSubscription, error) {
	sql := `select id,
       		service_name,
       		price,
       		user_id,
       		start_date,
       		end_date
		from users_subscriptions`

	rows, err := r.Pool.Query(ctx, sql)

	if err != nil {
		return nil, fmt.Errorf("SubscriptionsRepo - GetAllSubscriptions - r.Pool.Query: %w", err)
	}

	results := make([]entity.UserSubscription, 0, 100)
	for rows.Next() {
		var subscription entity.UserSubscription

		err = rows.Scan(&subscription.Id, &subscription.ServiceName, &subscription.Price, &subscription.UserId, &subscription.StartDate, &subscription.EndDate)
		if err != nil {
			return nil, fmt.Errorf("SubscriptionsRepo - GetAllSubscriptions - rows.Scan: %w", err)
		}

		results = append(results, subscription)
	}

	return results, nil
}

func (r *SubscriptionsRepo) AddNewSubscription(ctx context.Context, subscription entity.UserSubscription) error {
	var err error

	sql := `insert into users_subscriptions (id, service_name, price, user_id, start_date, end_date)
				values ($1, $2, $3, $4, $5, $6)`
	_, err = r.Pool.Exec(ctx, sql, subscription.Id, subscription.ServiceName, subscription.Price, subscription.UserId,
		subscription.StartDate, subscription.EndDate)

	if err != nil {
		return fmt.Errorf("SubscriptionsRepo - AddNewSubscription - r.Pool.Exec: %w", err)
	}

	return nil
}

func (r *SubscriptionsRepo) EditSubscription(ctx context.Context, subscription entity.UserSubscription) error {
	var err error

	sql := `UPDATE "users_subscriptions"
				SET service_name = $2,
					price  		 = $3,
					user_id      = $4,
					start_date   = $5,
					end_date     = $6
				WHERE id = $1`

	_, err = r.Pool.Exec(ctx, sql, subscription.Id, subscription.ServiceName, subscription.Price, subscription.UserId,
		subscription.StartDate, subscription.EndDate)

	if err != nil {
		return fmt.Errorf("SubscriptionsRepo - EditSubscription - r.Pool.Exec: %w", err)
	}

	return nil
}

func (r *SubscriptionsRepo) DeleteSubscription(ctx context.Context, subscriptionId string) error {
	sql := `delete from users_subscriptions
				where id = $1`

	_, err := r.Pool.Exec(ctx, sql, subscriptionId)

	if err != nil {
		return fmt.Errorf("SubscriptionsRepo - DeleteSubscription - r.Pool.Exec: %w", err)
	}

	return nil
}

func (r *SubscriptionsRepo) FilteredSubscriptionsCost(ctx context.Context, userId string, serviceName string, filterStartDate time.Time, filterEndDate time.Time) (*int, error) {
	sql := `select sum(price) from users_subscriptions
    			where user_id = $1 and service_name = $2 and start_date between $3 and $4`

	row := r.Pool.QueryRow(ctx, sql, userId, serviceName, filterStartDate, filterEndDate)

	var result *int
	err := row.Scan(&result)

	if err != nil {
		return nil, fmt.Errorf("SubscriptionsRepo - FilteredSubscriptionsCost - row.Scan: %w", err)
	}

	intZeroValue := 0
	if result == nil {
		return &intZeroValue, nil
	}

	return result, nil
}
