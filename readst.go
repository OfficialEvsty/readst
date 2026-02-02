package readst

// DSTReader интерфейс для чтения заголовков .dst файлов
// получения из них ключевых идентификаторов и времени создания
type DSTReader interface {
	ReadMany(...string) ([]string, error)
}
