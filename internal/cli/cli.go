package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/NathanFirmo/send-to-kindle-mcp/internal/config"
	"github.com/NathanFirmo/send-to-kindle-mcp/internal/epub"
	"github.com/NathanFirmo/send-to-kindle-mcp/internal/kindle"
	"github.com/NathanFirmo/send-to-kindle-mcp/internal/mcp"
)

func Run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		printUsage(stdout)
		return nil
	}

	switch args[0] {
	case "mcp":
		return runMCP(args[1:], stdout)
	case "send-md":
		return runSendMarkdown(args[1:], stdout)
	case "send-file":
		return runSendFile(args[1:], stdout)
	case "doctor":
		return runDoctor(args[1:], stdout)
	case "help", "-h", "--help":
		printUsage(stdout)
		return nil
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func smtpFlags(name string) (*flag.FlagSet, *config.Overrides) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	overrides := &config.Overrides{}
	fs.StringVar(&overrides.SMTPHost, "smtp-host", "", "SMTP host")
	fs.IntVar(&overrides.SMTPPort, "smtp-port", 0, "SMTP port")
	fs.StringVar(&overrides.Username, "smtp-username", "", "SMTP username")
	fs.StringVar(&overrides.Password, "smtp-password", "", "SMTP password")
	fs.StringVar(&overrides.From, "from", "", "sender email")
	fs.StringVar(&overrides.KindleTo, "to", "", "Kindle email")
	return fs, overrides
}

func runMCP(args []string, stdout io.Writer) error {
	fs, overrides := smtpFlags("mcp")
	if err := fs.Parse(normalizeFlagArgs(args)); err != nil {
		return err
	}
	cfg, err := config.Resolve(*overrides)
	if err != nil {
		return err
	}
	return mcp.Serve(context.Background(), cfg, stdout, nil)
}

func runSendMarkdown(args []string, stdout io.Writer) error {
	fs, overrides := smtpFlags("send-md")
	title := fs.String("title", "", "document title")
	subject := fs.String("subject", "", "email subject")
	out := fs.String("out", "", "write EPUB to this path before sending")
	noSend := fs.Bool("no-send", false, "build only; do not send email")
	if err := fs.Parse(normalizeFlagArgs(args)); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("usage: send-to-kindle-mcp send-md FILE.md")
	}
	input := fs.Arg(0)
	body, err := os.ReadFile(input)
	if err != nil {
		return err
	}
	docTitle := *title
	if docTitle == "" {
		docTitle = strings.TrimSuffix(filepath.Base(input), filepath.Ext(input))
	}
	epubPath := *out
	if epubPath == "" {
		epubPath = filepath.Join(os.TempDir(), slugify(docTitle)+".epub")
	}
	if err := epub.Write(epubPath, epub.Document{
		Title:   docTitle,
		Creator: "send-to-kindle-mcp",
		Body:    string(body),
		Format:  "markdown",
	}); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "built: %s\n", epubPath)
	if *noSend {
		return nil
	}
	cfg, err := config.Resolve(*overrides)
	if err != nil {
		return err
	}
	mailSubject := *subject
	if mailSubject == "" {
		mailSubject = docTitle
	}
	if err := kindle.Send(cfg, kindle.Message{
		Subject: mailSubject,
		Body:    "Segue EPUB gerado a partir de Markdown.",
		Attachment: kindle.Attachment{
			Path:        epubPath,
			Filename:    slugify(docTitle) + ".epub",
			ContentType: "application/epub+zip",
		},
	}); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "sent: %s\n", cfg.KindleTo)
	return nil
}

func runSendFile(args []string, stdout io.Writer) error {
	fs, overrides := smtpFlags("send-file")
	subject := fs.String("subject", "", "email subject")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("usage: send-to-kindle-mcp send-file FILE")
	}
	input := fs.Arg(0)
	cfg, err := config.Resolve(*overrides)
	if err != nil {
		return err
	}
	mailSubject := *subject
	if mailSubject == "" {
		mailSubject = strings.TrimSuffix(filepath.Base(input), filepath.Ext(input))
	}
	if err := kindle.Send(cfg, kindle.Message{
		Subject: mailSubject,
		Body:    "Segue arquivo para leitura no Kindle.",
		Attachment: kindle.Attachment{
			Path:     input,
			Filename: filepath.Base(input),
		},
	}); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "sent: %s\n", cfg.KindleTo)
	return nil
}

func runDoctor(args []string, stdout io.Writer) error {
	fs, overrides := smtpFlags("doctor")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cfg, err := config.Resolve(*overrides)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "smtp_host: %s\n", cfg.SMTPHost)
	fmt.Fprintf(stdout, "smtp_port: %d\n", cfg.SMTPPort)
	fmt.Fprintf(stdout, "smtp_username: %s\n", cfg.Username)
	fmt.Fprintf(stdout, "from: %s\n", cfg.From)
	fmt.Fprintf(stdout, "to: %s\n", cfg.KindleTo)
	fmt.Fprintln(stdout, "smtp_password: set")
	return nil
}

func printUsage(stdout io.Writer) {
	fmt.Fprint(stdout, `send-to-kindle-mcp

Usage:
  send-to-kindle-mcp mcp
  send-to-kindle-mcp send-md file.md [-title "Title"] [-no-send]
  send-to-kindle-mcp send-file file.epub [-subject "Subject"]
  send-to-kindle-mcp doctor

SMTP config can be passed as flags or environment variables:
  SEND_TO_KINDLE_SMTP_HOST
  SEND_TO_KINDLE_SMTP_PORT
  SEND_TO_KINDLE_SMTP_USERNAME
  SEND_TO_KINDLE_SMTP_PASSWORD
  SEND_TO_KINDLE_FROM
  SEND_TO_KINDLE_TO

GOOGLE_SMTP_PASS is also accepted as a password fallback.
`)
}

func normalizeFlagArgs(args []string) []string {
	var flags []string
	var positionals []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if strings.HasPrefix(arg, "-") {
			flags = append(flags, arg)
			if strings.Contains(arg, "=") {
				continue
			}
			if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") && flagNeedsValue(arg) {
				flags = append(flags, args[i+1])
				i++
			}
			continue
		}
		positionals = append(positionals, arg)
	}
	return append(flags, positionals...)
}

func flagNeedsValue(arg string) bool {
	switch arg {
	case "-no-send":
		return false
	default:
		return true
	}
}

func slugify(value string) string {
	value = strings.ToLower(value)
	var out strings.Builder
	lastDash := false
	for _, r := range value {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			out.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash {
			out.WriteByte('-')
			lastDash = true
		}
	}
	return strings.Trim(out.String(), "-")
}
