package admin

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestProductMutationsRejectTemplateArraysAndVariantShippingTemplates(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := &ProductHandler{}
	for _, method := range []string{http.MethodPost, http.MethodPut} {
		for _, fields := range []string{
			`"shipping_template_ids":[]`, `"shipping_template_ids":null`, `"shipping_template_ids":[1]`,
			`"variants":[{"shipping_template_id":1}]`, `"variants":[{"shipping_template_ids":[]}]`,
			`"shipping_template_id":1,"variants":[{},{"shipping_template_id":null}]`,
		} {
			t.Run(method+fields, func(t *testing.T) {
				router := gin.New()
				router.POST("/products/1", handler.CreateProduct)
				router.PUT("/products/:id", handler.UpdateProduct)
				recorder := httptest.NewRecorder()
				request := httptest.NewRequestWithContext(t.Context(), method, "/products/1", strings.NewReader(`{"name":"Rim","slug":"rim","status":"active",`+fields+`}`))
				request.Header.Set("Content-Type", "application/json")
				router.ServeHTTP(recorder, request)
				require.Equal(t, http.StatusBadRequest, recorder.Code)
				require.Contains(t, recorder.Body.String(), "set shipping_template_id once on the product")
			})
		}
	}
}
