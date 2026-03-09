package main

import (
	"log"
	"os"
	"strings"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/html/v2"
	"gorm.io/gorm"
)

type Tribute struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	RecipientName string  `gorm:"not null" json:"recipient_name"`
	SenderName    string  `gorm:"not null" json:"sender_name"`
	Message       string  `gorm:"not null" json:"message"`
	Category      string  `gorm:"not null" json:"category"`
	FlowerType    string  `gorm:"not null" json:"flower_type"`
	CreatedAt     time.Time `json:"created_at"`
}

type CreateTributeRequest struct {
	RecipientName string `json:"recipient_name"`
	SenderName    string `json:"sender_name"`
	Message       string `json:"message"`
	Category      string `json:"category"`
	FlowerType    string `json:"flower_type"`
}

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Errors  []ValidationError `json:"errors,omitempty"`
	Message string      `json:"message,omitempty"`
}

var db *gorm.DB
var validCategories = []string{"mother", "sister", "daughter", "wife", "friend", "colleague", "teacher", "inspiration"}
var validFlowers = []string{"rose", "tulip", "lily", "orchid", "sunflower", "peony", "dahlia", "magnolia"}

func main() {
	var err error
	
	db, err = gorm.Open(sqlite.Open("data/tributes.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect database:", err)
	}
	
	if err := db.AutoMigrate(&Tribute{}); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}
	
	seedDatabase()
	
	engine := html.New("./templates", ".html")
	engine.Reload(true)
	
	app := fiber.New(fiber.Config{
		Views: engine,
	})
	
	app.Get("/", func(c *fiber.Ctx) error {
		return c.Render("index", fiber.Map{
			"Title": "Women's Day Tribute Garden",
		})
	})
	
	api := app.Group("/api")
	
	api.Get("/tributes", getTributes)
	api.Post("/tributes", createTribute)
	api.Delete("/tributes/:id", deleteTribute)
	api.Post("/validate", validateField)
	
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	
	log.Printf("Server starting on port %s", port)
	log.Fatal(app.Listen(":" + port))
}

func seedDatabase() {
	var count int64
	db.Model(&Tribute{}).Count(&count)
	if count > 0 {
		return
	}
	
	tributes := []Tribute{
		{
			RecipientName: "Marie Curie",
			SenderName:    "Science Community",
			Message:       "Your groundbreaking discoveries in radioactivity continue to inspire generations of scientists. You proved that passion and perseverance know no gender.",
			Category:      "inspiration",
			FlowerType:    "orchid",
		},
		{
			RecipientName: "My Amazing Mom",
			SenderName:    "Grateful Child",
			Message:       "Thank you for your endless love, support, and the countless sacrifices you've made for our family. You are my greatest hero.",
			Category:      "mother",
			FlowerType:    "rose",
		},
		{
			RecipientName: "Ada Lovelace",
			SenderName:    "Developers Worldwide",
			Message:       "The first computer programmer who saw the potential of machines beyond mere calculation. Your vision was truly ahead of its time.",
			Category:      "inspiration",
			FlowerType:    "lily",
		},
		{
			RecipientName: "Dear Sister",
			SenderName:    "Your Sibling",
			Message:       "Through thick and thin, you've always been there. Your strength, wisdom, and love make every day brighter.",
			Category:      "sister",
			FlowerType:    "tulip",
		},
		{
			RecipientName: "Mrs. Johnson",
			SenderName:    "Former Student",
			Message:       "Your dedication to teaching shaped not just my career but my character. Thank you for believing in me when I didn't believe in myself.",
			Category:      "teacher",
			FlowerType:    "sunflower",
		},
	}
	
	for _, t := range tributes {
		db.Create(&t)
	}
	
	log.Println("Database seeded with sample tributes")
}

func getTributes(c *fiber.Ctx) error {
	var tributes []Tribute
	
	category := c.Query("category")
	query := db.Order("created_at DESC")
	
	if category != "" && category != "all" {
		query = query.Where("category = ?", category)
	}
	
	if err := query.Find(&tributes).Error; err != nil {
		return c.Status(500).JSON(APIResponse{
			Success: false,
			Message: "Failed to fetch tributes",
		})
	}
	
	return c.JSON(APIResponse{
		Success: true,
		Data:    tributes,
	})
}

func createTribute(c *fiber.Ctx) error {
	var req CreateTributeRequest
	
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(APIResponse{
			Success: false,
			Message: "Invalid request body",
		})
	}
	
	errors := validateTribute(req)
	if len(errors) > 0 {
		return c.Status(400).JSON(APIResponse{
			Success: false,
			Errors:  errors,
		})
	}
	
	tribute := Tribute{
		RecipientName: strings.TrimSpace(req.RecipientName),
		SenderName:    strings.TrimSpace(req.SenderName),
		Message:       strings.TrimSpace(req.Message),
		Category:      req.Category,
		FlowerType:    req.FlowerType,
	}
	
	if err := db.Create(&tribute).Error; err != nil {
		return c.Status(500).JSON(APIResponse{
			Success: false,
			Message: "Failed to create tribute",
		})
	}
	
	return c.Status(201).JSON(APIResponse{
		Success: true,
		Data:    tribute,
		Message: "Tribute planted successfully!",
	})
}

func deleteTribute(c *fiber.Ctx) error {
	id := c.Params("id")
	
	var tribute Tribute
	if err := db.First(&tribute, id).Error; err != nil {
		return c.Status(404).JSON(APIResponse{
			Success: false,
			Message: "Tribute not found",
		})
	}
	
	if err := db.Delete(&tribute).Error; err != nil {
		return c.Status(500).JSON(APIResponse{
			Success: false,
			Message: "Failed to delete tribute",
		})
	}
	
	return c.JSON(APIResponse{
		Success: true,
		Message: "Tribute removed from garden",
	})
}

func validateField(c *fiber.Ctx) error {
	var req map[string]string
	
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"valid": false, "message": "Invalid request"})
	}
	
	field := req["field"]
	value := req["value"]
	
	switch field {
	case "recipient_name":
		if len(strings.TrimSpace(value)) < 2 {
			return c.JSON(fiber.Map{"valid": false, "message": "Name must be at least 2 characters"})
		}
		if len(value) > 100 {
			return c.JSON(fiber.Map{"valid": false, "message": "Name must be under 100 characters"})
		}
	case "sender_name":
		if len(strings.TrimSpace(value)) < 2 {
			return c.JSON(fiber.Map{"valid": false, "message": "Your name must be at least 2 characters"})
		}
		if len(value) > 100 {
			return c.JSON(fiber.Map{"valid": false, "message": "Name must be under 100 characters"})
		}
	case "message":
		if len(strings.TrimSpace(value)) < 10 {
			return c.JSON(fiber.Map{"valid": false, "message": "Message must be at least 10 characters"})
		}
		if len(value) > 1000 {
			return c.JSON(fiber.Map{"valid": false, "message": "Message must be under 1000 characters"})
		}
	case "category":
		if !contains(validCategories, value) {
			return c.JSON(fiber.Map{"valid": false, "message": "Please select a valid category"})
		}
	case "flower_type":
		if !contains(validFlowers, value) {
			return c.JSON(fiber.Map{"valid": false, "message": "Please select a flower type"})
		}
	default:
		return c.JSON(fiber.Map{"valid": false, "message": "Unknown field"})
	}
	
	return c.JSON(fiber.Map{"valid": true, "message": ""})
}

func validateTribute(req CreateTributeRequest) []ValidationError {
	var errors []ValidationError
	
	if len(strings.TrimSpace(req.RecipientName)) < 2 {
		errors = append(errors, ValidationError{Field: "recipient_name", Message: "Recipient name must be at least 2 characters"})
	}
	if len(req.RecipientName) > 100 {
		errors = append(errors, ValidationError{Field: "recipient_name", Message: "Recipient name must be under 100 characters"})
	}
	
	if len(strings.TrimSpace(req.SenderName)) < 2 {
		errors = append(errors, ValidationError{Field: "sender_name", Message: "Your name must be at least 2 characters"})
	}
	if len(req.SenderName) > 100 {
		errors = append(errors, ValidationError{Field: "sender_name", Message: "Your name must be under 100 characters"})
	}
	
	if len(strings.TrimSpace(req.Message)) < 10 {
		errors = append(errors, ValidationError{Field: "message", Message: "Message must be at least 10 characters"})
	}
	if len(req.Message) > 1000 {
		errors = append(errors, ValidationError{Field: "message", Message: "Message must be under 1000 characters"})
	}
	
	if !contains(validCategories, req.Category) {
		errors = append(errors, ValidationError{Field: "category", Message: "Please select a valid category"})
	}
	
	if !contains(validFlowers, req.FlowerType) {
		errors = append(errors, ValidationError{Field: "flower_type", Message: "Please select a flower type"})
	}
	
	return errors
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
