// This proof calls the production renderer; it owns no unit template.
package main

import (
	"os"

	"github.com/wcyws/xui/internal/node/install"
)

func main() {
	unit, err := install.RenderXrayUnit(os.Args[1], os.Args[2])
	if err != nil {
		panic(err)
	}
	if _, err := os.Stdout.WriteString(unit.Content); err != nil {
		panic(err)
	}
}
