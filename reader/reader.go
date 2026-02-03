package reader

import (
	"github/officialevsty/readst"
	"github/officialevsty/readst/internal"
)

// NewDSTReader возвращает реализацию DSTReader
// если sync = true то создает синхронный обработчик, если false то конкурентный
func NewDSTReader(sync bool) readst.DSTReader {
	return internal.New(sync)
}
