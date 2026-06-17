package report

import (
	"bytes"
	"html/template"

	"berichtsheft-generator/assets"
	"berichtsheft-generator/internal/actitime"
	"berichtsheft-generator/templates"
)

var departmentLogos = map[string]string{
	"ITSM":                     "netways",
	"Marketing & Sales":        "netways",
	"Finance & Administration": "netways",
	"Managed Services":         "netways",
	"Professional Services":    "professional-services",
	"Icinga":                   "icinga",
	"Events":                   "events",
}

var reportTemplate = template.Must(template.New("report").Parse(templates.ReportHTML))

type templateData struct {
	FullName    string
	Department  string
	LogoDataURI template.URL
	CSS         template.CSS
	FirstYMD    string
	LastYMD     string
	Weeks       []Week
	ShowTotal   bool
}

func RenderHTML(rep *Report, user *actitime.User) (string, error) {
	css, err := assets.CSS()
	if err != nil {
		return "", err
	}

	logoName, ok := departmentLogos[user.Department]
	if !ok {
		logoName = "netways"
	}
	logoURI, err := assets.LogoDataURI(logoName)
	if err != nil {
		return "", err
	}

	from, to := rep.DateRange()

	data := templateData{
		FullName:    user.FullName,
		Department:  user.Department,
		LogoDataURI: template.URL(logoURI),
		CSS:         template.CSS(css),
		FirstYMD:    from,
		LastYMD:     to,
		Weeks:       rep.Weeks,
		ShowTotal:   rep.ShowTotal,
	}

	var buf bytes.Buffer
	if err := reportTemplate.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}
