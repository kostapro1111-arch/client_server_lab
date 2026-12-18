// Package emailservice відповідає за формування та відправку листів через net/smtp.
package emailservice

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"html"
	"mime"
	"net/smtp"
	"strings"
	"time"
)

// Config описує параметри SMTP-сервера.
type Config struct {
	Addr     string // host:port, напр. 127.0.0.1:1025 (Mailpit) або smtp.gmail.com:587
	From     string
	Username string // порожній => без автентифікації (Mailpit/MailHog)
	Password string
}

// Incident містить дані про подію для формування листа.
type Incident struct {
	Message      string
	ReceivedAt   time.Time
	RemoteAddr   string
	ClientCN     string
	ClientSerial string
	ClientExpiry time.Time
}

func (c Config) auth() smtp.Auth {
	if c.Username == "" {
		return nil
	}
	host := c.Addr
	if i := strings.LastIndex(host, ":"); i >= 0 {
		host = host[:i]
	}
	return smtp.PlainAuth("", c.Username, c.Password, host)
}

// stripCRLF захищає від ін'єкції заголовків (header injection).
func stripCRLF(s string) string {
	return strings.NewReplacer("\r", " ", "\n", " ").Replace(s)
}

// SendMail (Рівень 2) надсилає простий текстовий лист із заголовками From/To/Subject.
// smtp.SendMail автоматично вмикає STARTTLS, якщо сервер його підтримує.
func SendMail(cfg Config, to, subject, body string) error {
	var b bytes.Buffer
	fmt.Fprintf(&b, "From: %s\r\n", stripCRLF(cfg.From))
	fmt.Fprintf(&b, "To: %s\r\n", stripCRLF(to))
	fmt.Fprintf(&b, "Subject: %s\r\n", mime.QEncoding.Encode("UTF-8", stripCRLF(subject)))
	fmt.Fprintf(&b, "Date: %s\r\n", time.Now().Format(time.RFC1123Z))
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	b.WriteString("Content-Transfer-Encoding: base64\r\n\r\n")
	b.WriteString(wrap76(base64.StdEncoding.EncodeToString([]byte(body))))
	return smtp.SendMail(cfg.Addr, cfg.auth(), cfg.From, []string{to}, b.Bytes())
}

// BuildIncidentMIME (Рівень 3) збирає multipart/mixed: HTML-тіло + вкладення incident_report.log (Base64).
func BuildIncidentMIME(from, to string, inc Incident) ([]byte, error) {
	boundary, err := newBoundary()
	if err != nil {
		return nil, err
	}
	subject := "🚨 КРИТИЧНА ТРИВОГА: " + truncate(inc.Message, 60)

	var b bytes.Buffer
	fmt.Fprintf(&b, "From: %s\r\n", stripCRLF(from))
	fmt.Fprintf(&b, "To: %s\r\n", stripCRLF(to))
	fmt.Fprintf(&b, "Subject: %s\r\n", mime.QEncoding.Encode("UTF-8", stripCRLF(subject)))
	fmt.Fprintf(&b, "Date: %s\r\n", inc.ReceivedAt.Format(time.RFC1123Z))
	b.WriteString("MIME-Version: 1.0\r\n")
	fmt.Fprintf(&b, "Content-Type: multipart/mixed; boundary=%q\r\n\r\n", boundary)

	// Секція 1: HTML
	fmt.Fprintf(&b, "--%s\r\n", boundary)
	b.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
	b.WriteString("Content-Transfer-Encoding: base64\r\n\r\n")
	b.WriteString(wrap76(base64.StdEncoding.EncodeToString([]byte(renderHTML(inc)))))
	b.WriteString("\r\n")

	// Секція 2: вкладення
	fmt.Fprintf(&b, "--%s\r\n", boundary)
	b.WriteString("Content-Type: text/plain; charset=UTF-8; name=\"incident_report.log\"\r\n")
	b.WriteString("Content-Disposition: attachment; filename=\"incident_report.log\"\r\n")
	b.WriteString("Content-Transfer-Encoding: base64\r\n\r\n")
	b.WriteString(wrap76(base64.StdEncoding.EncodeToString([]byte(renderReport(inc)))))
	b.WriteString("\r\n")

	fmt.Fprintf(&b, "--%s--\r\n", boundary)
	return b.Bytes(), nil
}

// SendIncident формує MIME-лист про інцидент і надсилає його.
func SendIncident(cfg Config, to string, inc Incident) error {
	msg, err := BuildIncidentMIME(cfg.From, to, inc)
	if err != nil {
		return err
	}
	return smtp.SendMail(cfg.Addr, cfg.auth(), cfg.From, []string{to}, msg)
}

func renderHTML(inc Incident) string {
	e := html.EscapeString
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="uk"><head><meta charset="UTF-8"></head>
<body style="font-family:Arial,Helvetica,sans-serif;background:#f4f4f4;padding:20px">
<div style="max-width:620px;margin:auto;background:#fff;border-radius:8px;overflow:hidden;border:1px solid #ddd">
  <div style="background:#d32f2f;color:#fff;padding:16px 20px">
    <span style="display:inline-block;width:14px;height:14px;border-radius:50%%;background:#ff1744;border:2px solid #fff;margin-right:8px"></span>
    <b style="font-size:18px">КРИТИЧНА ТРИВОГА</b>
  </div>
  <div style="padding:20px">
    <p style="margin-top:0"><b>Повідомлення:</b><br>%s</p>
    <table style="border-collapse:collapse;width:100%%">
      <tr><td style="border:1px solid #ddd;padding:8px;background:#fafafa"><b>Час реєстрації</b></td><td style="border:1px solid #ddd;padding:8px">%s</td></tr>
      <tr><td style="border:1px solid #ddd;padding:8px;background:#fafafa"><b>Джерело (IP)</b></td><td style="border:1px solid #ddd;padding:8px">%s</td></tr>
      <tr><td style="border:1px solid #ddd;padding:8px;background:#fafafa"><b>Ідентифікатор із сертифіката (CN)</b></td><td style="border:1px solid #ddd;padding:8px">%s</td></tr>
      <tr><td style="border:1px solid #ddd;padding:8px;background:#fafafa"><b>Серійний номер сертифіката</b></td><td style="border:1px solid #ddd;padding:8px">%s</td></tr>
      <tr><td style="border:1px solid #ddd;padding:8px;background:#fafafa"><b>Сертифікат дійсний до</b></td><td style="border:1px solid #ddd;padding:8px">%s</td></tr>
    </table>
    <p style="color:#555;margin-bottom:0">Запит надійшов від верифікованого пристрою [CN=%s]. Звіт аудиту — у вкладенні <code>incident_report.log</code>.</p>
  </div>
</div></body></html>`,
		e(inc.Message),
		e(inc.ReceivedAt.Format("2006-01-02 15:04:05 MST")),
		e(inc.RemoteAddr), e(inc.ClientCN), e(inc.ClientSerial),
		e(inc.ClientExpiry.Format("2006-01-02 15:04:05 MST")),
		e(inc.ClientCN))
}

func renderReport(inc Incident) string {
	return fmt.Sprintf(`=== INCIDENT AUDIT REPORT ===
Timestamp      : %s
Severity       : CRITICAL
Message        : %s
Remote address : %s

--- Zero Trust identity (from X.509 client certificate) ---
Common Name    : %s
Serial number  : %s
Valid until    : %s
Verified by    : Root CA (tls.RequireAndVerifyClientCert)
`,
		inc.ReceivedAt.Format(time.RFC3339), inc.Message, inc.RemoteAddr,
		inc.ClientCN, inc.ClientSerial, inc.ClientExpiry.Format(time.RFC3339))
}

func newBoundary() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return "alert-boundary-" + hex.EncodeToString(buf), nil
}

// wrap76 розбиває Base64 на рядки по 76 символів (RFC 2045).
func wrap76(s string) string {
	var b strings.Builder
	for len(s) > 76 {
		b.WriteString(s[:76])
		b.WriteString("\r\n")
		s = s[76:]
	}
	b.WriteString(s)
	return b.String()
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}
