// Command layout runs the layout analyzer.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"fifa-dataset/internal/layout"
)

func main() {
	singlechecker.Main(layout.Analyzer)
}
