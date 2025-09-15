package main

import (
	"context"
	"fmt"
	"go_gin_server/utils"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/ledongthuc/pdf"
	"google.golang.org/genai"
	"github.com/gin-contrib/cors"
)

func extractText(path string) (string, error) {
	f, r, err := pdf.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	var text string
	totalPage := r.NumPage()
	for pageIndex := 1; pageIndex <= totalPage; pageIndex++ {
		p := r.Page(pageIndex)
		if p.V.IsNull() {
			continue
		}
		content, err := p.GetPlainText(nil)
		if err != nil {
			return "", err
		}
		text += content
	}
	return text, nil
}

func main() {

	if err := godotenv.Load(); err != nil {
		fmt.Println("Env file not loaded into project.")
	}

	r := gin.Default()

	// Enable CORS for frontend (http://localhost:3000)
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"POST", "GET", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Go Server Started",
			"status":  200,
		})
	})

	type User struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	r.POST("/api/register/user", func(c *gin.Context) {

		var user User

		if err := c.BindJSON(&user); err != nil {
			c.JSON(400, gin.H{
				"message": "Data not valid",
				"status":  400,
			})
		}

		c.JSON(200, gin.H{
			"message": "Successful",
			"status":  200,
		})

		fmt.Println("Email of user :", user.Email)
		fmt.Println("Password of user :", user.Password)

	})

	type Text struct {
		TextualData string `json:"text"`
	}

	r.POST("/api/ask/gemini", func(c *gin.Context) {

		var data Text

		if err := c.BindJSON(&data); err != nil {
			fmt.Println("Error in getting the text from user.")
		}

		ctx := context.Background()
		client, err := genai.NewClient(ctx, &genai.ClientConfig{APIKey: os.Getenv("GEMINI_API_KEY")})
		if err != nil {
			log.Fatal(err)
		}

		result, err := client.Models.GenerateContent(
			ctx,
			"gemini-2.5-flash",
			genai.Text(data.TextualData),
			nil,
		)

		if err != nil {
			log.Fatal(err)
		}

		c.JSON(200, gin.H{
			"response": result.Text(),
			"status":   200,
		})

	})

	r.POST("/api/pdf/upload", func(c *gin.Context) {
		// Get the uploaded file
		file, err := c.FormFile("file")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "Error in file upload.",
				"status":  http.StatusBadRequest,
				"error":   err.Error(),
			})
			return
		}

		// Save file temporarily
		tempPath := "./upload/" + file.Filename
		if err := c.SaveUploadedFile(file, tempPath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "Failed to save file.",
				"status":  http.StatusInternalServerError,
				"error":   err.Error(),
			})
			return
		}

		defer os.Remove(tempPath)

		text, err := extractText(tempPath)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "Failed to read pdf file.",
				"status":  http.StatusInternalServerError,
				"error":   err.Error(),
			})
		}

		// Generate Questions
		// systemPrompt1 := `You are an expert question generator and answerer.
		// From the given paragraph:
		// 1. Extract all possible questions that can be asked.
		// 2. Provide answers in exactly ONE word only (no sentences).
		// 3. Output in JSON format with keys "question" and "answer".
		// 4. If multiple answers are possible, choose the most relevant single word.
		// 5. Do not add extra text outside the JSON.
		// 6. Paragraph or string will be given by user.`

		systemPrompt2 := `You are an AI assistant. I will give you a paragraph.  
		Your task is to generate all possible questions and their brief answers based on the paragraph.  
		The output must be in highly optimized JSON format with only "question" and "answer" fields.  
		Ensure that:
		- The questions cover all important details from the paragraph.
		- Answers are short, simple, and easy for anyone to understand.
		- Do not add explanations outside JSON.
		- Output should be a pure JSON array of question-answer pairs.`

		res := utils.GenerateQuestionsByAi(text, systemPrompt2)

		c.JSON(http.StatusOK, gin.H{
			"message":     "Successfully uploaded the file.",
			"filename":    file.Filename,
			"size":        file.Size,
			"text":        text,
			"ai_response": res,
			"status":      http.StatusOK,
		})

	})

	r.Run(":" + os.Getenv("PORT"))

}
