package client

import "github.com/google/uuid"

type ClientId uuid.UUID

func (cid ClientId) String() string {
	return uuid.UUID(cid).String()
}
