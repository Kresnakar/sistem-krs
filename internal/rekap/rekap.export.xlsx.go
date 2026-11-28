package rekap

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// buatXLSX menulis berkas .xlsx minimal (SpreadsheetML) memakai archive/zip.
// Baris 1 = judul, baris 2 = header (dibekukan + filter), data mulai baris 3.
func buatXLSX(t *Tabel) ([]byte, error) {
	var sheet bytes.Buffer
	sheet.WriteString(xml.Header)
	sheet.WriteString(`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">`)

	jmlKolom := len(t.Kolom)
	lastCol := namaKolomXLSX(jmlKolom - 1)
	jmlBaris := len(t.Baris) + 2

	sheet.WriteString(`<sheetViews><sheetView workbookViewId="0"><pane ySplit="2" topLeftCell="A3" activePane="bottomLeft" state="frozen"/></sheetView></sheetViews>`)

	// Lebar kolom mengikuti isi terpanjang (dibatasi).
	sheet.WriteString(`<cols>`)
	for c := 0; c < jmlKolom; c++ {
		lebar := utf8.RuneCountInString(t.Kolom[c])
		for _, baris := range t.Baris {
			if c < len(baris) {
				if n := utf8.RuneCountInString(teks(baris[c])); n > lebar {
					lebar = n
				}
			}
		}
		if lebar > 60 {
			lebar = 60
		}
		fmt.Fprintf(&sheet, `<col min="%d" max="%d" width="%d" customWidth="1"/>`, c+1, c+1, lebar+3)
	}
	sheet.WriteString(`</cols><sheetData>`)

	// Baris 1: judul.
	fmt.Fprintf(&sheet, `<row r="1"><c r="A1" s="1" t="inlineStr"><is><t>%s</t></is></c></row>`, esc(t.Judul))

	// Baris 2: header.
	sheet.WriteString(`<row r="2">`)
	for c, k := range t.Kolom {
		fmt.Fprintf(&sheet, `<c r="%s2" s="2" t="inlineStr"><is><t>%s</t></is></c>`, namaKolomXLSX(c), esc(k))
	}
	sheet.WriteString(`</row>`)

	// Data.
	for i, baris := range t.Baris {
		r := i + 3
		fmt.Fprintf(&sheet, `<row r="%d">`, r)
		for c, v := range baris {
			ref := namaKolomXLSX(c) + strconv.Itoa(r)
			switch x := v.(type) {
			case int, int32, int64, uint, uint32, uint64:
				fmt.Fprintf(&sheet, `<c r="%s"><v>%d</v></c>`, ref, x)
			case float32, float64:
				fmt.Fprintf(&sheet, `<c r="%s"><v>%v</v></c>`, ref, x)
			default:
				fmt.Fprintf(&sheet, `<c r="%s" t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`, ref, esc(teks(v)))
			}
		}
		sheet.WriteString(`</row>`)
	}
	sheet.WriteString(`</sheetData>`)
	fmt.Fprintf(&sheet, `<autoFilter ref="A2:%s%d"/>`, lastCol, jmlBaris)
	sheet.WriteString(`</worksheet>`)

	files := []struct{ nama, isi string }{
		{"[Content_Types].xml", xml.Header + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
			`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
			`<Default Extension="xml" ContentType="application/xml"/>` +
			`<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>` +
			`<Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>` +
			`<Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>` +
			`</Types>`},
		{"_rels/.rels", xml.Header + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/>` +
			`</Relationships>`},
		{"xl/workbook.xml", xml.Header + `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" ` +
			`xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">` +
			`<sheets><sheet name="Rekap" sheetId="1" r:id="rId1"/></sheets></workbook>`},
		{"xl/_rels/workbook.xml.rels", xml.Header + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/>` +
			`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>` +
			`</Relationships>`},
		{"xl/styles.xml", xml.Header + `<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">` +
			`<fonts count="3">` +
			`<font><sz val="11"/><name val="Calibri"/></font>` +
			`<font><b/><sz val="13"/><name val="Calibri"/></font>` +
			`<font><b/><sz val="11"/><name val="Calibri"/></font>` +
			`</fonts>` +
			`<fills count="3"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill>` +
			`<fill><patternFill patternType="solid"><fgColor rgb="FFD9E2F3"/><bgColor indexed="64"/></patternFill></fill></fills>` +
			`<borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders>` +
			`<cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>` +
			`<cellXfs count="3">` +
			`<xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/>` +
			`<xf numFmtId="0" fontId="1" fillId="0" borderId="0" xfId="0" applyFont="1"/>` +
			`<xf numFmtId="0" fontId="2" fillId="2" borderId="0" xfId="0" applyFont="1" applyFill="1"/>` +
			`</cellXfs><cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles></styleSheet>`},
		{"xl/worksheets/sheet1.xml", sheet.String()},
	}

	var out bytes.Buffer
	zw := zip.NewWriter(&out)
	for _, f := range files {
		w, err := zw.Create(f.nama)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write([]byte(f.isi)); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// namaKolomXLSX: 0 -> A, 25 -> Z, 26 -> AA, dst.
func namaKolomXLSX(i int) string {
	s := ""
	for i >= 0 {
		s = string(rune('A'+i%26)) + s
		i = i/26 - 1
	}
	return s
}

// esc membuang karakter yang tidak sah di XML 1.0 lalu meng-escape sisanya.
func esc(s string) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case r == '\t' || r == '\n' || r == '\r':
			return r
		case r < 0x20, r == 0xFFFE, r == 0xFFFF, r >= 0xD800 && r <= 0xDFFF:
			return -1
		}
		return r
	}, s)

	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}
