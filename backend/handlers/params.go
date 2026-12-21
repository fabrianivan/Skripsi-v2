package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// paramID reads the numeric :id path parameter. GORM treats a non-numeric
// string passed to First/Delete as a raw SQL condition, so anything that is
// not a plain positive number is rejected here.
func paramID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": true, "error_msg": "ID tidak valid"})
		return 0, false
	}
	return uint(id), true
}
