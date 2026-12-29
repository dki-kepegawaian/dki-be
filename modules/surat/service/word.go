package service

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"strings"

	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
)

// Ukuran Word memakai twip (1 mm = 56,7) dan setengah poin untuk huruf; tata letaknya mengikuti renderPDF.
const (
	wordTipe = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/></Types>`
	wordRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/></Relationships>`
	wordAwal = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>`
	wordAkhir = `<w:sectPr><w:pgSz w:w="11906" w:h="16838"/><w:pgMar w:top="1134" w:right="1417" w:bottom="1134" w:left="1417" w:header="709" w:footer="709" w:gutter="0"/></w:sectPr></w:body></w:document>`

	kananTTD = `<w:ind w:left="4536"/>`
)

// paragraf menulis satu paragraf; ppr dan rpr adalah properti OOXML tambahan (urut sesuai skema).
func paragraf(b *strings.Builder, teks, ppr, rpr string, ukuran int) {
	fmt.Fprintf(b, `<w:p><w:pPr>%s</w:pPr><w:r><w:rPr><w:rFonts w:ascii="Arial" w:hAnsi="Arial" w:cs="Arial"/>%s</w:rPr>`,
		ppr, strings.Replace(rpr, "{sz}", fmt.Sprintf(`<w:sz w:val="%d"/>`, ukuran), 1))
	for i, baris := range strings.Split(strings.ReplaceAll(teks, "\r\n", "\n"), "\n") {
		if i > 0 {
			b.WriteString(`<w:br/>`)
		}
		for j, bagian := range strings.Split(baris, "\t") {
			if j > 0 {
				b.WriteString(`<w:tab/>`)
			}
			b.WriteString(`<w:t xml:space="preserve">`)
			_ = xml.EscapeText(b, []byte(bagian)) // strings.Builder tidak pernah gagal
			b.WriteString(`</w:t>`)
		}
	}
	b.WriteString(`</w:r></w:p>`)
}

// renderWord membuat .docx dengan isi yang sama seperti renderPDF.
func renderWord(s entities.Surat) ([]byte, error) {
	i := susunIsi(s)
	jarak := func(sebelum, sesudah int) string {
		return fmt.Sprintf(`<w:spacing w:before="%d" w:after="%d"/>`, sebelum, sesudah)
	}
	const (
		tengah = `<w:jc w:val="center"/>`
		rata   = `<w:jc w:val="both"/>`
		biasa  = `{sz}`
		tebal  = `<w:b/>{sz}`
	)
	var b strings.Builder
	b.WriteString(wordAwal)
	paragraf(&b, "PEMERINTAH PROVINSI DKI JAKARTA", jarak(0, 0)+tengah, tebal, 24)
	paragraf(&b, "DINAS PENDIDIKAN", jarak(0, 0)+tengah, tebal, 24)
	paragraf(&b, i.Kop, `<w:pBdr><w:bottom w:val="single" w:sz="14" w:space="6" w:color="auto"/></w:pBdr>`+jarak(0, 360)+tengah, tebal, 22)
	paragraf(&b, i.Judul, jarak(0, 0)+tengah, `<w:b/>{sz}<w:u w:val="single"/>`, 24)
	paragraf(&b, "Nomor: "+i.Nomor, jarak(0, 240)+tengah, biasa, 22)
	paragraf(&b, "Perihal: "+i.Perihal, jarak(0, 120), biasa, 22)
	paragraf(&b, i.Pembuka, jarak(0, 120)+rata, biasa, 22)
	for n, baris := range i.Pegawai {
		for k, r := range baris {
			sebelum := 0
			if n > 0 && k == 0 {
				sebelum = 160
			}
			// Indentasi gantung: nilai yang panjang turun sejajar di bawah nilainya, bukan di bawah label.
			paragraf(&b, r[0]+"\t:\t"+r[1],
				`<w:tabs><w:tab w:val="left" w:pos="2835"/><w:tab w:val="left" w:pos="3062"/></w:tabs>`+jarak(sebelum, 40)+`<w:ind w:left="3062" w:hanging="2495"/>`,
				biasa, 22)
		}
	}
	if i.Keterangan != "" {
		paragraf(&b, i.Keterangan, jarak(160, 0)+rata, biasa, 22)
	}
	paragraf(&b, i.Penutup, jarak(160, 560)+rata, biasa, 22)
	paragraf(&b, i.Tanggal, jarak(0, 0)+kananTTD, biasa, 22)
	paragraf(&b, i.PenandaTangan+",", jarak(0, 1250)+kananTTD, biasa, 22)
	paragraf(&b, i.NamaPejabat, jarak(0, 0)+kananTTD, biasa, 22)
	b.WriteString(wordAkhir)

	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, f := range [][2]string{
		{"[Content_Types].xml", wordTipe}, {"_rels/.rels", wordRels}, {"word/document.xml", b.String()},
	} {
		w, err := z.Create(f[0])
		if err != nil {
			return nil, err
		}
		if _, err := w.Write([]byte(f[1])); err != nil {
			return nil, err
		}
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
