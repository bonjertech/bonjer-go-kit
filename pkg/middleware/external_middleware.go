package middleware

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/bonjertech/bonjer-go-kit/pkg/bgin"
	"github.com/gin-gonic/gin"
)

func (m *Middleware) AuthorizeExternal() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := bgin.NewContext(c)
		authorization := ctx.Request.Header.Get("Authorization")

		if authorization == "" {
			ctx.ResponseError(http.StatusUnauthorized, nil)
			ctx.Abort()
			return
		} else {
			match, err := regexp.MatchString("^Basic .+", authorization)
			if err != nil || !match {
				ctx.ResponseError(http.StatusUnauthorized, nil)
				ctx.Abort()
				return
			}

			tokenString := strings.Split(authorization, " ")
			token := tokenString[1]

			externalClientId := m.Options.Config.ExternalClientId
			externalClientSecret := m.Options.Config.ExternalClientSecret

			data := fmt.Sprintf("%s:%s", externalClientId, externalClientSecret)
			encoded := base64.StdEncoding.EncodeToString([]byte(data))

			if token != encoded {
				ctx.ResponseError(http.StatusUnauthorized, errors.New("invalid token"))
				ctx.Abort()
				return
			}

			ctx.Next()
		}
	}
}
