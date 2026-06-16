package event

import (
	"context"
	"fmt"
	"simpleforge/app/event/query"
	"simpleforge/locallib/localendpoint"
	"simpleforge/locallib/localslice"
	"time"

	"github.com/google/uuid"
)

type GetStatEventsQuery interface {
	Execute(ctx context.Context, input query.GetStatEventsInput) (query.GetStatEventsOutput, error)
}

type GetStatEventsRequest struct {
	StatName *string `json:"stat_name"`
	Limit    int     `json:"limit"`
	Offset   int     `json:"offset"`
}

type GetStatEventsResponse struct {
	PlayerId   uuid.UUID              `json:"player_id"`
	StatEvents []GetStatEventResponse `json:"stat_events"`
}

type GetStatEventResponse struct {
	Id        uuid.UUID `json:"id"`
	StatName  string    `json:"stat_name"`
	Value     float64   `json:"value"`
	CreatedAt time.Time `json:"created_at"`
}

func NewGetStatEvents(getStatEventsQuery GetStatEventsQuery) localendpoint.Config {
	handler := func(ctx context.Context, r localendpoint.Request[GetStatEventsRequest]) (GetStatEventsResponse, error) {
		response, err := getStatEventsQuery.Execute(
			ctx,
			query.GetStatEventsInput{
				PlayerId: localendpoint.MustPathVariable[uuid.UUID](r.Params(), localendpoint.PlayerId),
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
			StatEvents: localslice.Map(
				response.StatEvents,
				func(output query.GetStatEventOutput) GetStatEventResponse {
					return GetStatEventOutputToGetStatEventResponse(output)
				},
			),
		}, nil
	}

	return localendpoint.HandlerConfig[GetStatEventsRequest, GetStatEventsResponse]{
		Path: localendpoint.Path(
			fmt.Sprintf("/tenant/{%s}/player/{%s}/stat_events", localendpoint.Tenant, localendpoint.PlayerId),
		),
		Method:  localendpoint.POST,
		Handler: handler,
	}
}

func GetStatEventOutputToGetStatEventResponse(output query.GetStatEventOutput) GetStatEventResponse {
	return GetStatEventResponse{
		Id:        output.Id,
		StatName:  output.StatName,
		Value:     output.Value,
		CreatedAt: output.CreatedAt,
	}
}
