// =============================================================================
// Package: handlers
// File: health.go
// =============================================================================
//
// PURPOSE:
// This file contains health check endpoints. Health checks are essential for:
// 1. Kubernetes liveness probes (is the app alive?)
// 2. Kubernetes readiness probes (is the app ready to receive traffic?)
// 3. Load balancer health checks
// 4. Monitoring systems
//
// WHY IS THIS IMPORTANT?
// - Kubernetes uses these to decide if a pod should restart
// - Load balancers use these to route traffic only to healthy instances
// - Monitoring systems alert when health checks fail
// - Zero-downtime deployments depend on proper health checks
//
// EXPRESS.JS EQUIVALENT:
//   app.get('/health', (req, res) => {
//     res.json({ status: 'ok' });
//   });
//
//   app.get('/ready', async (req, res) => {
//     const dbOk = await checkDatabase();
//     const redisOk = await checkRedis();
//     if (dbOk && redisOk) {
//       res.json({ status: 'ready' });
//     } else {
//       res.status(503).json({ status: 'not ready' });
//     }
//   });
//
// =============================================================================

package handlers

import (
	"github.com/gofiber/fiber/v2"

	"github.com/devopsee/api/internal/repository/postgres"
	"github.com/devopsee/api/internal/repository/redis"
)

// =============================================================================
// HEALTH HANDLER STRUCT
// =============================================================================
// We use a struct to hold dependencies that health checks need
// (database and Redis connections).
//
// This is DEPENDENCY INJECTION - a key pattern in professional Go code.
// Instead of using global variables, we pass dependencies explicitly.
//
// EXPRESS.JS EQUIVALENT:
//   class HealthController {
//     constructor(db, redis) {
//       this.db = db;
//       this.redis = redis;
//     }
//   }
// =============================================================================

// HealthHandler handles health check endpoints
type HealthHandler struct {
	db    *postgres.DB
	redis *redis.Client
}

// NewHealthHandler creates a new HealthHandler with database dependencies
func NewHealthHandler(db *postgres.DB, redis *redis.Client) *HealthHandler {
	return &HealthHandler{
		db:    db,
		redis: redis,
	}
}

// =============================================================================
// HEALTH CHECK RESPONSES
// =============================================================================
// Define response structures for consistency
// =============================================================================

// HealthResponse represents the health check response
type HealthResponse struct {
	Status  string                 `json:"status"`            // "ok" or "error"
	Version string                 `json:"version,omitempty"` // API version
	Checks  map[string]interface{} `json:"checks,omitempty"`  // Individual service checks
}

// =============================================================================
// LIVENESS PROBE - /health
// =============================================================================
// Liveness checks answer: "Is the application process running?"
// If this fails, Kubernetes will RESTART the pod.
//
// Keep this SIMPLE and FAST - don't check external dependencies here.
// =============================================================================

// Health handles the liveness probe endpoint
// @Summary      Liveness probe
// @Description  Returns OK if the application is running
// @Tags         Health
// @Produce      json
// @Success      200  {object}  HealthResponse
// @Router       /health [get]
func (h *HealthHandler) Health(c *fiber.Ctx) error {
	// This should always succeed if the process is running
	// Don't add database checks here!
	return c.JSON(HealthResponse{
		Status:  "ok",
		Version: "1.0.0", // TODO: Use build-time version
	})
}

// =============================================================================
// READINESS PROBE - /ready
// =============================================================================
// Readiness checks answer: "Can this instance handle requests?"
// If this fails, Kubernetes will STOP sending traffic to this pod.
//
// Check all dependencies here (database, Redis, etc.)
// =============================================================================

// Ready handles the readiness probe endpoint
// @Summary      Readiness probe
// @Description  Returns OK if the application is ready to handle requests
// @Tags         Health
// @Produce      json
// @Success      200  {object}  HealthResponse
// @Failure      503  {object}  HealthResponse
// @Router       /ready [get]
func (h *HealthHandler) Ready(c *fiber.Ctx) error {
	checks := make(map[string]interface{})
	isReady := true

	// Check PostgreSQL connection
	if h.db != nil {
		dbHealth := h.db.Health(c.Context())
		checks["database"] = dbHealth
		if dbHealth["status"] != "up" {
			isReady = false
		}
	} else {
		checks["database"] = map[string]string{"status": "not configured"}
	}

	// Check Redis connection
	if h.redis != nil {
		redisHealth := h.redis.Health(c.Context())
		checks["redis"] = redisHealth
		if redisHealth["status"] != "up" {
			isReady = false
		}
	} else {
		checks["redis"] = map[string]string{"status": "not configured"}
	}

	response := HealthResponse{
		Version: "1.0.0",
		Checks:  checks,
	}

	if isReady {
		response.Status = "ok"
		return c.JSON(response)
	}

	// Return 503 Service Unavailable if not ready
	response.Status = "not ready"
	return c.Status(fiber.StatusServiceUnavailable).JSON(response)
}

// =============================================================================
// REGISTER ROUTES
// =============================================================================
// This function registers all health check routes.
// Called from main.go during application setup.
//
// EXPRESS.JS EQUIVALENT:
//   const healthRouter = express.Router();
//   healthRouter.get('/health', healthController.health);
//   healthRouter.get('/ready', healthController.ready);
//   app.use(healthRouter);
// =============================================================================

// RegisterRoutes registers health check routes
func (h *HealthHandler) RegisterRoutes(app *fiber.App) {
	// Health check endpoints are NOT under /api/v1
	// They should be at the root level for easy access
	app.Get("/health", h.Health)
	app.Get("/ready", h.Ready)
}
