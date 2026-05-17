package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"avatar-generator/internal/avatar"
)

type GenerateRequest struct {
	Email string `json:"email"`
}

// GenerateResponse ответ сервера.
type GenerateResponse struct {
	Path            string `json:"path"`
	BackgroundColor string `json:"background_color"`
	TextColor       string `json:"text_color"`
	ShortEmail      string `json:"short_email"`
}

func main() {

	http.HandleFunc("/generate", func(w http.ResponseWriter, r *http.Request) {
		generateAvatar(w, r, avatar.NewGenerator(avatar.DefaultConfig()))
	})

	fmt.Println("Server started on :8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		panic(err)
	}
}

func generateAvatar(w http.ResponseWriter, r *http.Request, generator *avatar.Generator) {

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req GenerateRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	fileName := fmt.Sprintf(
		"avatar_%d.png",
		time.Now().Unix(),
	)

	result, err := generator.Generate(req.Email, fileName)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := GenerateResponse{
		Path:            result.FilePath,
		BackgroundColor: result.BackgroundColor,
		TextColor:       result.TextColor,
		ShortEmail: avatar.ShortEmailPublic(
			req.Email,
			generator.Config().KeepChars,
		),
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(response)
}
