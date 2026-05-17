package avatar

import (
	"os"
	"testing"
)

func TestFirstLetter(t *testing.T) {
	result, err := firstLetter("test@gmail.com")

	if err != nil {
		t.Error("Unexpected error")
	}

	if result != "T" {
		t.Errorf("expected H but got %s", result)
	}
}

func TestShortEmail(t *testing.T) {
	result := shortEmail("test@gmail.com", 2)

	if result != "te..." {
		t.Errorf("Unexpected result: %s", result)
	}
}

func TestGenerator(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ColorsPath = "../colors.json"
	cfg.FontPath = "../../assets/font.ttf"
	cfg.OutputPath = "./test_avatars"

	generator := NewGenerator(cfg)

	_, err := generator.Generate(
		"test@gmail.com",
		"test.png",
	)

	if err != nil {
		t.Errorf("generator error: %v", err)
	}

	_, err = os.Stat("./test_avatars/test.png")

	if os.IsNotExist(err) {
		t.Errorf("avatar file not created")
	}

	os.RemoveAll("./test_avatars")
}
