package httpx

import (
	"encoding/json"
	"io"
	"strconv"

	"github.com/gin-gonic/gin"
)

func BindJSON[T any](c *gin.Context, dst *T) bool {
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&dst); err != nil || dst == nil {
		Error(c, 400, "Invalid JSON request body")
		return false
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		Error(c, 400, "Request body must contain one JSON object")
		return false
	}
	return true
}

func PositiveID(c *gin.Context) (int64, bool) {
	return PositivePathID(c, "id")
}

func PositivePathID(c *gin.Context, name string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil || id <= 0 {
		Error(c, 400, "Invalid resource ID")
		return 0, false
	}
	return id, true
}
