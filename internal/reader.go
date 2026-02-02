package internal

import (
	"fmt"
	"os"
	"strings"
)

func stringsGo(filepath string) ([]string, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, err
	}

	var result []string
	inString := false
	var current strings.Builder

	for _, b := range data {
		c := rune(b)
		if c >= 32 && c <= 126 {
			current.WriteRune(c)
			inString = true
		} else if inString && current.Len() >= 4 {
			result = append(result, current.String())
			current.Reset()
			inString = false
		} else {
			current.Reset()
			inString = false
		}
	}
	return result, nil
}

func main() {
	lines, _ := stringsGo("/home/daniil/Downloads/Client 3 Linux/Client 3 Linux/abn_0008.dst")

	// Ищем adm_hash блок
	for i, line := range lines {
		if strings.Contains(line, "adm_hash") && i+2 < len(lines) {
			fmt.Printf("Key ID: %s\n", strings.TrimSpace(lines[i+2])) // 10E9000D
			break
		}
	}
}
