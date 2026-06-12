package player

import (
	"simpleforge/domain/event"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localerr"
	"testing"

	"github.com/google/uuid"
)

func mustPlayerAttribute(t *testing.T) metric.Attribute {
	t.Helper()

	attribute, err := metric.NewAttribute(metric.AttributeDto{
		Name: "class",
		Options: []metric.AttributeOptionDto{
			{Name: "warrior", Ordering: 1, IsDefault: true},
			{Name: "mage", Ordering: 2},
		},
	})
	if err != nil {
		t.Fatalf("metric.NewAttribute() error = %v", err)
	}

	return attribute
}

func mustPlayerStat(t *testing.T) metric.Stat {
	t.Helper()

	min := 0.0
	max := 100.0
	stat, err := metric.NewStat(metric.NewStatDto{Name: "damage", MinValue: &min, MaxValue: &max})
	if err != nil {
		t.Fatalf("metric.NewStat() error = %v", err)
	}

	return stat
}

func TestNewPlayer(t *testing.T) {
	tests := []struct {
		name    string
		dto     PlayerDto
		wantErr bool
	}{
		{name: "valid player", dto: PlayerDto{Name: "gandalf"}},
		{name: "rejects empty name", dto: PlayerDto{Name: ""}, wantErr: true},
		{name: "rejects whitespace name", dto: PlayerDto{Name: "   "}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			player, err := NewPlayer(tt.dto)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewPlayer() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr && !localerr.Is(err, localerr.KindValidation) {
				t.Fatalf("NewPlayer() error kind = %v, want validation", err)
			}

			if tt.wantErr {
				return
			}

			if player.Id().UUID() == uuid.Nil {
				t.Fatal("NewPlayer() generated nil id")
			}

			if player.Name().String() != tt.dto.Name {
				t.Fatalf("player.Name() = %q, want %q", player.Name().String(), tt.dto.Name)
			}
		})
	}
}

func TestReconstitutePlayer(t *testing.T) {
	id := uuid.New()

	player := ReconstitutePlayer(PlayerDto{Id: id, Name: "gandalf"})

	if player.Id().UUID() != id {
		t.Fatalf("player.Id() = %v, want %v", player.Id().UUID(), id)
	}

	if player.Name().String() != "gandalf" {
		t.Fatalf("player.Name() = %q, want gandalf", player.Name().String())
	}
}

func TestNewAttributeValue(t *testing.T) {
	playerId := uuid.New()
	attribute := mustPlayerAttribute(t)
	validOption := attribute.Options()[0]
	otherAttribute := mustPlayerAttribute(t)
	otherOption := otherAttribute.Options()[0]

	tests := []struct {
		name    string
		dto     NewAttributeValueDto
		wantErr bool
	}{
		{
			name: "valid attribute value",
			dto: NewAttributeValueDto{
				PlayerId:  playerId,
				Attribute: attribute,
				Option:    validOption,
			},
		},
		{
			name: "rejects option from another attribute",
			dto: NewAttributeValueDto{
				PlayerId:  playerId,
				Attribute: attribute,
				Option:    otherOption,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attributeValue, err := NewAttributeValue(tt.dto)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewAttributeValue() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr && !localerr.Is(err, localerr.KindValidation) {
				t.Fatalf("NewAttributeValue() error kind = %v, want validation", err)
			}

			if tt.wantErr {
				return
			}

			if attributeValue.PlayerId().UUID() != tt.dto.PlayerId {
				t.Fatalf("PlayerId() = %v, want %v", attributeValue.PlayerId().UUID(), tt.dto.PlayerId)
			}

			attribute := attributeValue.Attribute()
			if attribute.Id() != attribute.Id() {
				t.Fatalf("Attribute().Id() = %v, want %v", attribute.Id(), attribute.Id())
			}

			if attributeValue.Option().Id() != validOption.Id() {
				t.Fatalf("Option().Id() = %v, want %v", attributeValue.Option().Id(), validOption.Id())
			}
		})
	}
}

func TestReconstituteAttributeValue(t *testing.T) {
	playerId := uuid.New()
	attribute := mustPlayerAttribute(t)
	option := attribute.Options()[0]

	attributeValue := ReconstituteAttributeValue(AttributeValueDto{
		PlayerId:  playerId,
		Attribute: attribute.Dto(),
		Option:    option.Dto(),
	})

	if attributeValue.PlayerId().UUID() != playerId {
		t.Fatalf("PlayerId() = %v, want %v", attributeValue.PlayerId().UUID(), playerId)
	}

	attribute = attributeValue.Attribute()
	if attribute.Id() != attribute.Id() {
		t.Fatalf("Attribute().Id() = %v, want %v", attribute.Id(), attribute.Id())
	}

	if attributeValue.Option().Id() != option.Id() {
		t.Fatalf("Option().Id() = %v, want %v", attributeValue.Option().Id(), option.Id())
	}
}

func TestNewStatEvent(t *testing.T) {
	playerId := uuid.New()
	stat := mustPlayerStat(t)

	tests := []struct {
		name    string
		dto     event.NewStatEventDto
		wantErr bool
	}{
		{name: "valid min value", dto: event.NewStatEventDto{PlayerId: playerId, Stat: stat, Value: 0}},
		{name: "valid max value", dto: event.NewStatEventDto{PlayerId: playerId, Stat: stat, Value: 100}},
		{name: "rejects value below min", dto: event.NewStatEventDto{PlayerId: playerId, Stat: stat, Value: -1}, wantErr: true},
		{name: "rejects value above max", dto: event.NewStatEventDto{PlayerId: playerId, Stat: stat, Value: 101}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			statEvent, err := event.NewStatEvent(tt.dto)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewStatEvent() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr && !localerr.Is(err, localerr.KindValidation) {
				t.Fatalf("NewStatEvent() error kind = %v, want validation", err)
			}

			if tt.wantErr {
				return
			}

			if statEvent.Id().UUID() == uuid.Nil {
				t.Fatal("NewStatEvent() generated nil id")
			}

			if statEvent.PlayerId().UUID() != tt.dto.PlayerId {
				t.Fatalf("PlayerId() = %v, want %v", statEvent.PlayerId().UUID(), tt.dto.PlayerId)
			}

			if statEvent.Stat().Id() != stat.Id() {
				t.Fatalf("Stat().Id() = %v, want %v", statEvent.Stat().Id(), stat.Id())
			}

			if statEvent.Value() != generic.Number(tt.dto.Value) {
				t.Fatalf("Value() = %v, want %v", statEvent.Value(), tt.dto.Value)
			}
		})
	}
}

func TestReconstituteStatEvent(t *testing.T) {
	id := uuid.New()
	playerId := uuid.New()
	stat := mustPlayerStat(t)

	statEvent := event.ReconstituteStatEvent(event.StatEventDto{Id: id, PlayerId: playerId, Stat: stat.Dto(), Value: 42})

	if statEvent.Id().UUID() != id {
		t.Fatalf("Id() = %v, want %v", statEvent.Id().UUID(), id)
	}

	if statEvent.PlayerId().UUID() != playerId {
		t.Fatalf("PlayerId() = %v, want %v", statEvent.PlayerId().UUID(), playerId)
	}

	if statEvent.Stat().Id() != stat.Id() {
		t.Fatalf("Stat().Id() = %v, want %v", statEvent.Stat().Id(), stat.Id())
	}

	if statEvent.Value() != 42 {
		t.Fatalf("Value() = %v, want 42", statEvent.Value())
	}
}
