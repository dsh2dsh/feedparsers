package xml

import (
	"slices"
)

type FilterOption func(*Parser) bool

func WithNamespacePrefixes(prefixes ...string) FilterOption {
	return func(self *Parser) bool {
		return slices.Contains(prefixes, self.NamespacePrefix())
	}
}

func WithDefaultNamespace() FilterOption {
	return func(self *Parser) bool { return self.Spaces[self.Space] == "" }
}
