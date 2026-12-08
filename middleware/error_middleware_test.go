package middleware

import (
	"encoding/json"
	"gomall/errx"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestErrorHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(ErrorHandler())
	r.GET("/", func(c *gin.Context) {
		c.Error(errx.WithMessage(errx.ErrBadRequest, "非法请求"))
		c.Abort()
	})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))

	var body struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if w.Code != http.StatusBadRequest || body.Code != http.StatusBadRequest || body.Message != "非法请求" {
		t.Fatalf("unexpected response: status=%d, body=%s", w.Code, w.Body.String())
	}
}
