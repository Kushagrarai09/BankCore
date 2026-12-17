package services

import (
	"context"
	"errors"
	"time"

	"bankcore/internal/models"
	"bankcore/internal/repository"

	"github.com/golang-jwt/jwt/v5"
)

type AuthService struct{ repo *repository.Repository; secret []byte }
func NewAuthService(r *repository.Repository,s string)*AuthService{return &AuthService{r,[]byte(s)}}
func (s *AuthService) Register(ctx context.Context,name,email,password string)(models.Customer,string,error){
	c,err:=s.repo.CreateCustomer(ctx,name,email,password);if err!=nil{return c,"",err};token,err:=s.token(c);return c,token,err
}
func (s *AuthService) Login(ctx context.Context,email,password string)(models.Customer,string,error){
	c,err:=s.repo.Authenticate(ctx,email,password);if err!=nil{return c,"",err};t,err:=s.token(c);return c,t,err
}
func(s *AuthService) token(c models.Customer)(string,error){
	t:=jwt.NewWithClaims(jwt.SigningMethodHS256,jwt.MapClaims{"sub":c.ID,"role":c.Role,"email":c.Email,"exp":time.Now().Add(12*time.Hour).Unix()})
	return t.SignedString(s.secret)
}
func ParseToken(secret string,token string)(jwt.MapClaims,error){
	t,err:=jwt.Parse(token,func(t *jwt.Token)(any,error){if t.Method!=jwt.SigningMethodHS256{return nil,errors.New("unexpected signing method")};return []byte(secret),nil})
	if err!=nil||!t.Valid{return nil,errors.New("invalid token")}
	claims,ok:=t.Claims.(jwt.MapClaims);if !ok{return nil,errors.New("invalid claims")};return claims,nil
}

type BankService struct{repo *repository.Repository}
func NewBankService(r *repository.Repository)*BankService{return &BankService{r}}
func(s *BankService) CreateAccount(ctx context.Context,cid,kind string)(models.Account,error){return s.repo.CreateAccount(ctx,cid,kind)}
func(s *BankService) Accounts(ctx context.Context,cid string,admin bool)([]models.Account,error){return s.repo.Accounts(ctx,cid,admin)}
func(s *BankService) Deposit(ctx context.Context,cid,aid string,amount float64)(models.Account,error){return s.repo.Deposit(ctx,cid,aid,amount)}
func(s *BankService) Transfer(ctx context.Context,cid,from,to,idem string,amount float64,desc string)(models.Transfer,bool,error){return s.repo.Transfer(ctx,cid,from,to,idem,amount,desc)}
func(s *BankService) Transactions(ctx context.Context,cid,aid string,admin bool)([]models.Transfer,error){return s.repo.Transactions(ctx,cid,aid,admin)}
