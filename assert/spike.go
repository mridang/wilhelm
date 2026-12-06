package assert

// Tone is a string-valued option.
type Tone string

const (
	ToneOn  Tone = "enabled"
	ToneAuto Tone = "auto"
)

// Scanner reads a value.
type Scanner interface {
	Read() string
	Close() error
}

// Anchor is a named type that other types can embed.
type Anchor struct {
	Name string `json:"name"`
}

// Label returns the label of a.
func (a *Anchor) Label() string {
	return ""
}

// Gadget is a sized thing.
type Gadget struct {
	Mass any
}

// Find finds key.
func Find(key any) (string, bool, error) {
	return "", false, nil
}

// Forge builds a gadget.
func Forge() *Gadget {
	return &Gadget{}
}

// Crate holds one value.
type Crate[T any] struct {
	V T
}

// Choose returns a zero value of T.
func Choose[T any](v T) T {
	var zero T
	return zero
}
