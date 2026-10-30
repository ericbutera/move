// Package extractors prepares typed HTTP inputs for API handlers.
package extractors

import "github.com/labstack/echo/v5"

// Extractor resolves a typed input or rejects the request before the handler runs.
type Extractor[T any] func(*echo.Context) (T, error)

// With adapts a typed request handler to Echo's context-only handler.
func With[T any](extract Extractor[T], handle func(*echo.Context, T) error) echo.HandlerFunc {
	return func(ctx *echo.Context) error {
		input, err := extract(ctx)
		if err != nil {
			return err
		}

		return handle(ctx, input)
	}
}

// With2 adapts a handler with two independently typed inputs, extracting them in order.
func With2[A, B any](first Extractor[A], second Extractor[B], handle func(*echo.Context, A, B) error) echo.HandlerFunc {
	return func(ctx *echo.Context) error {
		left, err := first(ctx)
		if err != nil {
			return err
		}

		right, err := second(ctx)
		if err != nil {
			return err
		}

		return handle(ctx, left, right)
	}
}
