package rekap

import (
	"bytes"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// PDF tabel sederhana tanpa pustaka luar: A4 landscape, font Helvetica bawaan
// PDF (tidak perlu menyematkan font), header diulang di tiap halaman.

const (
	pdfLebar       = 842.0 // A4 landscape (pt)
	pdfTinggi      = 595.0
	pdfMargin      = 36.0
	pdfFont        = 8.0
	pdfTinggiGaris = 10.0
	pdfPadding     = 3.0
	pdfLebarHuruf  = 0.55 // perkiraan lebar rata-rata huruf Helvetica (x ukuran font)
	pdfMaksBaris   = 4    // maksimum baris teks per sel; selebihnya dipotong
)

type halamanPDF struct {
	konten bytes.Buffer
}

func buatPDF(t *Tabel) ([]byte, error) {
	if len(t.Kolom) == 0 {
		return nil, fmt.Errorf("tabel tidak memiliki kolom")
	}

	lebarArea := pdfLebar - 2*pdfMargin
	lebarKolom := hitungLebarKolom(t, lebarArea)

	var halaman []*halamanPDF
	var cur *halamanPDF
	var y float64

	mulaiHalaman := func(pertama bool) {
		cur = &halamanPDF{}
		halaman = append(halaman, cur)
		y = pdfTinggi - pdfMargin

		if pertama {
			fmt.Fprintf(&cur.konten, "BT /F2 13 Tf %.2f %.2f Td (%s) Tj ET\n", pdfMargin, y-11, pdfTeks(t.Judul))
			y -= 18
			cetak := "Dicetak: " + time.Now().Format("2006-01-02 15:04")
			fmt.Fprintf(&cur.konten, "BT /F1 8 Tf %.2f %.2f Td (%s) Tj ET\n", pdfMargin, y-8, pdfTeks(cetak))
			y -= 18
		}
		gambarBaris(cur, t.Kolom, lebarKolom, &y, true)
	}
	mulaiHalaman(true)

	for _, baris := range t.Baris {
		sel := make([]string, len(t.Kolom))
		for i := range sel {
			if i < len(baris) {
				sel[i] = teks(baris[i])
			}
		}
		tinggi := tinggiBaris(sel, lebarKolom)
		if y-tinggi < pdfMargin+14 { // sisakan ruang footer
			mulaiHalaman(false)
		}
		gambarBaris(cur, sel, lebarKolom, &y, false)
	}

	// Susun objek PDF.
	// 1 Catalog, 2 Pages, 3 Helvetica, 4 Helvetica-Bold, lalu pasangan (halaman, konten).
	var pdf bytes.Buffer
	offsets := []int{}
	tulisObj := func(isi string) {
		offsets = append(offsets, pdf.Len())
		fmt.Fprintf(&pdf, "%d 0 obj\n%s\nendobj\n", len(offsets), isi)
	}

	pdf.WriteString("%PDF-1.4\n%\xE2\xE3\xCF\xD3\n")

	kids := make([]string, len(halaman))
	for i := range halaman {
		kids[i] = fmt.Sprintf("%d 0 R", 5+i*2)
	}
	tulisObj("<< /Type /Catalog /Pages 2 0 R >>")
	tulisObj(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), len(halaman)))
	tulisObj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")
	tulisObj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>")

	for i, h := range halaman {
		// Footer berisi nomor halaman; baru diketahui setelah semua halaman jadi.
		fmt.Fprintf(&h.konten, "BT /F1 8 Tf %.2f %.2f Td (Halaman %d dari %d) Tj ET\n",
			pdfLebar-pdfMargin-80, pdfMargin-18, i+1, len(halaman))

		tulisObj(fmt.Sprintf(
			"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.0f %.0f] "+
				"/Resources << /Font << /F1 3 0 R /F2 4 0 R >> >> /Contents %d 0 R >>",
			pdfLebar, pdfTinggi, 6+i*2))
		tulisObj(fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", h.konten.Len(), h.konten.String()))
	}

	xref := pdf.Len()
	fmt.Fprintf(&pdf, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, o := range offsets {
		fmt.Fprintf(&pdf, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&pdf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, xref)
	return pdf.Bytes(), nil
}

// hitungLebarKolom: tiap kolom mendapat lebar minimum agar kata terpanjang pada
// judul kolom tidak terpotong, sisa lebar dibagi sebanding panjang isi kolom.
func hitungLebarKolom(t *Tabel, total float64) []float64 {
	n := len(t.Kolom)
	minimum := make([]float64, n)
	bobot := make([]float64, n)

	for c, k := range t.Kolom {
		terpanjang := 0
		for _, kata := range strings.Fields(k) {
			if l := utf8.RuneCountInString(kata); l > terpanjang {
				terpanjang = l
			}
		}
		// Huruf tebal sedikit lebih lebar, maka dipakai faktor 0.62.
		minimum[c] = float64(terpanjang)*pdfFont*0.62 + 2*pdfPadding + 2

		isi := 4
		for _, baris := range t.Baris {
			if c < len(baris) {
				if l := utf8.RuneCountInString(teks(baris[c])); l > isi {
					isi = l
				}
			}
		}
		if isi > 38 {
			isi = 38
		}
		bobot[c] = float64(isi)
	}

	var jumlahMin, jumlahBobot float64
	for c := 0; c < n; c++ {
		jumlahMin += minimum[c]
		jumlahBobot += bobot[c]
	}

	lebar := make([]float64, n)
	if jumlahMin >= total { // kolom terlalu banyak: skalakan saja
		for c := range lebar {
			lebar[c] = total * minimum[c] / jumlahMin
		}
		return lebar
	}
	sisa := total - jumlahMin
	for c := range lebar {
		lebar[c] = minimum[c] + sisa*bobot[c]/jumlahBobot
	}
	return lebar
}

func hurufPerBaris(lebar float64) int {
	n := int((lebar - 2*pdfPadding) / (pdfFont * pdfLebarHuruf))
	if n < 1 {
		return 1
	}
	return n
}

// bungkus memecah teks per kata sesuai lebar kolom, maksimal pdfMaksBaris baris.
func bungkus(s string, lebar float64) []string {
	maks := hurufPerBaris(lebar)
	kata := strings.Fields(s)
	if len(kata) == 0 {
		return []string{""}
	}

	var baris []string
	cur := ""
	tambah := func(k string) {
		for utf8.RuneCountInString(k) > maks { // kata lebih panjang dari kolom
			r := []rune(k)
			if cur != "" {
				baris = append(baris, cur)
				cur = ""
			}
			baris = append(baris, string(r[:maks]))
			k = string(r[maks:])
		}
		switch {
		case cur == "":
			cur = k
		case utf8.RuneCountInString(cur)+1+utf8.RuneCountInString(k) <= maks:
			cur += " " + k
		default:
			baris = append(baris, cur)
			cur = k
		}
	}
	for _, k := range kata {
		tambah(k)
	}
	if cur != "" {
		baris = append(baris, cur)
	}

	if len(baris) > pdfMaksBaris {
		baris = baris[:pdfMaksBaris]
		r := []rune(baris[pdfMaksBaris-1])
		if len(r) > 2 {
			r = r[:len(r)-2]
		}
		baris[pdfMaksBaris-1] = string(r) + ".."
	}
	return baris
}

func tinggiBaris(sel []string, lebar []float64) float64 {
	maks := 1
	for i, s := range sel {
		if n := len(bungkus(s, lebar[i])); n > maks {
			maks = n
		}
	}
	return float64(maks)*pdfTinggiGaris + 2*pdfPadding - 2
}

func gambarBaris(h *halamanPDF, sel []string, lebar []float64, y *float64, header bool) {
	tinggi := tinggiBaris(sel, lebar)
	bawah := *y - tinggi
	font := "/F1"
	if header {
		font = "/F2"
	}

	x := pdfMargin
	for i, s := range sel {
		if header {
			fmt.Fprintf(&h.konten, "0.85 0.89 0.95 rg %.2f %.2f %.2f %.2f re f 0 g\n", x, bawah, lebar[i], tinggi)
		}
		fmt.Fprintf(&h.konten, "0.5 w 0.6 G %.2f %.2f %.2f %.2f re S 0 G\n", x, bawah, lebar[i], tinggi)

		for n, teksBaris := range bungkus(s, lebar[i]) {
			ty := *y - pdfPadding - pdfFont - float64(n)*pdfTinggiGaris + 1
			fmt.Fprintf(&h.konten, "BT %s %.0f Tf %.2f %.2f Td (%s) Tj ET\n",
				font, pdfFont, x+pdfPadding, ty, pdfTeks(teksBaris))
		}
		x += lebar[i]
	}
	*y = bawah
}

// pdfTeks meng-encode teks ke WinAnsi (Latin-1 sudah cukup untuk teks Indonesia)
// dan meng-escape karakter khusus string PDF.
func pdfTeks(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '\\' || r == '(' || r == ')':
			b.WriteByte('\\')
			b.WriteByte(byte(r))
		case r >= 0x20 && r < 0x7F:
			b.WriteByte(byte(r))
		case r >= 0xA0 && r <= 0xFF:
			fmt.Fprintf(&b, "\\%03o", r)
		case r == '\t' || r == '\n' || r == '\r':
			b.WriteByte(' ')
		default:
			b.WriteByte('?')
		}
	}
	return b.String()
}
