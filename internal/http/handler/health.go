package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/rafdev254/drift-planner-api/internal/http/response"
	"github.com/rafdev254/drift-planner-api/internal/timeutil"
)

type DBPinger interface {
	Ping(ctx context.Context) error
}

type HealthHandler struct {
	db    DBPinger
	clock *timeutil.Clock
}

func NewHealthHandler(db DBPinger, clock *timeutil.Clock) *HealthHandler {
	return &HealthHandler{db: db, clock: clock}
}

type healthResponse struct {
	Status    string `json:"status"`
	Database  string `json:"database"`
	Timezone  string `json:"timezone"`
	Timestamp string `json:"timestamp"`
}

func (h *HealthHandler) Check(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	dbStatus := "ok"
	httpStatus := http.StatusOK
	apiStatus := "ok"

	if err := h.db.Ping(ctx); err != nil {
		dbStatus = "unreachable"
		apiStatus = "degraded"
		httpStatus = http.StatusServiceUnavailable
	}

	response.JSON(w, httpStatus, healthResponse{
		Status:    apiStatus,
		Database:  dbStatus,
		Timezone:  h.clock.Location().String(),
		Timestamp: h.clock.Now().Format(time.RFC3339),
	})
}
