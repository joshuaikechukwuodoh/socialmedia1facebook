package controllers

import (
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/joshuaikechukwuodoh/fiber-social-api/db"
	"github.com/joshuaikechukwuodoh/fiber-social-api/lib"
	"github.com/joshuaikechukwuodoh/fiber-social-api/models"
)

// REGISTER
func Register(c *fiber.Ctx) error {
	var body struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	var existing models.User
	err := db.Database.Db.Where("email = ?", body.Email).First(&existing).Error
	if err == nil {
		return c.Status(400).JSON(fiber.Map{"error": "Email already exists"})
	}

	hashedPassword, _ := lib.HashPassword(body.Password)

	user := models.User{
		Username: body.Username,
		Email:    body.Email,
		Password: hashedPassword,
	}

	db.Database.Db.Create(&user)

	return c.JSON(user)
}

// LOGIN
func Login(c *fiber.Ctx) error {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	var user models.User
	db.Database.Db.Where("email = ?", body.Email).First(&user)

	if user.ID == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid credentials"})
	}

	if !lib.CheckPassword(user.Password, body.Password) {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid credentials"})
	}

	token, _ := lib.GenerateToken(user.ID)

	return c.JSON(fiber.Map{
		"token": token,
		"user":  user,
	})
}

// FORGOT PASSWORD
func ForgotPassword(c *fiber.Ctx) error {
	var body struct {
		Email string `json:"email"`
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	var user models.User
	db.Database.Db.Where("email = ?", body.Email).First(&user)

	// Always return same response (security)
	if user.ID == 0 {
		return c.JSON(fiber.Map{
			"message": "If the email exists, a reset link was sent",
		})
	}

	resetToken := lib.GenerateResetToken()

	user.ResetToken = resetToken
	user.ResetExpiresAt = time.Now().Add(time.Hour)

	db.Database.Db.Save(&user)

	// Send reset email
	resetLink := "http://localhost:3000/reset-password?token=" + resetToken
	err := lib.SendEmail(user.Email, resetLink)
	if err != nil {
		log.Println("Email failed:", err)
	}

	return c.JSON(fiber.Map{
		"message": "If the email exists, a reset link was sent",
	})
}

// RESET PASSWORD
func ResetPassword(c *fiber.Ctx) error {
	var body struct {
		Token    string `json:"token"`
		Password string `json:"password"`
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	if body.Token == "" || body.Password == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Token and password are required",
		})
	}

	var user models.User
	db.Database.Db.Where(
		"reset_token = ? AND reset_expires_at > ?",
		body.Token,
		time.Now(),
	).First(&user)

	if user.ID == 0 {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid or expired reset token",
		})
	}

	hashedPassword, _ := lib.HashPassword(body.Password)

	user.Password = hashedPassword
	user.ResetToken = ""
	user.ResetExpiresAt = time.Time{}

	db.Database.Db.Save(&user)

	return c.JSON(fiber.Map{
		"message": "Password reset successful",
	})
}
