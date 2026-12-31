package matching

import (
	"net/http"

	"github.com/topamiz/topamiz/backend/internal/platform/httpx"
)

var ErrNotFound = httpx.NewError(http.StatusNotFound, "match_not_found", "Moslik topilmadi")
