go mod init go-blog-api
go mod tidy

# Core Dependencies
go get github.com/gin-gonic/gin
go get gorm.io/gorm
go get gorm.io/driver/mysql
go get github.com/joho/godotenv

# Database Management
# No separate seed command needed as it runs in main.go, 
# but useful for record:
# go run main.go --seed (if implemented)

# Start Server
go run main.go
