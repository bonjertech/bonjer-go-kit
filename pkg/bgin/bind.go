package bgin

import (
	"errors"
	"net/http"
	"reflect"
	"strings"

	"github.com/go-playground/locales/en"
	"github.com/go-playground/locales/id"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	en_translations "github.com/go-playground/validator/v10/translations/en"
	id_translations "github.com/go-playground/validator/v10/translations/id"
)

func (pkg *Context) Bind(obj any) (err error) {
	acceptLanguage := pkg.Request.Header.Get("Language")

	validate := validator.New()

	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	var trans ut.Translator

	switch acceptLanguage {
	case "en":
		localeTranslatorEN := en.New()
		uni := ut.New(localeTranslatorEN, localeTranslatorEN)
		trans, found := uni.GetTranslator("en")
		if !found {
			err = errors.New("en translator not found")
			pkg.ResponseError(http.StatusInternalServerError, err)
			return
		}
		if err = en_translations.RegisterDefaultTranslations(validate, trans); err != nil {
			pkg.ResponseError(http.StatusInternalServerError, err)
			return
		}

	case "id":
		localeTranslatorID := id.New()
		uni := ut.New(localeTranslatorID, localeTranslatorID)
		trans, found := uni.GetTranslator("id")
		if !found {
			err = errors.New("id translator not found")
			pkg.ResponseError(http.StatusInternalServerError, err)
			return
		}
		if err = id_translations.RegisterDefaultTranslations(validate, trans); err != nil {
			pkg.ResponseError(http.StatusInternalServerError, err)
			return
		}

	default:
		localeTranslatorEN := en.New()
		uni := ut.New(localeTranslatorEN, localeTranslatorEN)
		trans, found := uni.GetTranslator("en")
		if !found {
			err = errors.New("en translator not found")
			pkg.ResponseError(http.StatusInternalServerError, err)
			return
		}
		if err = en_translations.RegisterDefaultTranslations(validate, trans); err != nil {
			pkg.ResponseError(http.StatusInternalServerError, err)
			return
		}
	}

	if err = pkg.ShouldBindJSON(obj); err != nil {
		pkg.ResponseError(http.StatusBadRequest, err)
		return
	}

	err = validate.Struct(obj)
	if err != nil {
		errs, ok := err.(validator.ValidationErrors)
		if !ok {
			pkg.ResponseError(http.StatusBadRequest, err)
			return
		}

		var errorResponse []ErrorResponse
		for _, e := range errs {
			errorResponse = append(errorResponse, ErrorResponse{
				Field:   e.Field(),
				Message: strings.ReplaceAll(e.Translate(trans), "_", " "),
			})
		}
		pkg.ResponseErrors(http.StatusBadRequest, errorResponse)
		return
	}

	return nil
}
