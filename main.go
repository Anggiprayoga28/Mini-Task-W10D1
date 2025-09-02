package main

import (
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"
)

var users = make(map[string]string)

type User struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func main() {
	router := gin.Default()

	router.POST("/register", register)
	router.POST("/login", login)

	router.Run(":8081")
}

func register(ctx *gin.Context) {
	var user User

	if err := ctx.ShouldBindJSON(&user); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Format JSON tidak valid",
		})
		return
	}

	if user.Email == "" || user.Password == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Email dan password wajib diisi",
		})
		return
	}

	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(user.Email) {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Format email tidak valid",
		})
		return
	}

	if !isValidPassword(user.Password) {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Password harus minimal 8 karakter, mengandung huruf besar, angka, dan simbol",
		})
		return
	}

	if _, exists := users[user.Email]; exists {
		ctx.JSON(http.StatusConflict, gin.H{
			"message": "Email sudah terdaftar",
		})
		return
	}

	users[user.Email] = user.Password

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Registrasi berhasil",
		"email":   user.Email,
	})
}

func login(ctx *gin.Context) {
	var user User

	if err := ctx.ShouldBindJSON(&user); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Format JSON tidak valid",
		})
		return
	}

	if user.Email == "" || user.Password == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Email dan password wajib diisi",
		})
		return
	}

	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(user.Email) {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Format email tidak valid",
		})
		return
	}

	if password, exists := users[user.Email]; exists && password == user.Password {
		ctx.JSON(http.StatusOK, gin.H{
			"message": "Login berhasil",
			"email":   user.Email,
		})
	} else {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"message": "Email atau password salah",
		})
	}
}

func isValidPassword(password string) bool {
	if len(password) < 8 {
		return false
	}

	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
	hasDigit := regexp.MustCompile(`[0-9]`).MatchString(password)
	hasSymbol := regexp.MustCompile(`[!@#$%^&*()_+\-=\[\]{};':"\\|,.<>\/?~` + "`" + `]`).MatchString(password)

	return hasUpper && hasDigit && hasSymbol
}
