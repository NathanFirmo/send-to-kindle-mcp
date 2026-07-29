package epub

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"crypto/sha1"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type Document struct {
	Title   string
	Creator string
	Body    string
	Format  string
}

func Write(path string, doc Document) error {
	if strings.TrimSpace(doc.Title) == "" {
		doc.Title = titleFromMarkdown(doc.Body)
	}
	if strings.TrimSpace(doc.Title) == "" {
		doc.Title = "Send to Kindle"
	}
	if strings.TrimSpace(doc.Creator) == "" {
		doc.Creator = "send-to-kindle-mcp"
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	zipWriter := zip.NewWriter(file)
	zipWriter.RegisterCompressor(zip.Deflate, func(wr io.Writer) (io.WriteCloser, error) {
		return flate.NewWriter(wr, flate.BestCompression)
	})

	if err := writeStored(zipWriter, "mimetype", []byte("application/epub+zip")); err != nil {
		return err
	}
	files := map[string]string{
		"META-INF/container.xml": containerXML(),
		"OEBPS/style.css":        stylesheet(),
		"OEBPS/nav.xhtml":        navXHTML(doc.Title),
		"OEBPS/toc.xhtml":        tocXHTML(doc.Title),
		"OEBPS/document.xhtml":   documentXHTML(doc.Title, bodyToXHTML(doc.Body, doc.Format)),
		"OEBPS/content.opf":      contentOPF(doc),
	}
	for name, content := range files {
		if err := writeDeflated(zipWriter, name, []byte(content)); err != nil {
			return err
		}
	}
	return zipWriter.Close()
}

func writeStored(zipWriter *zip.Writer, name string, data []byte) error {
	header := &zip.FileHeader{Name: name, Method: zip.Store}
	writer, err := zipWriter.CreateHeader(header)
	if err != nil {
		return err
	}
	_, err = writer.Write(data)
	return err
}

func writeDeflated(zipWriter *zip.Writer, name string, data []byte) error {
	header := &zip.FileHeader{Name: name, Method: zip.Deflate}
	writer, err := zipWriter.CreateHeader(header)
	if err != nil {
		return err
	}
	_, err = writer.Write(data)
	return err
}

func containerXML() string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container">
  <rootfiles>
    <rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/>
  </rootfiles>
</container>
`
}

func navXHTML(title string) string {
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE html>
<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops" lang="pt-BR">
<head><title>%s</title></head>
<body><nav epub:type="toc" id="toc"><h1>Sumario</h1><ol><li><a href="document.xhtml">%s</a></li></ol></nav></body>
</html>`, esc(title), esc(title))
}

func tocXHTML(title string) string {
	return page(title, fmt.Sprintf("<h1>%s</h1><ol><li><a href=\"document.xhtml\">%s</a></li></ol>", esc(title), esc(title)))
}

func documentXHTML(title, body string) string {
	return page(title, fmt.Sprintf("<article><h1>%s</h1>\n%s\n</article>", esc(title), body))
}

func page(title, body string) string {
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE html>
<html xmlns="http://www.w3.org/1999/xhtml" lang="pt-BR">
<head>
  <title>%s</title>
  <link rel="stylesheet" type="text/css" href="style.css" />
</head>
<body>
%s
</body>
</html>`, esc(title), body)
}

func contentOPF(doc Document) string {
	hash := sha1.Sum([]byte(doc.Title + "\n" + doc.Body))
	id := hex.EncodeToString(hash[:])
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<package xmlns="http://www.idpf.org/2007/opf" unique-identifier="bookid" version="3.0">
  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
    <dc:identifier id="bookid">urn:uuid:%s</dc:identifier>
    <dc:title>%s</dc:title>
    <dc:creator>%s</dc:creator>
    <dc:language>pt-BR</dc:language>
  </metadata>
  <manifest>
    <item id="style" href="style.css" media-type="text/css"/>
    <item id="toc" href="toc.xhtml" media-type="application/xhtml+xml"/>
    <item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/>
    <item id="document" href="document.xhtml" media-type="application/xhtml+xml"/>
  </manifest>
  <spine>
    <itemref idref="toc"/>
    <itemref idref="document"/>
  </spine>
</package>`, id, esc(doc.Title), esc(doc.Creator))
}

func stylesheet() string {
	return `body {
  font-family: serif;
  line-height: 1.45;
}
h1, h2, h3, h4 {
  font-family: sans-serif;
  line-height: 1.2;
}
blockquote {
  border-left: 0.2em solid #999;
  margin-left: 0;
  padding-left: 1em;
}
pre, code {
  font-family: monospace;
}
pre {
  white-space: pre-wrap;
}
`
}

func bodyToXHTML(body, format string) string {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "text", "txt", "plain":
		return textToXHTML(body)
	default:
		return markdownToXHTML(body)
	}
}

func textToXHTML(text string) string {
	parts := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n\n")
	var out strings.Builder
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		fmt.Fprintf(&out, "<p>%s</p>\n", esc(strings.Join(strings.Fields(part), " ")))
	}
	if out.Len() == 0 {
		return "<p></p>"
	}
	return out.String()
}

func markdownToXHTML(markdown string) string {
	lines := strings.Split(strings.ReplaceAll(markdown, "\r\n", "\n"), "\n")
	title := titleFromMarkdown(markdown)
	firstContent := firstContentLine(lines)
	if firstContent >= 0 && strings.TrimSpace(lines[firstContent]) == "# "+title {
		lines = append(lines[:firstContent], lines[firstContent+1:]...)
	}

	var out strings.Builder
	var paragraph []string
	var listType string
	var listItems []string
	var quote []string
	var code []string
	inCode := false

	flushParagraph := func() {
		if len(paragraph) == 0 {
			return
		}
		fmt.Fprintf(&out, "<p>%s</p>\n", inline(strings.Join(paragraph, " ")))
		paragraph = nil
	}
	flushList := func() {
		if len(listItems) == 0 {
			return
		}
		fmt.Fprintf(&out, "<%s>", listType)
		for _, item := range listItems {
			fmt.Fprintf(&out, "<li>%s</li>", inline(item))
		}
		fmt.Fprintf(&out, "</%s>\n", listType)
		listItems = nil
		listType = ""
	}
	flushQuote := func() {
		if len(quote) == 0 {
			return
		}
		out.WriteString("<blockquote>")
		for _, line := range quote {
			fmt.Fprintf(&out, "<p>%s</p>", inline(line))
		}
		out.WriteString("</blockquote>\n")
		quote = nil
	}

	for _, line := range lines {
		if strings.HasPrefix(line, "```") {
			flushParagraph()
			flushList()
			flushQuote()
			if inCode {
				fmt.Fprintf(&out, "<pre>%s</pre>\n", esc(strings.Join(code, "\n")))
				code = nil
				inCode = false
			} else {
				inCode = true
			}
			continue
		}
		if inCode {
			code = append(code, line)
			continue
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			flushParagraph()
			flushList()
			flushQuote()
			continue
		}
		if level, text, ok := heading(trimmed); ok {
			flushParagraph()
			flushList()
			flushQuote()
			fmt.Fprintf(&out, "<h%d>%s</h%d>\n", level, inline(text), level)
			continue
		}
		if strings.HasPrefix(trimmed, ">") {
			flushParagraph()
			flushList()
			quote = append(quote, strings.TrimSpace(strings.TrimPrefix(trimmed, ">")))
			continue
		}
		if item, ok := unorderedItem(trimmed); ok {
			flushParagraph()
			flushQuote()
			if listType != "" && listType != "ul" {
				flushList()
			}
			listType = "ul"
			listItems = append(listItems, item)
			continue
		}
		if item, ok := orderedItem(trimmed); ok {
			flushParagraph()
			flushQuote()
			if listType != "" && listType != "ol" {
				flushList()
			}
			listType = "ol"
			listItems = append(listItems, item)
			continue
		}
		paragraph = append(paragraph, trimmed)
	}
	flushParagraph()
	flushList()
	flushQuote()
	if inCode {
		fmt.Fprintf(&out, "<pre>%s</pre>\n", esc(strings.Join(code, "\n")))
	}
	if out.Len() == 0 {
		return "<p></p>"
	}
	return out.String()
}

func titleFromMarkdown(markdown string) string {
	for _, line := range strings.Split(strings.ReplaceAll(markdown, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "# ") {
			return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "# "))
		}
	}
	return ""
}

func firstContentLine(lines []string) int {
	for i, line := range lines {
		if strings.TrimSpace(line) != "" {
			return i
		}
	}
	return -1
}

func heading(line string) (int, string, bool) {
	count := 0
	for count < len(line) && line[count] == '#' {
		count++
	}
	if count == 0 || count > 4 || count >= len(line) || line[count] != ' ' {
		return 0, "", false
	}
	return count, strings.TrimSpace(line[count+1:]), true
}

func unorderedItem(line string) (string, bool) {
	if strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* ") {
		return strings.TrimSpace(line[2:]), true
	}
	return "", false
}

var orderedItemPattern = regexp.MustCompile(`^\d+\.\s+(.+)$`)

func orderedItem(line string) (string, bool) {
	match := orderedItemPattern.FindStringSubmatch(line)
	if match == nil {
		return "", false
	}
	return strings.TrimSpace(match[1]), true
}

func inline(value string) string {
	escaped := esc(value)
	escaped = regexp.MustCompile("`([^`]+)`").ReplaceAllString(escaped, "<code>$1</code>")
	escaped = regexp.MustCompile(`\*\*([^*]+)\*\*`).ReplaceAllString(escaped, "<strong>$1</strong>")
	escaped = regexp.MustCompile(`\*([^*]+)\*`).ReplaceAllString(escaped, "<em>$1</em>")
	return linkPattern.ReplaceAllStringFunc(escaped, func(match string) string {
		parts := linkPattern.FindStringSubmatch(match)
		if parts == nil {
			return match
		}
		return `<a href="` + xmlEscapeAttr(parts[2]) + `">` + parts[1] + `</a>`
	})
}

var linkPattern = regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)

func esc(value string) string {
	return html.EscapeString(value)
}

func xmlEscapeAttr(value string) string {
	var buf bytes.Buffer
	_ = xml.EscapeText(&buf, []byte(value))
	return buf.String()
}
