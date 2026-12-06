package surface

// Mode is a string-valued option.
type Mode string

const (
	ModeOff Mode = "off"
	ModeAuto Mode = "auto"
)

// ModeOn is the on option.
var ModeOn Mode = "enabled"

// Sizer reports a size.
type Namer interface {
	Name() string
}

type Marker interface{}

type Sizer interface {
	Marker
	Size() int
	sealed()
}

// Base is a named value with a label method.
type Base struct {
	Name string
}

// Label returns the label of b.
func (b Base) Label() string {
	return b.Name
}

// Item is a plain record.
type Item struct {
	Title string
	ID    int64 `json:"id"`
}

// Tag is a keyed record.
// Extra adds a second name.
type Extra struct {
	Name int
}

type Tag struct {
	Key string
	Base
	Extra
	Tags []string
}

// Tally reports how many names were given and any error.
func Tally(name string, n int) (out string, err error) {
	return name, nil
}

// Lookup finds key.
func Lookup(key string) (string, bool, error) {
	return key, true, nil
}

// Reset clears the item.
func (i *Item) Reset() {
	i.ID = 0
}

// Make builds an item.
func Make() *Item {
	return &Item{}
}

// Box holds one value.
type Box[T any, U any] struct {
	V T
}

// Pick returns v.
func Pick[T any](v T) T {
	return v
}

// helper is unexported.
func helper() int {
	return 1
}

// Drain reads from c.
func Drain(c <-chan int) int {
	return 0
}

// Feed returns a channel of values.
func Feed(n int) <-chan int {
	return make(chan int)
}

// Level is an alias of Mode.
type Level Mode

// Tier orders the tiers.
type Tier int

const (
	TierB Tier = iota
	TierA
	TierC
)

// Limit is the default limit for every caller.
var Limit int64 = 10

// Hello returns a greeting.
var Hello = func(who []string) (string, error) {
	return "hi", nil
}
