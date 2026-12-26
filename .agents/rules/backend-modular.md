# Rule: Backend Modular Architecture (`server/`)

1. **GoFiber v2 Only**:
   - Always use `github.com/gofiber/fiber/v2`. Never import `fiber/v3`.
   - Handlers **MUST** use `func(c *fiber.Ctx) error`.

2. **Module Layout (`server/modules/<name>/`)**:
   - `model/<name>.model.go`: GORM models and request/response DTOs.
   - `service/<name>.service.go`: Business logic and struct validation.
   - `handler/<name>.handler.go`: HTTP handlers calling services and returning `core/response`.
   - `<name>.router.go`: `Routes(v1 fiber.Router, db *gorm.DB)` and `PublicRoutes(...)`.
   - `<name>.generate.go`: `Migrate(db *gorm.DB) error` registered in `server/config/database.go`.

3. **Keep It Lightweight**:
   - Do not add external infrastructure dependencies (no Redis, Postgres, RabbitMQ, or Python sidecars) to the core binary. Everything needed to run Lifetime must work out of the box in a single binary + SQLite.
