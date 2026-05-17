package avatar

import (
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

type Generator struct {
	config Config
}

func NewGenerator(cfg Config) *Generator {
	return &Generator{
		config: cfg,
	}
}

func (g *Generator) Config() Config {
	return g.config
}

func (g *Generator) Generate(email string, fileName string) (*AvatarResult, error) {

	colors, err := loadColors((g.config.ColorsPath))
	if err != nil {
		return nil, err
	}

	selectedColor := randomColor(colors)

	backgroundColor, err := hexToRGBA(selectedColor.Hex)
	if err != nil {
		return nil, err
	}

	textColor := contrastColor(backgroundColor)

	img := image.NewNRGBA(
		image.Rect(0, 0, g.config.Width, g.config.Height),
	)

	draw.Draw(
		img,
		img.Bounds(),
		&image.Uniform{backgroundColor},
		image.Point{},
		draw.Src,
	)

	fontBytes, err := os.ReadFile(g.config.FontPath)
	if err != nil {
		return nil, err
	}

	parsedFont, err := opentype.Parse(fontBytes)
	if err != nil {
		return nil, err
	}

	face, err := opentype.NewFace(parsedFont, &opentype.FaceOptions{
		Size:    float64(g.config.FontSize),
		DPI:     72,
		Hinting: font.HintingFull,
	})

	if err != nil {
		return nil, err
	}

	letter, err := firstLetter(email)
	if err != nil {
		return nil, err
	}

	d := &font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(textColor),
		Face: face,
	}

	textWidth := d.MeasureString(letter).Round()
	x := (g.config.Width - textWidth) / 2
	y := g.config.Height/2 + int(g.config.FontSize)/2

	d.Dot = fixed.P(x, y)

	d.DrawString(letter)

	err = os.MkdirAll(g.config.OutputPath, os.ModePerm)
	if err != nil {
		return nil, err
	}

	filePath := filepath.Join(g.config.OutputPath, fileName)

	file, err := os.Create(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	err = png.Encode(file, img)
	if err != nil {
		return nil, err
	}

	result := &AvatarResult{
		BackgroundColor: selectedColor.Hex,
		TextColor:       fmt.Sprintf("%v", textColor),
		FilePath:        filePath,
	}

	return result, nil
}
