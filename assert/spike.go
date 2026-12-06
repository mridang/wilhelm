package assert

// Tone is a string-valued option.
type Tone string

const (
	ToneOn  Tone = "on"
	ToneOff Tone = "off"
)

// Scanner reads a value.
type Scanner interface {
	Read() string
}

// Anchor is a named type.
type Anchor struct {
	Name string
}

// Label returns the label of a.
func (a Anchor) Label() string {
	return ""
}

// Gadget is a sized thing.
type Gadget struct {
	Size int
}

// Tally reports how many names were given.
func Tally(name string, n int) string {
	return ""
}

// Find finds key.
func Find(key string) (string, bool) {
	return "", false
}

// Describe names the gadget.
func (g Gadget) Describe() string {
	return ""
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
