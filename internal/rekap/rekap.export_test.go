package rekap

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"strings"
	"testing"
)

func contohTabel(n int) *Tabel {
	t := &Tabel{
		Judul: "Rekap Kelas - 2026/2027 Ganjil",
		Kolom: []string{"Kode MK", "Mata Kuliah", "Kuota", "Selisih"},
	}
	for i := 0; i < n; i++ {
		t.Baris = append(t.Baris, []any{"IF201", "Pemrograman Berorientasi Objek (PBO) & <Praktikum>", 35, -3})
	}
	return t
}

func TestCSVBOMDanAngkaNegatif(t *testing.T) {
	tb := contohTabel(1)
	tb.Baris = append(tb.Baris, []any{"=HYPERLINK(\"x\")", "Nama", 1, -2})
	data, err := buatCSV(tb)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}) {
		t.Error("CSV harus diawali BOM UTF-8")
	}
	s := string(data)
	if !strings.Contains(s, "'=HYPERLINK") {
		t.Error("teks berawalan '=' harus diamankan dari CSV injection")
	}
	if !strings.Contains(s, ",-3") || strings.Contains(s, "'-3") {
		t.Error("angka negatif tidak boleh diberi tanda petik")
	}
}

func TestXLSXValid(t *testing.T) {
	data, err := buatXLSX(contohTabel(3))
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range zr.File {
		rc, _ := f.Open()
		isi, _ := io.ReadAll(rc)
		rc.Close()
		// Semua bagian harus berupa XML yang well-formed.
		d := xml.NewDecoder(bytes.NewReader(isi))
		for {
			if _, err := d.Token(); err != nil {
				if err != io.EOF {
					t.Fatalf("%s bukan XML valid: %v", f.Name, err)
				}
				break
			}
		}
	}
}

func TestEscapeXMLKarakterKontrol(t *testing.T) {
	if got := esc("a\x00b<c>"); got != "ab&lt;c&gt;" {
		t.Errorf("esc = %q", got)
	}
}

func TestPDFStrukturDanHalaman(t *testing.T) {
	kecil, err := buatPDF(contohTabel(2))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(kecil, []byte("%PDF-1.4")) || !bytes.HasSuffix(kecil, []byte("%%EOF\n")) {
		t.Error("struktur PDF tidak lengkap")
	}
	if !strings.Contains(string(kecil), "/Count 1") {
		t.Error("tabel kecil harus 1 halaman")
	}

	besar, err := buatPDF(contohTabel(200))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(besar), "/Count 1 ") || strings.Contains(string(besar), "/Count 1>") {
		t.Error("tabel besar harus lebih dari 1 halaman")
	}
}

func TestPDFTeksEscape(t *testing.T) {
	if got := pdfTeks(`a(b)c\d`); got != `a\(b\)c\\d` {
		t.Errorf("pdfTeks = %q", got)
	}
	if got := pdfTeks("日本"); got != "??" {
		t.Errorf("karakter non-Latin1 harus jadi '?': %q", got)
	}
}

func TestEksportFormatTidakDikenal(t *testing.T) {
	if _, err := Eksport("docx", contohTabel(1)); err == nil {
		t.Error("format tidak dikenal harus error")
	}
}

func TestNamaBerkasAman(t *testing.T) {
	got := namaBerkas(`Rekap "Kelas" ../../etc/passwd 2026/2027`)
	if strings.ContainsAny(got, `/\" `) {
		t.Errorf("nama berkas tidak aman: %q", got)
	}
}
