package services

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTCustomClaims struct {
	Id  int    `json:"id"`
	Rol string `json:"rol"`
	jwt.RegisteredClaims
}
type JwtService struct{
	secretKey	[]byte
	issuer		string
	expireHours	int
}
func NewJWTService(secret string,issuer string,expireHours int)*JwtService{
	if secret=="" {
		panic("CRITICAL: JWT_SECRET no esta configurado en las variables de entorno")
	}
	return &JwtService{
		secretKey: []byte(secret),
		issuer: issuer,
		expireHours: expireHours,
	}
}
func (j *JwtService) GenerateToken(userID int,role string)(string,error){
	expitationTime:=time.Now().Add(time.Duration(j.expireHours)*time.Hour)

	claims:=&JWTCustomClaims{
		Id: userID,
		Rol: role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expitationTime),
			IssuedAt: jwt.NewNumericDate(time.Now()),
			Issuer: j.issuer,
		},
	}
	token:=jwt.NewWithClaims(jwt.SigningMethodHS256,claims)

	tokeStr,err:=token.SignedString(j.secretKey)
	if err!=nil {

		return "",fmt.Errorf("error firmando el token")
	}
	return tokeStr,nil
}