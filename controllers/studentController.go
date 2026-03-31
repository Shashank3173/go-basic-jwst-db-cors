package controllers

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"studentapi/config"
	"studentapi/models"
)

var jwtSecret = []byte("mysecretkey")

func CreateStudent(c *fiber.Ctx) error {

	student := new(models.Student)

	if err := c.BodyParser(student); err != nil {
		return c.Status(400).JSON(err.Error())
	}


	hash, err := bcrypt.GenerateFromPassword([]byte(student.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(500).JSON("Could not hash password")
	}

	student.Password = string(hash)

	config.DB.Create(student)

	return c.JSON(student)
}

func GetStudents(c *fiber.Ctx) error {

	var students []models.Student

	config.DB.Find(&students)

	return c.JSON(students)
}

func Login(c *fiber.Ctx) error {

	var data map[string]string

	if err := c.BodyParser(&data); err != nil {
		return err
	}

	email := data["email"]
	password := data["password"]

	var student models.Student

	config.DB.Where("email = ?", email).First(&student)

	if student.ID == 0 {
		return c.Status(401).JSON("User not found")
	}

	
	err := bcrypt.CompareHashAndPassword([]byte(student.Password), []byte(password))
	if err != nil {
		return c.Status(401).JSON("Invalid password")
	}

	
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": student.ID,
		"email":   student.Email,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	})

	t, err := token.SignedString(jwtSecret)
	if err != nil {
		return c.Status(500).JSON("Could not login")
	}

	return c.JSON(fiber.Map{
		"message": "Login successful",
		"token":   t,
	})
}