// Tool module for ZSB-C02: Go interface satisfaction fact matrix.
//
// This module is intentionally separate from the xui production module
// (github.com/wcyws/xui). It is an analysis tool that loads the xui
// source tree as data via golang.org/x/tools/go/packages and never
// becomes part of the production build graph.
module zcode_docs/tools/ZSB-C02

go 1.25.0

require golang.org/x/tools v0.36.0

require (
	golang.org/x/mod v0.27.0 // indirect
	golang.org/x/sync v0.16.0 // indirect
)
