package response_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/viardex/viardex-go-libs/response"
)

func TestSuccess_Echo(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := response.Success(c, http.StatusCreated, "Created successfully", 12345)
	require.NoError(t, err)

	assert.Equal(t, http.StatusCreated, rec.Code)

	var body response.ApiResponse[int]
	err = json.Unmarshal(rec.Body.Bytes(), &body)
	require.NoError(t, err)

	assert.True(t, body.Success)
	assert.Equal(t, 12345, body.Data)
}

func TestSuccess_EmptySliceIncluded(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := response.Success(c, http.StatusOK, "Empty", []string{})
	require.NoError(t, err)

	assert.Equal(t, http.StatusOK, rec.Code)

	var raw map[string]any
	err = json.Unmarshal(rec.Body.Bytes(), &raw)
	require.NoError(t, err)

	data, exists := raw["data"]
	assert.True(t, exists, "expected empty slice data key to be serialized")
	assert.Equal(t, []any{}, data)
}

func TestError_Echo(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid token")
	require.NoError(t, err)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)

	var body response.ApiErrorResponse
	err = json.Unmarshal(rec.Body.Bytes(), &body)
	require.NoError(t, err)

	assert.False(t, body.Success)
	assert.Equal(t, "UNAUTHORIZED", body.Error.Code)
}
