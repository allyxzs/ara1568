
package main

import (
	"fmt"
	"strings"
)

func ChartSVG() string {
	data := Demo()
	h := 90 + len(data.Items)*52
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 920 %d" role="img" aria-label="ARA 1568 demo scores">`, h)
	fmt.Fprintf(&b, `<rect width="920" height="%d" rx="24" fill="#0b0f17"/>`, h)
	b.WriteString(`<text x="36" y="44" fill="#f2f5f9" font-size="26" font-weight="bold">ARA 1568 · Academic Integrity Guide — demo scores</text>`)
	for i, it := range data.Items {
		y := 76 + i*52
		bw := int(520 * it.Score / 100)
		name := it.Name
		if len(name) > 34 {
			name = name[:34]
		}
		name = strings.NewReplacer("&", "&amp;", "<", "&lt;").Replace(name)
		fmt.Fprintf(&b, `<text x="36" y="%d" fill="#e6edf5" font-size="16">%s</text>`, y+20, name)
		fmt.Fprintf(&b, `<rect x="330" y="%d" width="520" height="24" rx="12" fill="#232b3a"/>`, y)
		fmt.Fprintf(&b, `<rect x="330" y="%d" width="%d" height="24" rx="12" fill="#d6c48f"/>`, y, bw)
		fmt.Fprintf(&b, `<text x="862" y="%d" fill="#d6c48f" font-size="16" font-weight="bold">%g</text>`, y+19, it.Score)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
