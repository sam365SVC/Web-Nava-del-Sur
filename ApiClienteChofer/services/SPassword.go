package services

import (
	"crypto/rand"
	"crypto/subtle"
	"fmt"

	"golang.org/x/crypto/argon2"
)

const (
	timer    = 1
	memory  = 64 * 1024
	threads = 4
	keyLen  = 32
	saltLen = 16
)

type PasswordService struct{}

func NewPasswordService() *PasswordService {
	return &PasswordService{}
}

func (s *PasswordService) HashPassword(password string) ([]byte, []byte, string, error) {
	salt := make([]byte, saltLen)
	if _,err:=rand.Read(salt);err!=nil{
		return nil,nil,"",fmt.Errorf("error generando salt: %w",err)
	}
	hash:=argon2.IDKey([]byte(password),salt,timer,memory,threads,keyLen)
	return hash,salt,"argon2id",nil
}
func (s *PasswordService) verifyPassword(algoritmo,password string,Hash,Salt[]byte)bool{
	switch algoritmo {
		case "argon2id":
			verify:=s.verifyPasswordArgon2id(password,Hash,Salt)
			return verify
		default:
			return false
	}
}

func (s *PasswordService)verifyPasswordArgon2id(password string,Hash,Salt[]byte)bool{
	newHash:=argon2.IDKey([]byte(password),Salt,timer,memory,threads,keyLen)

	return subtle.ConstantTimeCompare(newHash,Hash)==1
}