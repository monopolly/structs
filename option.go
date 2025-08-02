package structs

import "strings"

func parseOptions(v string) (res map[string]any) {
	v = strings.TrimSpace(v)
	res = make(map[string]any)
	for _, x := range strings.Fields(v) {
		p := strings.Split(x, "=")
		switch len(p) {
		case 0:
			continue
		case 1:
			res[p[0]] = true
		case 2:
			res[p[0]] = p[1]
		}
	}

	return
}
