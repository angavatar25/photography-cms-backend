package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"go-app/photography-porto-cms/handlers"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func goDotEnvVariable(key string) string {

	// load .env file
	err := godotenv.Load(".env")

	if err != nil {
		log.Fatalf("Error loading .env file")
	}

	return os.Getenv(key)
}

var db *sql.DB
var server = goDotEnvVariable("GO_SERVER")

func main() {
	dbUsername := goDotEnvVariable("DB_USERNAME")
	dbPassword := goDotEnvVariable("DB_PASSWORD")
	dbPort := goDotEnvVariable("DB_PORT")
	dbName := goDotEnvVariable("DB_NAME")

	dsn := fmt.Sprintf("postgres://%s:%s@localhost:%s/%s?sslmode=disable", dbUsername, dbPassword, dbPort, dbName)
	var err error

	if server == "" {
		server = "5004"
	}

	db, err = sql.Open("postgres", dsn)

	if err != nil {
		log.Fatal("❌ Error opening DB: ", err)
	}

	err = db.Ping()

	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}

	fmt.Println("Connected to the database successfully!")

	h := handlers.NewHandler(db)

	r := gin.Default()

	// r.Use(cors.New(cors.Config{
	// 	AllowOrigins:     []string{"http://localhost:5173"},
	// 	AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
	// 	AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
	// 	ExposeHeaders:    []string{"Content-Length"},
	// 	AllowCredentials: true,
	// 	MaxAge:           12 * time.Hour,
	// }))

	photos := r.Group("/photos")
	{
		photos.GET("/lists/:userID", h.GetPhotos)
	}

	fmt.Printf("🚀 Server running on http://localhost:%s\n", server)

	r.Run(fmt.Sprintf(":%s", server))
}
