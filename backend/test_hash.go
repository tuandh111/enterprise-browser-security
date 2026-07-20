package main

import (
    "fmt"
    "golang.org/x/crypto/bcrypt"
)

func main() {
    // Hash từ database
    dbHash := "$2a$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/X4.VTtYA.qGZvKG6G"
    
    // Password test
    password := "Admin@Enterprise2024!"
    
    // Test 1: So sánh hash với password
    err := bcrypt.CompareHashAndPassword([]byte(dbHash), []byte(password))
    if err != nil {
        fmt.Println("❌ Password KHONG khop:", err)
    } else {
        fmt.Println("✅ Password KHOP!")
    }
    
    // Test 2: Tạo hash mới với cost 12
    newHash, _ := bcrypt.GenerateFromPassword([]byte(password), 12)
    fmt.Println("\nHash moi voi cost 12:")
    fmt.Println(string(newHash))
    
    // Test 3: Tạo hash với cost 10
    newHash10, _ := bcrypt.GenerateFromPassword([]byte(password), 10)
    fmt.Println("\nHash moi voi cost 10:")
    fmt.Println(string(newHash10))
}
