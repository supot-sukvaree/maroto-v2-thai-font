package main

import (
	"log"

	maroto "github.com/johnfercher/maroto/v2"
	"github.com/johnfercher/maroto/v2/pkg/components/text"
	"github.com/johnfercher/maroto/v2/pkg/config"
	"github.com/johnfercher/maroto/v2/pkg/consts/align"
	"github.com/johnfercher/maroto/v2/pkg/consts/fontstyle"
	"github.com/johnfercher/maroto/v2/pkg/props"
	"github.com/johnfercher/maroto/v2/pkg/repository"
)

const (
	fontName = "TH-Sarabun-New-Regular"
	fontFile = "TH-Sarabun-New-Regular.ttf"
)

func main() {
	// Register custom UTF-8 font for all styles.
	customFonts, err := repository.New().
		AddUTF8Font(fontName, fontstyle.Normal, fontFile).
		AddUTF8Font(fontName, fontstyle.Bold, fontFile).
		AddUTF8Font(fontName, fontstyle.Italic, fontFile).
		AddUTF8Font(fontName, fontstyle.BoldItalic, fontFile).
		Load()
	if err != nil {
		log.Fatal("Could not load font:", err)
	}

	// Build PDF config: A4 portrait, default font = Csprakas.
	cfg := config.NewBuilder().
		WithCustomFonts(customFonts).
		WithDefaultFont(&props.Font{Family: fontName}).
		Build()

	m := maroto.New(cfg)

	// Title row.
	m.AddRow(20,
		text.NewCol(12, "สวัสดีครับ — ตัวอย่าง PDF ภาษาไทย (Maroto v2.4.0)", props.Text{
			Top:   6,
			Size:  18,
			Style: fontstyle.Bold,
			Align: align.Center,
		}),
	)

	// Body row.
	m.AddRow(12,
		text.NewCol(12, "ทดสอบการแสดงผลภาษาไทยด้วยฟอนต์ที่ฝังไว้ กั๊กกันไปได้อีกยี่สิบ", props.Text{
			Top:  3,
			Size: 12,
		}),
	)

	// Generate and save.
	doc, err := m.Generate()
	if err != nil {
		log.Fatal("Could not generate PDF:", err)
	}

	if err = doc.Save("thai.pdf"); err != nil {
		log.Fatal("Could not save PDF:", err)
	}

	log.Println("thai.pdf created successfully")
}
