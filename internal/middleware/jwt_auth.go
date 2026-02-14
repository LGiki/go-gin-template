package middleware

import (
	"strings"
	"time"

	ginjwt "github.com/appleboy/gin-jwt/v3"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/lgiki/go-gin-template/internal/model"
	"github.com/lgiki/go-gin-template/internal/service"
	"gorm.io/gorm"
)

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func payloadFunc() func(data any) jwt.MapClaims {
	return func(data any) jwt.MapClaims {
		if v, ok := data.(*model.User); ok {
			return jwt.MapClaims{
				"username": v.Username,
				"id":       v.ID,
			}
		}
		return jwt.MapClaims{}
	}
}

func identityHandler() func(c *gin.Context) any {
	return func(c *gin.Context) any {
		claims := ginjwt.ExtractClaims(c)
		username, _ := claims["username"].(string)
		var userID uint
		if val, ok := claims["id"].(float64); ok {
			userID = uint(val)
		}
		return &model.User{
			Username: username,
			Model: gorm.Model{
				ID: userID,
			},
		}
	}
}

func authenticator(
	userService service.UserService,
	loginLogService service.LoginLogService,
) func(c *gin.Context) (any, error) {
	return func(c *gin.Context) (any, error) {
		var loginRequest LoginRequest
		var userID uint
		var loginFailedReason string
		clientIP := c.ClientIP()
		userAgent := c.Request.UserAgent()

		defer func() {
			_ = loginLogService.CreateLoginLog(&userID, clientIP, userAgent, &loginFailedReason)
		}()

		if err := c.ShouldBind(&loginRequest); err != nil {
			loginFailedReason = ginjwt.ErrMissingLoginValues.Error()
			return nil, ginjwt.ErrMissingLoginValues
		}

		loginRequest.Username = strings.TrimSpace(loginRequest.Username)
		if loginRequest.Username == "" || loginRequest.Password == "" {
			loginFailedReason = ginjwt.ErrMissingLoginValues.Error()
			return nil, ginjwt.ErrMissingLoginValues
		}

		user, err := userService.Login(c, loginRequest.Username, loginRequest.Password)
		if user != nil {
			userID = user.ID
		}
		if err != nil {
			loginFailedReason = err.Error()
			return nil, err
		}

		return user, nil
	}
}

func unauthorized() func(c *gin.Context, code int, message string) {
	return func(c *gin.Context, code int, message string) {
		c.JSON(code, gin.H{
			"code": code,
			"msg":  message,
		})
	}
}

func InitJWTAuthMiddleware(
	privateKeyFilePath string,
	publicKeyFilePath string,
	userService service.UserService,
	loginLogService service.LoginLogService,
) (*ginjwt.GinJWTMiddleware, error) {
	return ginjwt.New(&ginjwt.GinJWTMiddleware{
		Realm:            "go-gin-template",
		SigningAlgorithm: "RS256",
		PrivKeyFile:      privateKeyFilePath,
		PubKeyFile:       publicKeyFilePath,
		Timeout:          time.Hour * 24 * 14,
		PayloadFunc:      payloadFunc(),
		IdentityHandler:  identityHandler(),
		Authenticator:    authenticator(userService, loginLogService),
		Unauthorized:     unauthorized(),
		TokenHeadName:    "Bearer",
		TimeFunc:         time.Now,
	})
}
