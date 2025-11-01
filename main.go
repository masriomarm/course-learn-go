package main

type formatter interface {
	format() (formatted string)
}

// Don't Touch below this line

func sendMessage(format formatter) string {
	return format.format() // Adjusted to call Format without an argument
}

type plainText struct {
	message string
}
type bold struct {
	message string
}
type code struct {
	message string
}

func (p plainText) format() (formatted string) {
	return p.message
}
func (b bold) format() (formatted string) {
	ret := b.message
	ret = "**" + ret + "**"
	return ret
}
func (c code) format() (formatted string) {
	ret := c.message
	ret = "`" + ret + "`"
	return ret
}
