package internal

import "github/officialevsty/readst"

// New если sync = true то создает синхронный обработчик, если false то конкурентный
func New(sync bool) readst.DSTReader {
	if !sync {
		return &asyncReader{}
	}
	return &reader{}
}
