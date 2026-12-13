package options

import (
	"io"

	"golang.org/x/net/html/charset"
)

// Config configures how feeds are parsed
type Config struct {
	// Skip any element or extension, which the parser doesn't know. So instead of
	// parse it into [ext.Extensions] map, the parser skips it.
	SkipUnknownElements bool

	// CharsetReader, if non-nil, defines a function to generate
	// charset-conversion readers, converting from the provided non-UTF-8 charset
	// into UTF-8. If CharsetReader is nil or returns an error, parsing stops with
	// an error. One of the CharsetReader's result values must be non-nil.
	CharsetReader func(charset string, input io.Reader) (io.Reader, error)

	// Setting StrictChars to true disables filtering of invalid UTF-8 or XML
	// characters. Parser will work faster, but XML decoder will return an error
	// if it detects such character.
	StrictChars bool
}

type Option func(opts *Config)

// Apply applies every option from array of opts and returns self ref.
func (self *Config) Apply(opts ...Option) *Config {
	for _, fn := range opts {
		fn(self)
	}

	if self.CharsetReader == nil {
		self.CharsetReader = charset.NewReaderLabel
	}
	return self
}

// From copies all given options.
func From(v Config) Option {
	return func(opts *Config) { *opts = v }
}

// WithSkipUnknownElements configures the parser to skip any element or
// extension, which the parser doesn't know. So instead of parse it into
// [ext.Extensions] map, the parser skips it.
func WithSkipUnknownElements(v bool) Option {
	return func(opts *Config) { opts.SkipUnknownElements = v }
}

// WithCharsetReader configures the XML parser to use given fn to generate
// charset-conversion reader. See [Config.CharsetReader] for details.
func WithCharsetReader(
	fn func(charset string, input io.Reader) (io.Reader, error),
) Option {
	return func(opts *Config) { opts.CharsetReader = fn }
}

// WithStrictChars configures parser don't skip invalid UTF-8 or XML characters.
// See [Config.StrictChars] for details.
func WithStrictChars(v bool) Option {
	return func(opts *Config) { opts.StrictChars = v }
}
