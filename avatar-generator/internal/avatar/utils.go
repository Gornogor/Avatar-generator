package avatar

import (
	"encoding/json"
	"errors"
	"fmt"
	"image/color"
	"math/rand"
	"os"
	"strings"
	"time"
)

type AvatarResult struct {
	BackgroundColor string
	TextColor       string
	FilePath        string
}

type Color struct {
	Name string `json:"name"`
	Hex  string `json:"hex"`
}

func init() {
	rand.Seed(time.Now().UnixNano())
}

func loadColors(path string) ([]Color, error) {

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var colors []Color

	err = json.Unmarshal(data, &colors)
	if err != nil {
		return nil, err
	}

	return colors, nil
}

func randomColor(colors []Color) Color {
	return colors[rand.Intn(len(colors))]
}

func hexToRGBA(hex string) (color.RGBA, error) {
	var r, g, b uint8

	_, err := fmt.Sscanf(hex, "#%02x%02x%02x", &r, &g, &b)
	if err != nil {
		return color.RGBA{}, err
	}

	return color.RGBA{
		R: r,
		G: g,
		B: b,
		A: 255,
	}, nil
}

func contrastColor(background color.RGBA) color.Color {
	brightness := (int(background.R)*299 + int(background.G)*587 + int(background.B)*114) / 1000
	if brightness > 128 {
		return color.Black
	}

	return color.White
}
func firstLetter(email string) (string, error) {
	if email == "" {
		return "", errors.New("email is empty")
	}

	return strings.ToUpper(string(email[0])), nil
}

func shortEmail(email string, keep int) string {
	if len(email) <= keep {
		return email
	}

	return email[:keep] + "..."
}

func ShortEmailPublic(email string, keep int) string {
	return shortEmail(email, keep)
}
