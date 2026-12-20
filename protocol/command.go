// Package protocol implements the wire format spoken over USB serial.
//
// Control messages are newline delimited JSON objects. The firmware parses
// them with a small purpose built parser (no reflection, no maps) into a
// Command struct so it compiles cleanly under TinyGo and allocates little.
package protocol

// Fields is a bitmask recording which optional fields were present in a
// Command. Effects use it to tell "speed omitted" from "speed: 0".
type Fields uint32

const (
	FID Fields = 1 << iota
	FName
	FSpeed
	FPeriod
	FDensity
	FLevel
	FColor
	FColor2
	FReverse
	FSeconds
	FLoops
	FValue
	FEnabled
	FMs
	FTimeout
	FFallback
	FInterpolate
)

// Command is a parsed control message. Cmd is always present; everything
// else is optional and its presence is recorded in Set.
type Command struct {
	Cmd string
	// ID is the raw JSON token of the "id" field (a number or a quoted
	// string), echoed back verbatim so a client can correlate replies.
	ID string

	Name     string
	Fallback string

	Speed   float64
	Period  float64
	Density float64
	Level   float64
	Seconds float64
	Value   float64

	Loops   int
	Ms      int
	Timeout int

	Enabled     bool
	Reverse     bool
	Interpolate bool

	Color  [3]uint8
	Color2 [3]uint8

	Set Fields
}

// Has reports whether every field in f was present in the message.
func (c *Command) Has(f Fields) bool { return c.Set&f == f }
