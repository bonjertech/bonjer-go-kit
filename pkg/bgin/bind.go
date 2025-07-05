package bgin

import (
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

	var uni *ut.UniversalTranslator
	var trans ut.Translator

	switch acceptLanguage {
	case "en":
		localeTranslatorEN := en.New()
		uni = ut.New(localeTranslatorEN, localeTranslatorEN)
		trans, _ = uni.GetTranslator("en")
		en_translations.RegisterDefaultTranslations(validate, trans)

	case "id":
		localeTranslatorID := id.New()
		uni = ut.New(localeTranslatorID, localeTranslatorID)
		trans, _ = uni.GetTranslator("id")
		id_translations.RegisterDefaultTranslations(validate, trans)

	default:
		localeTranslatorEN := en.New()
		uni = ut.New(localeTranslatorEN, localeTranslatorEN)
		trans, _ = uni.GetTranslator("en")
		en_translations.RegisterDefaultTranslations(validate, trans)
	}

	err = pkg.ShouldBindJSON(&obj)
	if err != nil {
		pkg.ResponseError(http.StatusBadRequest, err)
		return
	}

	var errorResponse []ErrorResponse
	err = validate.Struct(obj)
	if err != nil {
		errs := err.(validator.ValidationErrors)
		for _, e := range errs {
			errorResponse = append(errorResponse, ErrorResponse{
				Field:   e.Field(),
				Message: strings.ReplaceAll(e.Translate(trans), "_", " "),
			})
		}
		pkg.ResponseErrors(http.StatusBadRequest, errorResponse)
		return
	}

	return
}
