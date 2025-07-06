package bgin

import (
	"net/http"
	"reflect"
	"strings"

	"github.com/go-playground/locales/en"
	"github.com/go-playground/locales/id"
	ut "github.com/go-playground/universal-translator"
	validator "github.com/go-playground/validator/v10"
	en_translations "github.com/go-playground/validator/v10/translations/en"
	id_translations "github.com/go-playground/validator/v10/translations/id"
)

func (pkg *Context) Bind(obj any) error {
	// Get language from header
	acceptLanguage := pkg.Headers.Language

	// Initialize validator
	validate := validator.New()

	// Configure JSON tag names
	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	// Setup translator based on language
	var trans ut.Translator
	switch acceptLanguage {
	case "id":
		locale := id.New()
		uni := ut.New(locale, locale)
		trans, _ = uni.GetTranslator("id")
		if err := id_translations.RegisterDefaultTranslations(validate, trans); err != nil {
			pkg.ResponseError(http.StatusInternalServerError, err)
			return err
		}
	default:
		locale := en.New()
		uni := ut.New(locale, locale)
		trans, _ = uni.GetTranslator("en")
		if err := en_translations.RegisterDefaultTranslations(validate, trans); err != nil {
			pkg.ResponseError(http.StatusInternalServerError, err)
			return err
		}
	}

	// Bind JSON data
	if err := pkg.Context.ShouldBindJSON(obj); err != nil {
		pkg.ResponseError(http.StatusBadRequest, err)
		return err
	}

	// Validate struct
	if err := validate.Struct(obj); err != nil {
		errs, ok := err.(validator.ValidationErrors)
		if !ok {
			pkg.ResponseError(http.StatusBadRequest, err)
			return err
		}

		errorResponses := make([]ErrorResponse, 0, len(errs))
		for _, e := range errs {
			errorResponses = append(errorResponses, ErrorResponse{
				Field:   e.Field(),
				Message: strings.ReplaceAll(e.Translate(trans), "_", " "),
			})
		}
		pkg.ResponseErrors(http.StatusBadRequest, errorResponses)
		return err
	}

	return nil
}
