package metric

import (
	"simpleforge/locallib/localerr"
	"testing"

	"github.com/google/uuid"
)

func validAttributeDto() AttributeDto {
	return AttributeDto{
		Name: "ranks",
		Options: []AttributeOptionDto{
			{Name: "diamond", Ordering: 1},
			{Name: "gold", Ordering: 2},
			{Name: "unranked", Ordering: 3, IsDefault: true},
		},
	}
}

func mustAttribute(t *testing.T) Attribute {
	t.Helper()

	attribute, err := NewAttribute(validAttributeDto())
	if err != nil {
		t.Fatalf("NewAttribute() error = %v", err)
	}

	return attribute
}

func TestNewAttribute(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*AttributeDto)
		wantErr bool
	}{
		{
			name: "valid attribute",
		},
		{
			name: "rejects empty attribute name",
			mutate: func(dto *AttributeDto) {
				dto.Name = ""
			},
			wantErr: true,
		},
		{
			name: "rejects whitespace attribute name",
			mutate: func(dto *AttributeDto) {
				dto.Name = "   "
			},
			wantErr: true,
		},
		{
			name: "rejects no options",
			mutate: func(dto *AttributeDto) {
				dto.Options = nil
			},
			wantErr: true,
		},
		{
			name: "rejects duplicate option names",
			mutate: func(dto *AttributeDto) {
				dto.Options[1].Name = dto.Options[0].Name
			},
			wantErr: true,
		},
		{
			name: "rejects duplicate option ordering",
			mutate: func(dto *AttributeDto) {
				dto.Options[1].Ordering = dto.Options[0].Ordering
			},
			wantErr: true,
		},
		{
			name: "rejects no default option",
			mutate: func(dto *AttributeDto) {
				for i := range dto.Options {
					dto.Options[i].IsDefault = false
				}
			},
			wantErr: true,
		},
		{
			name: "rejects multiple default options",
			mutate: func(dto *AttributeDto) {
				dto.Options[0].IsDefault = true
				dto.Options[1].IsDefault = true
			},
			wantErr: true,
		},
		{
			name: "rejects empty option name",
			mutate: func(dto *AttributeDto) {
				dto.Options[0].Name = ""
			},
			wantErr: true,
		},
		{
			name: "rejects whitespace option name",
			mutate: func(dto *AttributeDto) {
				dto.Options[0].Name = "   "
			},
			wantErr: true,
		},
		{
			name: "rejects zero option ordering",
			mutate: func(dto *AttributeDto) {
				dto.Options[0].Ordering = 0
			},
			wantErr: true,
		},
		{
			name: "rejects negative option ordering",
			mutate: func(dto *AttributeDto) {
				dto.Options[0].Ordering = -1
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dto := validAttributeDto()
			if tt.mutate != nil {
				tt.mutate(&dto)
			}

			attribute, err := NewAttribute(dto)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewAttribute() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr && !localerr.Is(err, localerr.KindValidation) {
				t.Fatalf("NewAttribute() error kind = %v, want validation", err)
			}

			if tt.wantErr {
				return
			}

			if attribute.Id().UUID() == uuid.Nil {
				t.Fatal("NewAttribute() generated nil attribute id")
			}

			for _, option := range attribute.Options() {
				if option.Id().UUID() == uuid.Nil {
					t.Fatalf("NewAttribute() generated nil option id for %q", option.Name().String())
				}
			}
		})
	}
}

func TestAttributeOptionsReturnsClone(t *testing.T) {
	attribute := mustAttribute(t)

	options := attribute.Options()
	options = options[:0]

	if got := len(attribute.Options()); got != 3 {
		t.Fatalf("len(attribute.Options()) = %d, want 3", got)
	}
}

func TestAttributeHas(t *testing.T) {
	attribute := mustAttribute(t)
	optionID := attribute.Options()[0].Id()

	if !attribute.Has(optionID) {
		t.Fatal("Attribute.Has() = false, want true for contained option")
	}

	if attribute.Has(AttributeOptionId(uuid.New())) {
		t.Fatal("Attribute.Has() = true, want false for unknown option")
	}
}

func TestAttributeHasByName(t *testing.T) {
	attribute := mustAttribute(t)

	if !attribute.HasByName(attribute.Options()[0].Name()) {
		t.Fatal("Attribute.HasByName() = false, want true for contained option")
	}

	if attribute.HasByName("missing") {
		t.Fatal("Attribute.HasByName() = true, want false for unknown option")
	}
}

func TestAttributeEquals(t *testing.T) {
	left := mustAttribute(t)
	right := ReconstituteAttribute(left.Dto())
	other := mustAttribute(t)

	if !left.Equals(&right) {
		t.Fatal("Attribute.Equals() = false, want true for same id")
	}

	if left.Equals(&other) {
		t.Fatal("Attribute.Equals() = true, want false for different id")
	}

	if left.Equals(nil) {
		t.Fatal("Attribute.Equals(nil) = true, want false")
	}

	var nilAttribute *Attribute
	if nilAttribute.Equals(&left) {
		t.Fatal("nil Attribute.Equals() = true, want false")
	}
}

func TestReconstituteAttribute(t *testing.T) {
	id := uuid.New()
	optionID := uuid.New()

	attribute := ReconstituteAttribute(AttributeDto{
		Id:   id,
		Name: "region",
		Options: []AttributeOptionDto{
			{Id: optionID, Name: "US", Ordering: 1, IsDefault: true},
		},
	})

	if attribute.Id().UUID() != id {
		t.Fatalf("attribute.Id() = %v, want %v", attribute.Id().UUID(), id)
	}

	if attribute.Name().String() != "region" {
		t.Fatalf("attribute.Name() = %q, want region", attribute.Name().String())
	}

	options := attribute.Options()
	if len(options) != 1 {
		t.Fatalf("len(options) = %d, want 1", len(options))
	}

	if options[0].Id().UUID() != optionID {
		t.Fatalf("option.Id() = %v, want %v", options[0].Id().UUID(), optionID)
	}

	if options[0].Name().String() != "US" || options[0].Ordering() != 1 || !options[0].IsDefault() {
		t.Fatalf("option = %+v, want name US, ordering 1, default true", options[0].dto())
	}
}
