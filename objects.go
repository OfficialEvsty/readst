package readst

import "time"

// DSTKey представляет структуре DST заголовочного файла: идентификаторы ключа и время создания и истечения
type DSTKey struct {
	// GroupID
	// 0001 Main основная сеть
	// 0002 Windows/Linux клиенты
	// 0003 Coordinator 3
	// 0004 Mobile телефоны/планшеты
	GroupID string
	// MasterID id координатора
	MasterID  string
	NetworkID string
	ExpiresAt time.Time
	CreatedAt time.Time
}

// DSTFile представляет структуру DST файла: расположение, имя, заголовок
type DSTFile struct {
	Key  DSTKey
	Path string
	Name string
}
