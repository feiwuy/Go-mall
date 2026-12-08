package response

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestResponses(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		name   string
		write  func(*gin.Context)
		status int
		data   string
	}{
		{"success", func(c *gin.Context) {
			Success(c, http.StatusCreated, "ok", struct {
				ID int `json:"id"`
			}{ID: 1})
		}, http.StatusCreated, `{"id":1}`},
		{"message", func(c *gin.Context) { Message(c, http.StatusOK, "ok") }, http.StatusOK, "null"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			tc.write(c)
			var got Response[json.RawMessage]
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if w.Code != tc.status || got.Code != tc.status || got.Message != "ok" || string(got.Data) != tc.data {
				t.Fatalf("unexpected response: status=%d body=%s", w.Code, w.Body.String())
			}
		})
	}
}
