package internal

import (
	"fmt"
	"github/officialevsty/readst"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// stringsGo го реализация bash strings для чтения dst файла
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

// extractKeyFromDST читает dst файл и отдает readst.DSTFile
func extractKeyFromDST(fp string) (readst.DSTFile, error) {
	lines, err := stringsGo(fp)
	if err != nil {
		return readst.DSTFile{}, err
	}
	var masterID, netID, created, expires string
	for i, line := range lines {
		if strings.Contains(line, "adm_hash") && i+5 < len(lines) {
			masterID = lines[i+2]
			netID = lines[i+3]
			created = lines[i+4]
			expires = lines[i+5]
			break
		}
	}

	if masterID == "" || netID == "" || created == "" || expires == "" {
		return readst.DSTFile{},
			readst.DSTError(readst.ErrDSTFileInvalid,
				fmt.Sprintf(
					"masterID: %s, netID: %s, created: %s, expires: %s",
					masterID,
					netID,
					created,
					expires,
				),
			)
	}
	createdTime, err := time.Parse(layoutTime, created)
	if err != nil {
		return readst.DSTFile{}, err
	}
	expiresTime, err := time.Parse(layoutTime, expires)
	if err != nil {
		return readst.DSTFile{}, err
	}
	return readst.DSTFile{
		Path: fp,
		Name: filepath.Base(fp),
		Key: readst.DSTKey{
			MasterID:  masterID,
			NetworkID: netID,
			ExpiresAt: expiresTime,
			CreatedAt: createdTime,
		},
	}, nil
}
