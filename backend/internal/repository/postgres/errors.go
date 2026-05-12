package postgres

import (
	"strings"

	"ai-assistant-catalog/backend/internal/domain"
	"github.com/lib/pq"
)

func notFound(msg string) error {
	return domain.NewError(domain.KindNotFound, msg)
}

func mapWriteError(err error, conflictMessage string) error {
	if err == nil {
		return nil
	}
	var pqErr *pq.Error
	if ok := asPQ(err, &pqErr); ok {
		switch pqErr.Code {
		case "23505":
			return domain.Wrap(domain.KindConflict, conflictMessage, err)
		case "23503":
			return domain.Wrap(domain.KindValidation, "referenced record does not exist", err)
		}
	}
	return err
}

func asPQ(err error, target **pq.Error) bool {
	for err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			*target = pqErr
			return true
		}
		unwrapper, ok := err.(interface{ Unwrap() error })
		if !ok {
			break
		}
		err = unwrapper.Unwrap()
	}
	return false
}

func likePattern(value string) string {
	value = strings.TrimSpace(strings.ToLower(value))
	if value == "" {
		return ""
	}
	return "%" + value + "%"
}
