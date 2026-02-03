package internal

import (
	"github/officialevsty/readst"
)

const layoutTime = "20060102150405Z07:00"

// reader реализация ридера для dst файлов
type reader struct{}

// Read читает файлы и возвращает []readst.DSTFile
func (r *reader) Read(paths ...string) ([]readst.DSTFile, error) {
	var results []readst.DSTFile = make([]readst.DSTFile, 0, len(paths))
	for _, path := range paths {
		dstFile, err := extractKeyFromDST(path)
		if err != nil {
			return nil, err
		}
		results = append(results, dstFile)
	}
	return results, nil
}
