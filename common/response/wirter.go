package response

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// HTMLContentType represents the content type for html.
const HTMLContentType = "text/html; charset=utf-8"

// OkHTML writes v into w with 200 OK.
func OkHTML(w http.ResponseWriter, v string) {
	WriteHTML(w, http.StatusOK, v)
}

// WriteHTML writes v as HTML string into w with code.
func WriteHTML(w http.ResponseWriter, code int, v string) {
	if err := doWriteHTML(w, code, v); err != nil {
		logx.Error(err)
	}
}

func doWriteHTML(w http.ResponseWriter, code int, v string) error {

	w.Header().Set(httpx.ContentType, HTMLContentType)
	w.WriteHeader(code)

	bs := []byte(v)
	if n, err := w.Write(bs); err != nil {
		// http.ErrHandlerTimeout has been handled by http.TimeoutHandler,
		// so it's ignored here.
		if errors.Is(err, http.ErrHandlerTimeout) {
			return fmt.Errorf("write response failed, error: %w", err)
		}
	} else if n < len(bs) {
		return fmt.Errorf("actual bytes: %d, written bytes: %d", len(bs), n)
	}

	return nil
}
