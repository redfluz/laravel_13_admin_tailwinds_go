package pdf

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"app/models"
)

const rowsPerPage = 38

func Users(_ context.Context, users []models.User) (string, error) {
	chunks := chunk(users, rowsPerPage)
	if len(chunks) == 0 {
		chunks = [][]models.User{{}}
	}

	var pages []string
	for i, rows := range chunks {
		pages = append(pages, pageContent(rows, i+1, len(chunks), len(users)))
	}

	file, err := os.CreateTemp("", "users-*.pdf")
	if err != nil {
		return "", err
	}
	defer file.Close()

	if _, err := file.Write(document(pages)); err != nil {
		return "", err
	}

	return file.Name(), nil
}

func pageContent(rows []models.User, page, pages, total int) string {
	var b strings.Builder

	b.WriteString("BT /F1 18 Tf 40 800 Td (Users) Tj ET\n")
	b.WriteString(fmt.Sprintf("BT /F1 9 Tf 40 782 Td (%s) Tj ET\n", escape(fmt.Sprintf("%d records - generated %s", total, time.Now().Format("2006-01-02 15:04")))))

	b.WriteString("BT /F1 8 Tf 40 758 Td 14 TL\n")
	b.WriteString("(#   Name                              Email                             Created) Tj T*\n")

	for _, user := range rows {
		line := fmt.Sprintf("%-4d %-33s %-33s %s",
			user.ID,
			truncate(user.Name, 33),
			truncate(user.Email, 33),
			user.CreatedAt.Format("2006-01-02"),
		)
		b.WriteString("(" + escape(line) + ") Tj T*\n")
	}

	if len(rows) == 0 {
		b.WriteString("(No users yet.) Tj T*\n")
	}

	b.WriteString("ET\n")
	b.WriteString("BT /F1 8 Tf 40 40 Td (Page " + fmt.Sprint(page) + " of " + fmt.Sprint(pages) + ") Tj ET\n")

	return b.String()
}

func document(pages []string) []byte {
	var objects []string

	catalog := "<< /Type /Catalog /Pages 2 0 R >>"
	pagesObj := "<< /Type /Pages /Kids ["

	var kids []string
	for i := range pages {
		pageObj := 4 + i*2
		kids = append(kids, fmt.Sprintf("%d 0 R", pageObj))
	}
	pagesObj += strings.Join(kids, " ") + fmt.Sprintf("] /Count %d >>", len(pages))

	font := "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>"

	objects = append(objects, catalog, pagesObj, font)

	for i, content := range pages {
		pageObj := 4 + i*2
		contentObj := pageObj + 1

		objects = append(objects, fmt.Sprintf(
			"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 3 0 R >> >> /Contents %d 0 R >>",
			contentObj,
		))
		objects = append(objects, fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(content), content))
	}

	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")

	offsets := make([]int, len(objects))
	for i, obj := range objects {
		offsets[i] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", i+1, obj)
	}

	xref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n", len(objects)+1)
	buf.WriteString("0000000000 65535 f \n")
	for _, offset := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)

	return buf.Bytes()
}

func chunk(users []models.User, size int) [][]models.User {
	var chunks [][]models.User
	for len(users) > size {
		chunks = append(chunks, users[:size])
		users = users[size:]
	}
	if len(users) > 0 {
		chunks = append(chunks, users)
	}

	return chunks
}

func escape(text string) string {
	text = strings.ReplaceAll(text, `\`, `\\`)
	text = strings.ReplaceAll(text, "(", `\(`)
	text = strings.ReplaceAll(text, ")", `\)`)
	text = strings.ReplaceAll(text, "\r", " ")
	text = strings.ReplaceAll(text, "\n", " ")

	return text
}

func truncate(text string, max int) string {
	if len(text) <= max {
		return text
	}
	if max < 2 {
		return text[:max]
	}

	return text[:max-1] + "."
}
