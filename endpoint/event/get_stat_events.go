package event

import (
	"context"
	"fmt"
	"simpleforge/app/event/query"
	"simpleforge/locallib/lendpoint"
	"simpleforge/locallib/lpresenter"
	"simpleforge/locallib/lslice"

	"github.com/google/uuid"
)

type GetStatEventsQuery interface {
	Execute(ctx context.Context, input query.GetStatEventsInput) (query.GetStatEventsOutput, error)
}

type GetStatEventsRequest struct {
	StatName *string `json:"stat_name" example:"points"`
	Limit    int     `json:"limit" example:"25"`
	Offset   int     `json:"offset" example:"0"`
}

type GetStatEventsResponse struct {
	PlayerId   uuid.UUID              `json:"player_id" example:"018f3f7e-3c8e-7a4a-9d34-2b7f06e8c9aa"`
	StatEvents []GetStatEventResponse `json:"stat_events"`
}

type GetStatEventResponse struct {
	Id        uuid.UUID `json:"id" example:"018f3f7e-3c8e-7a4a-9d34-2b7f06e8c9aa"`
	StatName  string    `json:"stat_name" example:"points"`
	Value     float64   `json:"value" example:"25"`
	CreatedAt string    `json:"created_at" example:"2026-01-01T00:00:00Z"`
}

func NewGetStatEvents(getStatEventsQuery GetStatEventsQuery) lendpoint.Config {
	handler := func(ctx context.Context, r lendpoint.Request[GetStatEventsRequest]) (GetStatEventsResponse, error) {
		response, err := getStatEventsQuery.Execute(
			ctx,
			query.GetStatEventsInput{
				PlayerId: lendpoint.MustPathVariable[uuid.UUID](r.Params(), lendpoint.PlayerId),
				StatName: r.Body.StatName,
				Limit:    r.Body.Limit,
				Offset:   r.Body.Offset,
			},
		)
		if err != nil {
			return GetStatEventsResponse{}, err
		}

		return GetStatEventsResponse{
			PlayerId: response.PlayerId,
			StatEvents: lslice.Map(
				response.StatEvents,
				func(output query.GetStatEventOutput) GetStatEventResponse {
					return GetStatEventOutputToGetStatEventResponse(output)
				},
			),
		}, nil
	}

	return lendpoint.HandlerConfig[GetStatEventsRequest, GetStatEventsResponse]{
		Path: lendpoint.Path(
			fmt.Sprintf("/tenant/{%s}/player/{%s}/stat_events", lendpoint.Tenant, lendpoint.PlayerId),
		),
		Method:  lendpoint.POST,
		Handler: handler,
	}
}

func GetStatEventOutputToGetStatEventResponse(output query.GetStatEventOutput) GetStatEventResponse {
	return GetStatEventResponse{
		Id:        output.Id,
		StatName:  output.StatName,
		Value:     output.Value,
		CreatedAt: lpresenter.TimeToStr(output.CreatedAt),
	}
}
