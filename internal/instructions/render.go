package instructions

import (
	"fmt"
	"strings"
)

const blockEndTag = "</block>"

func Render(blocks []Block) string {
	var builder strings.Builder

	for _, block := range blocks {
		fmt.Fprintf(&builder, "<block file=%q>", block.Path)
		builder.WriteString("\n")
		builder.WriteString(block.Content)
		builder.WriteString("\n")
		builder.WriteString(blockEndTag)
		builder.WriteString("\n")
	}

	return builder.String()
}
