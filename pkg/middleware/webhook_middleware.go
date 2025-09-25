package middleware

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"mime"
	"net/http"

	"github.com/bonjertech/bonjer-go-kit/pkg/bgin"
	"github.com/gin-gonic/gin"
)

func (m *Middleware) AuthorizeExternalTiktok() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := bgin.NewContext(c)
		authorization := ctx.Request.Header.Get("Authorization")

		if authorization == "" {
			ctx.ResponseError(http.StatusUnauthorized, nil)
			ctx.Abort()
			return
		} else {
			appKey := m.Options.Config.TiktokApiAppKey
			appSecret := m.Options.Config.TiktokApiAppSecret
			input := appKey

			mediaType, _, _ := mime.ParseMediaType(ctx.GetHeader("Content-Type"))
			if mediaType != "multipart/form-data" {
				body, _ := io.ReadAll(ctx.Request.Body)
				input += string(body)
				ctx.Request.Body = io.NopCloser(bytes.NewReader(body))
			}

			h := hmac.New(sha256.New, []byte(appSecret))
			if _, err := h.Write([]byte(input)); err != nil {
				m.Options.Log.Logrus.Error("failed signature generate sha256", err)
				ctx.ResponseError(http.StatusUnauthorized, nil)
				ctx.Abort()
				return
			}

			sign := hex.EncodeToString(h.Sum(nil))

			if authorization != sign {
				ctx.ResponseError(http.StatusUnauthorized, errors.New("invalid token"))
				ctx.Abort()
				return
			}

			ctx.Next()
		}
	}
}
