package metric

import (
	"context"
	"fmt"
	"simpleforge/app/metric/cmd"
	"simpleforge/locallib/localendpoint"

	"github.com/google/uuid"
)

type UpsertStatCommand interface {
	Execute(ctx context.Context, input cmd.UpsertStatInput) (cmd.UpsertStatOutput, error)
}

type PostStatRequest struct {
	Name                 string   `json:"name"`
	Min                  *float64 `json:"min"`
	Max                  *float64 `json:"max"`
	InvalidEventBehavior string   `json:"invalid_event_behavior"`
}

type PostStatResponse struct {
	Id   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Min  float64   `json:"min"`
	Max  float64   `json:"max"`
}

func NewPostStat(upsertStatCommand UpsertStatCommand) localendpoint.Config {
	handler := func(ctx context.Context, r localendpoint.Request[PostStatRequest]) (PostStatResponse, error) {
		response, err := upsertStatCommand.Execute(
			ctx,
			cmd.UpsertStatInput{
				Name:                 r.Body.Name,
				Min:                  r.Body.Min,
				Max:                  r.Body.Max,
				InvalidEventBehavior: r.Body.InvalidEventBehavior,
			},
		)
		if err != nil {
			return PostStatResponse{}, err
		}

		return PostStatResponse{
			Id:   response.Id,
			Name: response.Name,
			Min:  response.Min,
			Max:  response.Max,
		}, nil
	}

	return localendpoint.HandlerConfig[PostStatRequest, PostStatResponse]{
		Path:    localendpoint.Path(fmt.Sprintf("/tenant/{%s}/stat", localendpoint.Tenant)),
		Method:  localendpoint.POST,
		Handler: handler,
	}
}
