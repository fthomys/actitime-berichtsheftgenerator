package assets

import (
	"embed"
	"encoding/base64"
	"fmt"
)

//go:embed report-generator.css
var css embed.FS

//go:embed img/*.png
var images embed.FS

func CSS() (string, error) {
	b, err := css.ReadFile("report-generator.css")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func LogoDataURI(name string) (string, error) {
	b, err := images.ReadFile("img/" + name + "-logo.png")
	if err != nil {
		return "", fmt.Errorf("logo %q: %w", name, err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(b), nil
}
