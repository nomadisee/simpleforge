package player

import (
	"simpleforge/locallib/localerr"
	"testing"

	"github.com/google/uuid"
)

func TestNewPlayerRequiresDisplayName(t *testing.T) {
	tests := []struct {
		name    string
		dto     PlayerDto
		wantErr bool
	}{
		{name: "accepts name", dto: PlayerDto{Name: "Ada"}},
		{name: "rejects blank", dto: PlayerDto{Name: "   "}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			player, err := NewPlayer(tt.dto)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewPlayer() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				if !localerr.Is(err, localerr.KindValidation) {
					t.Fatalf("error kind = %v, want validation", err)
				}
				return
			}
			if player.Name().String() != tt.dto.Name {
				t.Fatalf("Name() = %q, want %q", player.Name().String(), tt.dto.Name)
			}
			if player.Id().UUID() == uuid.Nil {
				t.Fatalf("Id() is nil")
			}
		})
	}
}

func TestPlayerDtoRoundTripPreservesPersistenceShape(t *testing.T) {
	dto := PlayerDto{Id: uuid.New(), Name: "Ada"}
	player := ReconstitutePlayer(dto)
	if got := player.Dto(); got != dto {
		t.Fatalf("round trip dto = %#v, want %#v", got, dto)
	}
}
