package avatar

type Config struct {
	Width      int
	Height     int
	FontSize   int
	OutputPath string
	FontPath   string
	KeepChars  int
	ColorsPath string
}

func DefaultConfig() Config {
	return Config{
		Width:      300,
		Height:     300,
		FontSize:   45,
		OutputPath: "./avatars",
		FontPath:   "assets/font.ttf",
		KeepChars:  2,
		ColorsPath: "internal/colors.json",
	}
}
