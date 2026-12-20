package main

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func main() {
	a := app.New()
	a.Settings().SetTheme(theme.DarkTheme())

	w := a.NewWindow("Go CLI Calc")

	// Latar belakang hitam terminal
	bg := canvas.NewRectangle(color.NRGBA{R: 12, G: 12, B: 12, A: 255})

	// Riwayat output terminal (menggunakan RichText agar mendukung font monospace)
	historyText := "=== GO CLI KALKULATOR ===\nKetik operasi: 10 + 5, 20 * 3, 15 / 2\nKetik 'clear' untuk membersihkan layar.\n\n"
	output := widget.NewRichText(&widget.TextSegment{
		Text: historyText,
		Style: widget.RichTextStyle{
			TextStyle: fyne.TextStyle{Monospace: true},
		},
	})
	output.Wrapping = fyne.TextWrapWord

	scroll := container.NewVScroll(output)

	// Kolom input perintah
	input := widget.NewEntry()
	input.SetPlaceHolder("contoh: 25 * 4")
	input.TextStyle = fyne.TextStyle{Monospace: true}

	// Fungsi pemroses perintah & hitung
	eksekusi := func() {
		cmd := strings.TrimSpace(input.Text)
		if cmd == "" {
			return
		}
		input.SetText("")

		if strings.ToLower(cmd) == "clear" {
			historyText = ""
			output.Segments = []widget.RichTextSegment{
				&widget.TextSegment{
					Text:  historyText,
					Style: widget.RichTextStyle{TextStyle: fyne.TextStyle{Monospace: true}},
				},
			}
			output.Refresh()
			return
		}

		hasil := hitung(cmd)
		historyText += fmt.Sprintf("$ %s\n  %s\n\n", cmd, hasil)

		output.Segments = []widget.RichTextSegment{
			&widget.TextSegment{
				Text:  historyText,
				Style: widget.RichTextStyle{TextStyle: fyne.TextStyle{Monospace: true}},
			},
		}
		output.Refresh()
		scroll.ScrollToBottom()
	}

	input.OnSubmitted = func(_ string) {
		eksekusi()
	}

	tombolHitung := widget.NewButton("=", eksekusi)

	// Susun tampilan: area riwayat di tengah, bar input di bawah
	bottomBar := container.NewBorder(nil, nil, nil, tombolHitung, input)
	konten := container.NewStack(
		bg,
		container.NewPadded(
			container.NewBorder(nil, bottomBar, nil, nil, scroll),
		),
	)

	w.SetContent(konten)
	w.ShowAndRun()
}

// Fungsi kalkulator dasar (+, -, *, /)
func hitung(ekspresi string) string {
	// Beri spasi di sekitar operator agar input tanpa spasi (misal "5+5") tetap terbaca
	for _, op := range []string{"+", "-", "*", "/"} {
		ekspresi = strings.ReplaceAll(ekspresi, op, " "+op+" ")
	}

	bagian := strings.Fields(ekspresi)
	if len(bagian) != 3 {
		return "Error: format harus [angka] [operator] [angka], misal: 12 + 5"
	}

	angka1, err1 := strconv.ParseFloat(bagian[0], 64)
	operator := bagian[1]
	angka2, err2 := strconv.ParseFloat(bagian[2], 64)

	if err1 != nil || err2 != nil {
		return "Error: angka tidak valid"
	}

	var hasil float64
	switch operator {
	case "+":
		hasil = angka1 + angka2
	case "-":
		hasil = angka1 - angka2
	case "*":
		hasil = angka1 * angka2
	case "/":
		if angka2 == 0 {
			return "Error: tidak bisa dibagi nol"
		}
		hasil = angka1 / angka2
	default:
		return "Error: operator hanya mendukung +, -, *, /"
	}

	// Format angka agar bilangan bulat tidak tampil dengan .000000
	return fmt.Sprintf("= %s", strconv.FormatFloat(hasil, 'f', -1, 64))
}
