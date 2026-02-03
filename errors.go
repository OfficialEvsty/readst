package readst

import (
	"errors"
	"fmt"
)

const errMsgFormat = "%w: %s"

func dstError(err error, context string) error {
	return fmt.Errorf(errMsgFormat, err, errMsgFormat)
}

var (
	ErrDSTFileInvalid = errors.New("некорректный DST файл")
)

// DSTError обертка над ошибками пакета readst
func DSTError(err error, context string) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, ErrDSTFileInvalid):
		return dstError(err, context)
	default:
		return err
	}
}
