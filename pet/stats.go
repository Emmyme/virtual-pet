package pet

import "fmt"

func RenderProgressBar(value, max int) string {
	barLength := 20
	filled := int((value * barLength) / max)
	empty := barLength - filled

	bar := ""
	for i := 0; i < filled; i++ {
		bar += "█"
	}
	for i := 0; i < empty; i++ {
		bar += "░"
	}

	return fmt.Sprintf("[%s] %d/%d", bar, value, max)
}
