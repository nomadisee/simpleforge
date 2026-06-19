package localendpoint

import "testing"

func TestCodecDefaultSetsJSONWhenUnset(t *testing.T) {
	codec := Codec(NoCodec)
	codec.Default()
	if codec != JSON {
		t.Fatalf("Default() codec = %v, want JSON", codec)
	}
}

func TestCodecDefaultPreservesExplicitCodec(t *testing.T) {
	codec := Codec(JSON)
	codec.Default()
	if codec != JSON {
		t.Fatalf("Default() codec = %v, want JSON", codec)
	}
}

func TestCodecValidateRejectsUnsupportedCodec(t *testing.T) {
	codec := Codec(99)
	if err := codec.Validate(); err == nil {
		t.Fatalf("Validate() error = nil, want unsupported codec error")
	}
}
