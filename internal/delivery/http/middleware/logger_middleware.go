package middleware

import (
	"log/slog"
	"runtime/debug"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/habibdefunc/golang-clean-architecture/internal/model"
)

// NewRequestIDContextMiddleware propagates X-Request-Id from Fiber into context.Context
// so downstream controllers, use cases, gateways, and GORM logs automatically include request_id.
func NewRequestIDContextMiddleware() fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		reqID := ctx.GetRespHeader(fiber.HeaderXRequestID)
		if reqID != "" {
			ctx.SetUserContext(model.WithRequestID(ctx.UserContext(), reqID))
		}
		return ctx.Next()
	}
}

// NewLoggerMiddleware logs every HTTP request with accurate final status code, latency, IP, and user agent.
// Invokes Fiber's ErrorHandler before logging so 4xx/5xx status codes are recorded accurately.
func NewLoggerMiddleware(log *slog.Logger) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		start := time.Now()
		err := ctx.Next()

		if err != nil {
			if handleErr := ctx.App().ErrorHandler(ctx, err); handleErr != nil {
				_ = ctx.SendStatus(fiber.StatusInternalServerError)
			}
		}

		status := ctx.Response().StatusCode()
		attrs := []any{
			slog.String("method", ctx.Method()),
			slog.String("path", ctx.Path()),
			slog.Int("status", status),
			slog.Duration("latency", time.Since(start)),
			slog.String("ip", ctx.IP()),
			slog.String("user_agent", ctx.Get(fiber.HeaderUserAgent)),
		}
		if err != nil {
			attrs = append(attrs, slog.Any("error", err))
		}

		switch {
		case status >= fiber.StatusInternalServerError:
			log.ErrorContext(ctx.UserContext(), "http request", attrs...)
		case status >= fiber.StatusBadRequest:
			log.WarnContext(ctx.UserContext(), "http request", attrs...)
		default:
			log.InfoContext(ctx.UserContext(), "http request", attrs...)
		}

		return nil
	}
}

// NewRecoverMiddleware catches panics and logs the panic value along with its stack trace.
func NewRecoverMiddleware(log *slog.Logger) fiber.Handler {
	return recover.New(recover.Config{
		EnableStackTrace: true,
		StackTraceHandler: func(ctx *fiber.Ctx, e any) {
			log.ErrorContext(ctx.UserContext(), "panic recovered",
				slog.Any("panic", e),
				slog.String("method", ctx.Method()),
				slog.String("path", ctx.Path()),
				slog.String("stack", string(debug.Stack())),
			)
		},
	})
}
