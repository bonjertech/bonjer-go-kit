package middleware

import (
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/bonjertech/bonjer-gokit/pkg/bgin"
	"github.com/bonjertech/bonjer-gokit/pkg/jwt"
	"github.com/gin-gonic/gin"
)

func (m *Middleware) Authorize(permissions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := bgin.NewContext(c)
		authorization := ctx.Request.Header.Get("Authorization")

		if authorization == "" {
			ctx.ResponseError(http.StatusUnauthorized, nil)
			c.Abort()
			return
		} else {
			match, err := regexp.MatchString("^Bearer .+", authorization)
			if err != nil || !match {
				ctx.ResponseError(http.StatusUnauthorized, nil)
				c.Abort()
				return
			}

			jwtt := jwt.NewJWT([]byte(m.Options.Config.JwtSecret))

			tokenString := strings.Split(authorization, " ")
			token, err := jwtt.Parse(tokenString[1])
			if err != nil {
				m.Options.Log.Logrus.Debug(err)
				ctx.ResponseError(http.StatusUnauthorized, errors.New("invalid token"))
				c.Abort()
				return
			}

			claims, isValid := token.Claims.(*jwt.UserClaim)
			if !isValid {
				m.Options.Log.Logrus.Debug(err)
				ctx.ResponseError(http.StatusUnauthorized, errors.New("invalid token"))
				c.Abort()
				return
			}

			cacheKey := fmt.Sprintf("auth:user_id=%d", claims.UserID)
			savedToken, _ := m.Options.Cache.RedisClient.Get(ctx, cacheKey).Result()
			if savedToken != tokenString[1] {
				m.Options.Log.Logrus.Debug(err)
				ctx.ResponseError(http.StatusUnauthorized, errors.New("invalid token"))
				c.Abort()
				return
			}

			if claims.ExpiresAt <= time.Now().Unix() {
				m.Options.Log.Logrus.Debug(err)
				ctx.ResponseError(http.StatusUnauthorized, errors.New("expired token"))
				c.Abort()
				return
			}

			isAllowedPermission := false
			if len(permissions) > 0 {
				for _, permission := range permissions {
					for _, userPermission := range claims.PermissionCodes {
						if permission == userPermission {
							isAllowedPermission = true
						}
					}
				}
			} else {
				isAllowedPermission = true
			}

			if !isAllowedPermission {
				m.Options.Log.Logrus.Debug(err)
				ctx.ResponseError(http.StatusForbidden, errors.New("forbidden"))
				c.Abort()
				return
			}

			c.Set("user", claims)
			c.Set("user_id", claims.UserID)
			c.Set("company_ids", claims.CompanyIds)
			c.Set("permission_codes", claims.PermissionCodes)
			c.Next()
		}
	}
}
