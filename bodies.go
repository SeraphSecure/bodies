package bodies

import (
	"context"

	"github.com/go-playground/mold/v4"
	"github.com/go-playground/mold/v4/modifiers"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
)

var gTransformer = modifiers.New()
var gValidator = validator.New()

// Parses the body of the request into an instance of T, runs any "mod" transformations on it
// followed by "validate" validators.
func ParseModValidate[T any](c fiber.Ctx) (T, error) {
	var ret T
	if err := c.Bind().Body(&ret); err != nil {
		return ret, err
	}
	if err := gTransformer.Struct(c.Context(), &ret); err != nil {
		return ret, err
	}
	if err := gValidator.Struct(&ret); err != nil {
		return ret, err
	}
	return ret, nil
}

// Parses the body of the request into an instance of T and runs any "mod" transformations on it.
// This does NOT run any validations on it; see ParseModValidate[T] for that.
func ParseMod[T any](c fiber.Ctx) (T, error) {
	var ret T
	if err := c.Bind().Body(&ret); err != nil {
		return ret, err
	}
	if err := gTransformer.Struct(c.Context(), &ret); err != nil {
		return ret, err
	}
	return ret, nil
}

// Parses the body of the request into an instance of T and runs any "validate" validators on it.
// This does NOT run any transformations on it; see ParseModValidate[T] for that.
func ParseValidate[T any](c fiber.Ctx) (T, error) {
	var ret T
	if err := c.Bind().Body(&ret); err != nil {
		return ret, err
	}
	if err := gValidator.Struct(&ret); err != nil {
		return ret, err
	}
	return ret, nil
}

// Parses the body of the request into an instance of T. Does not perform any transformations or
// validations. See also ParseValidate[T] and ParseModValidate[T].
func Parse[T any](c fiber.Ctx) (T, error) {
	var ret T
	err := c.Bind().Body(&ret)
	return ret, err
}

// Binds the body of the request into an existing out value, runs any "mod" transformations on it
// followed by "validate" validators.
func BindModValidate(c fiber.Ctx, out any) error {
	if err := c.Bind().Body(out); err != nil {
		return err
	}
	if err := gTransformer.Struct(c.Context(), out); err != nil {
		return err
	}
	if err := gValidator.Struct(out); err != nil {
		return err
	}
	return nil
}

// Binds the body of the request into an existing out value and runs any "mod" transformations on it.
// This does NOT run any validations on it; see BindModValidate[T] for that.
func BindMod(c fiber.Ctx, out any) error {
	if err := c.Bind().Body(out); err != nil {
		return err
	}
	if err := gTransformer.Struct(c.Context(), out); err != nil {
		return err
	}
	return nil
}

// Binds the body of the request into an existing out value and runs any "validate" validators on it.
// This does NOT run any transformations on it; see BindModValidate[T] for that.
func BindValidate(c fiber.Ctx, out any) error {
	if err := c.Bind().Body(out); err != nil {
		return err
	}
	if err := gValidator.Struct(out); err != nil {
		return err
	}
	return nil
}

// Runs any "mod" transformations on the given struct, followed by any "validate" validators. To
// combine this with body parsing as well, see ParseModValidate[T] or BindModValidate[T].
func ModValidate(ctx context.Context, v any) error {
	if err := gTransformer.Struct(ctx, v); err != nil {
		return err
	}
	if err := gValidator.Struct(v); err != nil {
		return err
	}
	return nil
}

// Runs any "mod" transformations on the given struct. To combine this with body parsing, see
// ParseMod[T].
func Mod(ctx context.Context, v any) error {
	return gTransformer.Struct(ctx, v)
}

// Runs any "validate" validators on the given struct. To combine this with body parsing, see
// ParseValidate[T].
func Validate(v any) error {
	return gValidator.Struct(v)
}

func GetTransformer() *mold.Transformer {
	return gTransformer
}

func GetValidator() *validator.Validate {
	return gValidator
}
