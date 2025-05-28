package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"notebox/wiki/internal/core/tree"
	"notebox/wiki/internal/wiki"
)

func GetPageByPathHandler(w *wiki.Wiki) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Query("path")
		if path == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "missing path"})
			return
		}

		page, err := w.FindByPath(path)
		if err != nil {
			respondWithError(c, err)
			return
		}

		depth := 0
		if page.Kind == tree.NodeKindSection {
			depth = 1
		}

		c.JSON(http.StatusOK, ToAPIPageWithDepth(page, w.GetUserResolver(), depth))
	}
}
