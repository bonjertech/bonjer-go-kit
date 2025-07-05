package jwt

import (
	"github.com/golang-jwt/jwt"
)

type JWT struct {
	SignKey []byte
}

type UserClaim struct {
	jwt.StandardClaims
	UserID          int64    `json:"user_id"`
	ClientIP        string   `json:"ip"`
	CompanyIds      []int64  `json:"company_ids"`
	PermissionCodes []string `json:"permission_codes"`
	ExpiresAt       int64    `json:"exp"`
}

func NewJWT(signKey []byte) *JWT {
	return &JWT{
		SignKey: signKey,
	}
}

func (pkg *JWT) Create(claims jwt.Claims) (tokenString string, err error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err = token.SignedString(pkg.SignKey)
	return
}

func (pkg *JWT) Parse(token string) (tkn *jwt.Token, err error) {
	tkn, err = jwt.ParseWithClaims(token, &UserClaim{}, pkg.keyFunction)
	return
}
func (pkg *JWT) keyFunction(token *jwt.Token) (any, error) {
	return []byte(pkg.SignKey), nil
}

func (pkg *JWT) Valid(token string) (valid bool, err error) {
	tkn, err := pkg.Parse(token)
	if err != nil {
		return
	}

	valid = tkn.Valid
	return
}
