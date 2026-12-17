package handlers

import (
	"net/http"
	"strings"

	"bankcore/internal/services"
	"github.com/gin-gonic/gin"
)
type AuthHandler struct{s *services.AuthService}
func RegisterAuthRoutes(api *gin.RouterGroup,s *services.AuthService){h:=&AuthHandler{s};api.POST("/auth/register",h.register);api.POST("/auth/login",h.login)}
func(h *AuthHandler)register(c *gin.Context){
	var in struct{Name string `json:"full_name" binding:"required"`;Email string `json:"email" binding:"required,email"`;Password string `json:"password" binding:"required,min=10"`}
	if c.ShouldBindJSON(&in)!=nil{c.JSON(http.StatusBadRequest,gin.H{"error":"full_name, valid email and password (min 10 chars) are required"});return}
	in.Email=strings.ToLower(strings.TrimSpace(in.Email))
	customer,token,err:=h.s.Register(c,in.Name,in.Email,in.Password);if err!=nil{c.JSON(http.StatusConflict,gin.H{"error":"could not create account; email may already be registered"});return}
	c.JSON(http.StatusCreated,gin.H{"customer":customer,"token":token})
}
func(h *AuthHandler)login(c *gin.Context){
	var in struct{Email string `json:"email" binding:"required,email"`;Password string `json:"password" binding:"required"`}
	if c.ShouldBindJSON(&in)!=nil{c.JSON(http.StatusBadRequest,gin.H{"error":"valid email and password are required"});return}
	customer,token,err:=h.s.Login(c,in.Email,in.Password);if err!=nil{c.JSON(http.StatusUnauthorized,gin.H{"error":"invalid email or password"});return}
	c.JSON(http.StatusOK,gin.H{"customer":customer,"token":token})
}
