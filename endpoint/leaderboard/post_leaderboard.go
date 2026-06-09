package metric

import (
	"context"
	"fmt"
	"simpleforge/app/metric/cmd"
	"simpleforge/locallib/localendpoint"

	"github.com/google/uuid"
)

type CreateStatCommand interface {
	Execute(ctx context.Context, input cmd.CreateStatInput) (cmd.CreateStatOutput, error)
}

type PostStatRequest struct {
	Name string   `json:"name"`
	Min  *float64 `json:"min"`
	Max  *float64 `json:"max"`
}

type PostStatResponse struct {
	Id   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Min  float64   `json:"min"`
	Max  float64   `json:"max"`
}

func NewPostStat(createStatCommand CreateStatCommand) localendpoint.Config {
	handler := func(ctx context.Context, r localendpoint.Request[PostStatRequest]) (PostStatResponse, error) {
		response, err := createStatCommand.Execute(
			ctx,
			cmd.CreateStatInput{
				Name: r.Body.Name,
				Min:  r.Body.Min,
				Max:  r.Body.Max,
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
