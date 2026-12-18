package emailservice

import (
	"bytes"
	"encoding/base64"
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"strings"
	"testing"
	"time"
)

func TestBuildIncidentMIME(t *testing.T) {
	inc := Incident{
		Message: "CRITICAL_ERROR: Database connection timeout on node-04", ReceivedAt: time.Now(),
		RemoteAddr: "127.0.0.1:1", ClientCN: "dispatcher-agent-01", ClientSerial: "ABC", ClientExpiry: time.Now(),
	}
	raw, err := BuildIncidentMIME("server@example.com", "duty-engineer@internal.net", inc)
	if err != nil {
		t.Fatal(err)
	}
	m, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	mt, params, err := mime.ParseMediaType(m.Header.Get("Content-Type"))
	if err != nil || mt != "multipart/mixed" {
		t.Fatalf("bad content-type %q %v", mt, err)
	}
	mr := multipart.NewReader(m.Body, params["boundary"])

	p1, err := mr.NextPart()
	if err != nil || !strings.HasPrefix(p1.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("part1: %v", err)
	}
	b1, _ := io.ReadAll(p1) // multipart автоматично НЕ декодує base64
	dec, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(string(b1), "\r\n", ""))
	if err != nil || !strings.Contains(string(dec), "dispatcher-agent-01") {
		t.Fatalf("html part wrong: %v", err)
	}

	p2, err := mr.NextPart()
	if err != nil || p2.FileName() != "incident_report.log" {
		t.Fatalf("part2: %v", err)
	}
	b2, _ := io.ReadAll(p2)
	dec2, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(string(b2), "\r\n", ""))
	if err != nil || !strings.Contains(string(dec2), "INCIDENT AUDIT REPORT") {
		t.Fatalf("attachment wrong: %v", err)
	}
}

func TestStripCRLF(t *testing.T) {
	if got := stripCRLF("a\r\nBcc: x"); strings.ContainsAny(got, "\r\n") {
		t.Fatal("CRLF not stripped")
	}
}
