package handlers

import (
	"net/http"
	"strings"

	"bankcore/internal/services"
	"bankcore/internal/repository"
	"github.com/gin-gonic/gin"
)
type BankHandler struct{s *services.BankService}
func RegisterBankRoutes(api *gin.RouterGroup,s *services.BankService,auth,admin gin.HandlerFunc){
	h:=&BankHandler{s};g:=api.Group("");g.Use(auth)
	g.POST("/accounts",h.createAccount);g.GET("/accounts",h.accounts);g.POST("/accounts/:id/deposit",h.deposit)
	g.POST("/transfers",h.transfer);g.GET("/accounts/:id/transactions",h.transactions)
	api.GET("/admin/accounts",auth,admin,h.adminAccounts)
}
func id(c *gin.Context)string{return c.GetString("customer_id")}
func(h *BankHandler)createAccount(c *gin.Context){var in struct{Type string `json:"account_type" binding:"required"`};if c.ShouldBindJSON(&in)!=nil||(in.Type!="savings"&&in.Type!="current"){c.JSON(400,gin.H{"error":"account_type must be savings or current"});return};a,e:=h.s.CreateAccount(c,id(c),in.Type);if e!=nil{c.JSON(500,gin.H{"error":"could not create account"});return};c.JSON(201,a)}
func(h *BankHandler)accounts(c *gin.Context){a,e:=h.s.Accounts(c,id(c),false);if e!=nil{c.JSON(500,gin.H{"error":"could not fetch accounts"});return};c.JSON(200,gin.H{"accounts":a})}
func(h *BankHandler)adminAccounts(c *gin.Context){a,e:=h.s.Accounts(c,id(c),true);if e!=nil{c.JSON(500,gin.H{"error":"could not fetch accounts"});return};c.JSON(200,gin.H{"accounts":a})}
func(h *BankHandler)deposit(c *gin.Context){var in struct{Amount float64 `json:"amount" binding:"required,gt=0"`};if c.ShouldBindJSON(&in)!=nil{c.JSON(400,gin.H{"error":"positive amount is required"});return};a,e:=h.s.Deposit(c,id(c),c.Param("id"),in.Amount);if e==repository.ErrNotFound{c.JSON(404,gin.H{"error":"account not found"});return};if e!=nil{c.JSON(400,gin.H{"error":e.Error()});return};c.JSON(200,a)}
func(h *BankHandler)transfer(c *gin.Context){
	var in struct{From string `json:"from_account" binding:"required"`;To string `json:"to_account" binding:"required"`;Amount float64 `json:"amount" binding:"required,gt=0"`;Description string `json:"description"`}
	if c.ShouldBindJSON(&in)!=nil{c.JSON(400,gin.H{"error":"from_account, to_account and positive amount are required"});return}
	key:=strings.TrimSpace(c.GetHeader("Idempotency-Key"));if key==""{c.JSON(400,gin.H{"error":"Idempotency-Key header is required"});return}
	t,replayed,e:=h.s.Transfer(c,id(c),in.From,in.To,key,in.Amount,in.Description)
	switch e{case repository.ErrNotFound:c.JSON(404,gin.H{"error":"account not found"});return;case repository.ErrForbidden:c.JSON(403,gin.H{"error":"you do not own the source account"});return;case repository.ErrInsufficient:c.JSON(409,gin.H{"error":"insufficient funds"});return}
	if e!=nil{c.JSON(400,gin.H{"error":e.Error()});return}
	c.JSON(201,gin.H{"transfer":t,"idempotent_replay":replayed})
}
func(h *BankHandler)transactions(c *gin.Context){t,e:=h.s.Transactions(c,id(c),c.Param("id"),false);if e==repository.ErrForbidden{c.JSON(403,gin.H{"error":"access denied"});return};if e!=nil{c.JSON(404,gin.H{"error":"account not found"});return};c.JSON(200,gin.H{"transactions":t})}
