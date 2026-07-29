package kindle

import (
	"bytes"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"mime"
	"net"
	"net/smtp"
	"os"
	"path/filepath"
	"strings"

	"github.com/NathanFirmo/send-to-kindle-mcp/internal/config"
)

type Attachment struct {
	Path        string
	Filename    string
	ContentType string
}

type Message struct {
	Subject    string
	Body       string
	Attachment Attachment
}

func Send(cfg config.Config, msg Message) error {
	if msg.Subject == "" {
		msg.Subject = "Send to Kindle"
	}
	if msg.Body == "" {
		msg.Body = "Segue anexo para leitura no Kindle."
	}
	if msg.Attachment.Path == "" {
		return fmt.Errorf("attachment path is required")
	}
	data, err := os.ReadFile(msg.Attachment.Path)
	if err != nil {
		return err
	}
	filename := msg.Attachment.Filename
	if filename == "" {
		filename = filepath.Base(msg.Attachment.Path)
	}
	contentType := msg.Attachment.ContentType
	if contentType == "" {
		contentType = contentTypeFor(filename)
	}

	raw, err := buildMIME(cfg.From, cfg.KindleTo, msg.Subject, msg.Body, filename, contentType, data)
	if err != nil {
		return err
	}
	addr := net.JoinHostPort(cfg.SMTPHost, fmt.Sprint(cfg.SMTPPort))
	auth := smtp.PlainAuth("", cfg.Username, cfg.Password, cfg.SMTPHost)
	if cfg.SMTPPort == 465 {
		return sendImplicitTLS(addr, cfg.SMTPHost, auth, cfg.From, []string{cfg.KindleTo}, raw)
	}
	return smtp.SendMail(addr, auth, cfg.From, []string{cfg.KindleTo}, raw)
}

func buildMIME(from, to, subject, body, filename, contentType string, attachment []byte) ([]byte, error) {
	boundary, err := randomBoundary()
	if err != nil {
		return nil, err
	}
	var msg bytes.Buffer
	headers := []string{
		"From: " + from,
		"To: " + to,
		"Subject: " + mime.QEncoding.Encode("UTF-8", subject),
		"MIME-Version: 1.0",
		`Content-Type: multipart/mixed; boundary="` + boundary + `"`,
	}
	for _, header := range headers {
		fmt.Fprintf(&msg, "%s\r\n", header)
	}
	fmt.Fprint(&msg, "\r\n")
	fmt.Fprintf(&msg, "--%s\r\n", boundary)
	fmt.Fprint(&msg, "Content-Type: text/plain; charset=\"UTF-8\"\r\n")
	fmt.Fprint(&msg, "Content-Transfer-Encoding: 8bit\r\n\r\n")
	fmt.Fprintf(&msg, "%s\r\n\r\n", body)
	fmt.Fprintf(&msg, "--%s\r\n", boundary)
	fmt.Fprintf(&msg, "Content-Type: %s; name=%q\r\n", contentType, filename)
	fmt.Fprintf(&msg, "Content-Disposition: attachment; filename=%q\r\n", filename)
	fmt.Fprint(&msg, "Content-Transfer-Encoding: base64\r\n\r\n")

	encoded := make([]byte, base64.StdEncoding.EncodedLen(len(attachment)))
	base64.StdEncoding.Encode(encoded, attachment)
	for len(encoded) > 76 {
		msg.Write(encoded[:76])
		fmt.Fprint(&msg, "\r\n")
		encoded = encoded[76:]
	}
	msg.Write(encoded)
	fmt.Fprintf(&msg, "\r\n--%s--\r\n", boundary)
	return msg.Bytes(), nil
}

func sendImplicitTLS(addr, host string, auth smtp.Auth, from string, to []string, msg []byte) error {
	conn, err := tls.Dial("tcp", addr, &tls.Config{ServerName: host})
	if err != nil {
		return err
	}
	defer conn.Close()
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	defer client.Quit()
	if err := client.Auth(auth); err != nil {
		return err
	}
	if err := client.Mail(from); err != nil {
		return err
	}
	for _, recipient := range to {
		if err := client.Rcpt(recipient); err != nil {
			return err
		}
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := writer.Write(msg); err != nil {
		return err
	}
	return writer.Close()
}

func randomBoundary() (string, error) {
	var data [16]byte
	if _, err := rand.Read(data[:]); err != nil {
		return "", err
	}
	return fmt.Sprintf("send-to-kindle-%x", data), nil
}

func contentTypeFor(filename string) string {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".epub":
		return "application/epub+zip"
	case ".pdf":
		return "application/pdf"
	case ".txt":
		return "text/plain; charset=UTF-8"
	case ".html", ".htm":
		return "text/html; charset=UTF-8"
	case ".doc":
		return "application/msword"
	case ".docx":
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	default:
		return "application/octet-stream"
	}
}
