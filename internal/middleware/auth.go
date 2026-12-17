package middleware

import (
	"net/http"
	"strings"

	"bankcore/internal/services"
	"github.com/gin-gonic/gin"
)
func Auth(secret string)gin.HandlerFunc{return func(c *gin.Context){
	h:=c.GetHeader("Authorization");parts:=strings.SplitN(h," ",2)
	if len(parts)!=2||parts[0]!="Bearer"{c.AbortWithStatusJSON(http.StatusUnauthorized,gin.H{"error":"Bearer token required"});return}
	claims,err:=services.ParseToken(secret,parts[1]);if err!=nil{c.AbortWithStatusJSON(http.StatusUnauthorized,gin.H{"error":"invalid or expired token"});return}
	c.Set("customer_id",claims["sub"]);c.Set("role",claims["role"]);c.Next()
}}
func AdminOnly()gin.HandlerFunc{return func(c *gin.Context){if c.GetString("role")!="admin"{c.AbortWithStatusJSON(http.StatusForbidden,gin.H{"error":"admin access required"});return};c.Next()}}
