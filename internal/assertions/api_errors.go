package assertions

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

// AssertAPIError проверяет стандартную структуру ошибки API
func AssertAPIError(t *testing.T, body string, expectedError string, expectedMessagePart string) {
	actualError := gjson.Get(body, "error").String()
	actualMessage := gjson.Get(body, "message").String()

	require.Equal(t, expectedError, actualError,
		"Некорректное значение поля 'error': ожидалось '%s', фактически получено '%s'",
		expectedError, actualError)

	require.Contains(t, actualMessage, expectedMessagePart,
		"Некорректное значение поля 'message': ожидалось '%s', фактически получено '%s'",
		expectedMessagePart, actualMessage)
}
