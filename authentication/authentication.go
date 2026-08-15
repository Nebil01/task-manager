package authentication

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"task-manager/initializers"
	"time"

	"task-manager/models"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt"
	"golang.org/x/crypto/bcrypt"
)

func Signup(c *gin.Context) {
	var body struct {
		FullName string `json:"full_name" binding:"required,min=5"`
		Username string `json:"username" binding:"required,min=3"`
		Password string `json:"password" binding:"required,min=8"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		// try to extract field validation errors
		if errs, ok := err.(validator.ValidationErrors); ok {
			out := make(map[string]string)
			for _, e := range errs {
				fieldName := strings.ToLower(e.Field())
				out[fieldName] = fmt.Sprintf("validation failed on '%s' tag", e.Tag())
			}
			c.JSON(http.StatusBadRequest, gin.H{"errors": out})
			return
		}

		// fallback: return raw error message
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// hash the password
	hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), 10)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "failed to hash the password",
		})
		return
	}

	// create the user
	user := models.Users{FullName: body.FullName, Username: body.Username, Password: string(hash)}
	result := initializers.DB.Create(&user)
	if result.Error != nil {
		message := result.Error.Error()
		if strings.Contains(strings.ToLower(message), "duplicate") || strings.Contains(strings.ToLower(message), "unique") {
			message = "Username already exists"
		}
		c.JSON(http.StatusBadRequest, gin.H{
			"error": message,
		})
		return
	}

	secret := strings.TrimSpace(os.Getenv("SECRET"))
	if secret == "" {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "server misconfiguration: missing SECRET",
		})
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":      user.ID,
		"username": user.Username,
		"exp":      time.Now().Add(time.Hour * 24).Unix(),
	})

	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to create token",
		})
		return
	}

	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("Authorization", tokenString, 3600*24, "/", "", false, true)

	c.JSON(http.StatusOK, gin.H{
		"message": "User created successfully",
		"token":   tokenString,
	})
}

func Login(c *gin.Context) {
	var body struct {
		Username string `json:"username" binding:"required,min=3"`
		Password string `json:"password" binding:"required,min=8"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to read body",
		})
		return
	}

	// find the user
	var user models.Users
	initializers.DB.First(&user, "username = ?", body.Username)
	if user.ID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid Username or Password",
		})
		return
	}

	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(body.Password))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid Username or Password",
		})
		return
	}

	// jwt: are the payload of the token, they contain information about the user and the token
	// claims: are used to verify the authenticity of the token and to ensure that it has not been tampered with
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":      user.ID, //subject of the token, usually the user ID
		"username": user.Username,
		"exp":      time.Now().Add(time.Hour * 24).Unix(), //expire time
	})

	secret := strings.TrimSpace(os.Getenv("SECRET"))
	if secret == "" {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "server misconfiguration: missing SECRET",
		})
		return
	}

	// sign and get the complete encoded token as a string
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to create token",
		})
		return
	}

	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("Authorization", tokenString, 3600*24, "/", "", false, true)

	c.JSON(http.StatusOK, gin.H{"token": tokenString})
}

func Validate(c *gin.Context) {
	user, _ := c.Get("user")
	c.JSON(http.StatusOK, gin.H{
		"message": user,
	})
}
