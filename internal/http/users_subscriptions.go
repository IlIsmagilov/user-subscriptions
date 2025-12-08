package http

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"users-subscriptions/internal/http/client_entity"
	"users-subscriptions/internal/http/parser"
	"users-subscriptions/internal/usecase"
	"users-subscriptions/logger"
)

type usersSubscriptionsRoutes struct {
	t usecase.UserSubscriptionUseCase
	l logger.Interface
}

func newUserRoutes(handler *gin.RouterGroup, t usecase.UserSubscriptionUseCase, l logger.Interface) {
	r := &usersSubscriptionsRoutes{t, l}

	h := handler.Group("/usersSubscriptions")
	{
		h.GET("/subscriptions", r.getAllSubscriptions)
		h.POST("/subscriptions", r.addNewSubscription)
		h.PUT("/subscriptions", r.editSubscription)
		h.DELETE("/subscriptions", r.deleteSubscription)
		h.GET("/filteredCost", r.getFilteredSubscriptionsCost)
	}
}

// @Summary		All subscriptions
// @Tags		usersSubscriptions
// @Description	Getting all user subscriptions
// @Accept		json
// @Produce		json
// @Success		200 {array} ClientSubscription
// @Failure		500
// @Router		/usersSubscriptions/subscriptions [get]
func (r *usersSubscriptionsRoutes) getAllSubscriptions(ctx *gin.Context) {
	res, err := r.t.GetAllSubscriptions(ctx)
	if err != nil {
		r.l.Error(err, "getAllSubscriptions")
		errorResponse(ctx, http.StatusInternalServerError, "server error")

		return
	}
	results := make([]client_entity.ClientSubscription, len(res))
	for index, value := range res {
		results[index] = client_entity.ClientSubscription{
			Id:          value.Id,
			ServiceName: value.ServiceName,
			UserId:      value.UserId,
			Price:       value.Price,
			StartDate:   fmt.Sprintf("%d-%d", int(value.StartDate.Month()), value.StartDate.Year()),
		}

		if value.EndDate != nil {
			endDate := fmt.Sprintf("%d-%d", int(value.EndDate.Month()), value.EndDate.Year())
			results[index].EndDate = &endDate
		}
	}
	ctx.JSON(http.StatusOK, results)
}

// @Summary		Add subscription
// @Tags		usersSubscriptions
// @Description	Adding a new user subscription
// @Accept		json
// @Produce		json
// @Param		subscription body ClientSubscription true "subscription info"
// @Success		200
// @Failure		400
// @Failure		500
// @Router		/usersSubscriptions/subscriptions [post]
func (r *usersSubscriptionsRoutes) addNewSubscription(ctx *gin.Context) {
	var request client_entity.ClientSubscription
	if err := ctx.ShouldBindJSON(&request); err != nil {
		r.l.Error(err, "http - addNewSubscription")
		errorResponse(ctx, http.StatusBadRequest, "invalid request body")

		return
	}

	subscription, err := parser.ParseClientSubscriptionToEntity(request)
	if err != nil {
		r.l.Error(err, "http - addNewSubscription")
		errorResponse(ctx, http.StatusBadRequest, "invalid request body")
		return
	}

	subscriptionAvailability, err := r.CheckSubscriptionAvailability(ctx, subscription.Id)
	if err != nil {
		r.l.Error(err, "http - addSubscription")
		errorResponse(ctx, http.StatusBadRequest, "cannot get all subscriptions")
		return
	}
	if subscriptionAvailability {
		r.l.Error(err, "http - addSubscription")
		errorResponse(ctx, http.StatusBadRequest, "subscription with this id is exist")
		return
	}

	err = r.t.AddNewSubscription(ctx, *subscription)
	if err != nil {
		r.l.Error(err, "http - addNewSubscription")
		errorResponse(ctx, http.StatusInternalServerError, "server error")

		return
	}

	ctx.JSON(http.StatusOK, nil)
}

// @Summary		Edit subscription
// @Tags		usersSubscriptions
// @Description	Editing a user's subscription
// @Accept		json
// @Produce		json
// @Param		subscription body entity.UserSubscription true "subscription info"
// @Success		200
// @Failure		400
// @Failure		500
// @Router		/usersSubscriptions/subscriptions [put]
func (r *usersSubscriptionsRoutes) editSubscription(ctx *gin.Context) {
	var request client_entity.ClientSubscription
	if err := ctx.ShouldBindJSON(&request); err != nil {
		r.l.Error(err, "http - editSubscription")
		errorResponse(ctx, http.StatusBadRequest, "invalid request body")

		return
	}

	subscription, err := parser.ParseClientSubscriptionToEntity(request)
	if err != nil {
		r.l.Error(err, "http - editSubscription")
		errorResponse(ctx, http.StatusBadRequest, "invalid request body")
		return
	}

	subscriptionAvailability, err := r.CheckSubscriptionAvailability(ctx, subscription.Id)
	if err != nil {
		r.l.Error(err, "http - editSubscription")
		errorResponse(ctx, http.StatusBadRequest, "cannot get all subscriptions")
		return
	}
	if !subscriptionAvailability {
		r.l.Error(err, "http - editSubscription")
		errorResponse(ctx, http.StatusBadRequest, "subscription with this id isn't exist")
		return
	}

	err = r.t.EditSubscription(ctx, *subscription)
	if err != nil {
		r.l.Error(err, "http - editSubscription")
		errorResponse(ctx, http.StatusInternalServerError, "server error")

		return
	}

	ctx.JSON(http.StatusOK, nil)
}

type deleteSubscriptionRequest struct {
	SubscriptionId string `json:"subscription_id"`
}

// @Summary		Delete subscription
// @Tags		usersSubscriptions
// @Description	Delete a user's subscription
// @Accept		json
// @Produce		json
// @Param		subscription_id body string true "subscription id"
// @Success		200
// @Failure		400
// @Failure		500
// @Router		/usersSubscriptions/subscriptions [delete]
func (r *usersSubscriptionsRoutes) deleteSubscription(ctx *gin.Context) {
	var request deleteSubscriptionRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		r.l.Error(err, "http - deleteSubscription")
		errorResponse(ctx, http.StatusBadRequest, "invalid request body")

		return
	}

	subscriptionAvailability, err := r.CheckSubscriptionAvailability(ctx, request.SubscriptionId)
	if err != nil {
		r.l.Error(err, "http - deleteSubscription")
		errorResponse(ctx, http.StatusBadRequest, "cannot get all subscriptions")
		return
	}
	if !subscriptionAvailability {
		r.l.Error(err, "http - deleteSubscription")
		errorResponse(ctx, http.StatusBadRequest, "subscription with this id isn't exist")
		return
	}

	err = r.t.DeleteSubscription(ctx, request.SubscriptionId)
	if err != nil {
		r.l.Error(err, "http - deleteSubscription")
		errorResponse(ctx, http.StatusInternalServerError, "server error")

		return
	}

	ctx.JSON(http.StatusOK, nil)
}

type getFilteredSubscriptionsCostRequest struct {
	UserId          string `form:"user_id"`
	ServiceName     string `form:"service_name"`
	FilterStartDate string `form:"filter_start_date"`
	FilterEndDate   string `form:"filter_end_date"`
}

// @Summary		Filtered cost of subscriptions
// @Tags		usersSubscriptions
// @Description	Get the total cost of all subscriptions for a selected period, filtered by user ID and service name
// @Accept		json
// @Produce		json
// @Param		filters query getFilteredSubscriptionsCostRequest true "filters info"
// @Success		200 {int} int
// @Failure		400
// @Failure		500
// @Router		/usersSubscriptions/filteredCost [get]
func (r *usersSubscriptionsRoutes) getFilteredSubscriptionsCost(ctx *gin.Context) {
	var request getFilteredSubscriptionsCostRequest
	if err := ctx.ShouldBindQuery(&request); err != nil {
		r.l.Error(err, "http - getFilteredSubscriptionsCost")
		errorResponse(ctx, http.StatusBadRequest, "invalid request query")

		return
	}

	filterStartDate, err1 := parser.ParseMonthYear(request.FilterStartDate)
	filterEndDate, err2 := parser.ParseMonthYear(request.FilterEndDate)
	if err1 != nil || err2 != nil {
		r.l.Error("invalid date value", "http - getFilteredSubscriptionsCost")
		errorResponse(ctx, http.StatusBadRequest, "invalid date value")

		return
	}

	result, err := r.t.FilteredSubscriptionsCost(ctx, request.UserId, request.ServiceName, filterStartDate, filterEndDate)
	if err != nil {
		r.l.Error(err, "http - getFilteredSubscriptionsCost")
		errorResponse(ctx, http.StatusInternalServerError, "server error")

		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (r *usersSubscriptionsRoutes) CheckSubscriptionAvailability(ctx *gin.Context, subscriptionId string) (bool, error) {
	res, err := r.t.GetAllSubscriptions(ctx)
	if err != nil {
		return false, err
	}
	for _, value := range res {
		if value.Id == subscriptionId {
			return true, nil
		}
	}
	return false, nil
}
