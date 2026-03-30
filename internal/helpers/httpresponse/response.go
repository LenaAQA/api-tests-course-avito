package httpresponse

import (
	"io"
	"log"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// Handle проверяет HTTP-статус ответа, читает тело и корректно закрывает resp.Body.
func Handle(t *testing.T, resp *http.Response, expectedStatusCode int) string {
	defer func() {
		if err := resp.Body.Close(); err != nil {
			log.Printf("Не удалось закрыть тело HTTP-ответа: %v", err)
		}
	}()

	require.Equal(t, expectedStatusCode, resp.StatusCode,
		"HTTP status code должен быть %d, фактически получен %d", expectedStatusCode, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return string(body)
}
