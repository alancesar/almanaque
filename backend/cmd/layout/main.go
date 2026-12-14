// Command layout runs the layout analyzer.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"almanaque/internal/layout"
)

func main() {
	singlechecker.Main(layout.Analyzer)
}
