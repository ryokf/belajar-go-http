package controllers

import (
	"belajar-go-http/config"
	"belajar-go-http/models"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func sendWelcomeEmail(){
	fmt.Printf("mengirim email...")
	time.Sleep(3 * time.Second)
	fmt.Printf("email terkirim")
}

func GinPostHandler(c *gin.Context){
	var newUser models.User

	err := c.ShouldBindJSON(&newUser)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"Error" : "Format JSON tidak valid"})
		return
	}

	result := config.DB.Create(&newUser)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error" : "Gagal menyimpan data user"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"pesan": "data user berhasil dibuat",
		"data" : newUser,
	})
}

func JsonPostHandler(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodPost {
		http.Error(w, "hanya menerima method post", http.StatusMethodNotAllowed)
		return
	}

	var newUser models.User

	err := json.NewDecoder(r.Body).Decode(&newUser)

	if err != nil {
		http.Error(w, "format json tidak valid", http.StatusBadRequest)
		return
	}

	result := config.DB.Create(&newUser)

	if result.Error != nil {
		http.Error(w, "gagal menyimpan ke database", http.StatusInternalServerError)
		return
	}

	fmt.Printf("Pengguna baru : %s, %s, %d\n", newUser.Name, newUser.Job, newUser.Age)

	go sendWelcomeEmail()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(map[string]string{
		"status" : "Success",
		"message" : "User created",
	})
}

func JsonHandler(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type", "application/json")

	user := models.User{
		Name: "ryo",
		Job: "programmer",
		Age: 20,
	}

	err := json.NewEncoder(w).Encode(user)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func JsonDeleteHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	result := config.DB.Delete(&models.User{}, id)

	if result.Error != nil {
		http.Error(w, "Gagal menghapus data", http.StatusInternalServerError)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"pesan": "berhasil menghapus pengguna dengan id " + id,
	})
}

func JsonPutHandler(w http.ResponseWriter, r *http.Request){
	id := r.PathValue("id")

	var updateData models.User

	err := json.NewDecoder(r.Body).Decode(&updateData)

	if err != nil {
		http.Error(w, "format json tidak valid", http.StatusBadRequest)
		return
	}

	result := config.DB.Model(&models.User{}).Where("id = ?", id).Updates(updateData)

	if result.Error != nil {
		http.Error(w, "Gagal memperbarui data", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"pesan": "Berhasil memperbarui data pengguna ID " + id,
		"data":  updateData,
	})
}