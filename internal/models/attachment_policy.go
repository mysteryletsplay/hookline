package models

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"
)

// MaxAttachmentSize is the largest attachment a template accepts, decoded.
// Mail servers commonly refuse messages above 10–25 MB, and base64 makes
// an attachment a third larger on the wire.
const MaxAttachmentSize = 10 << 20

// attachmentKinds are the file types an attachment may have. Office files
// with macros (.xlsm, .docm, …), programs, scripts, archives and HTML are
// not on the list: a simulation needs none of them, and an email from
// HookLine must not carry anything that could do harm once opened.
var attachmentKinds = map[string]string{
	".xlsx": "office",
	".docx": "office",
	".pptx": "office",
	".pdf":  "pdf",
	".png":  "image",
	".jpg":  "image",
	".jpeg": "image",
	".gif":  "image",
	".txt":  "text",
	".csv":  "text",
	".ics":  "text",
}

// AllowedAttachmentExtensions lists the accepted extensions, for messages
// and the dashboard.
func AllowedAttachmentExtensions() []string {
	return []string{".xlsx", ".docx", ".pptx", ".pdf", ".png", ".jpg", ".jpeg", ".gif", ".txt", ".csv", ".ics"}
}

// macroExtensions are named in the error, since they are the obvious
// thing to try.
var macroExtensions = map[string]bool{
	".xlsm": true, ".xltm": true, ".xlsb": true, ".xlam": true, ".xls": true,
	".docm": true, ".dotm": true, ".doc": true,
	".pptm": true, ".potm": true, ".ppsm": true, ".ppam": true, ".ppt": true,
}

// ErrAttachmentNotAllowed is the error for any attachment the policy
// refuses; the message says why.
var ErrAttachmentNotAllowed = errors.New("attachment not allowed")

func attachmentError(format string, args ...interface{}) error {
	return fmt.Errorf("%w: %s", ErrAttachmentNotAllowed, fmt.Sprintf(format, args...))
}

// AttachmentInfo is what the dashboard shows about an uploaded file before
// the template is saved.
type AttachmentInfo struct {
	Name    string `json:"name"`
	Size    int    `json:"size"`
	Allowed bool   `json:"allowed"`
	// Message says why the file is refused; empty when it is allowed.
	Message string `json:"message,omitempty"`
	// Tracking reports whether the file contains a picture linked to the
	// attachment tracking address (or the {{.AttachmentTrackingURL}}
	// variable), so that opening it can be recorded.
	Tracking bool `json:"tracking"`
	// TrackingPossible is true for Office files, the only allowed type
	// that loads a linked picture from the network.
	TrackingPossible bool `json:"tracking_possible"`
}

// InspectAttachment checks an attachment against the policy and looks for
// the tracking picture.
func InspectAttachment(a Attachment) AttachmentInfo {
	info := AttachmentInfo{Name: a.Name}
	data, err := base64.StdEncoding.DecodeString(a.Content)
	if err != nil {
		info.Message = "The file content is not valid base64."
		return info
	}
	info.Size = len(data)
	if err := checkAttachment(a.Name, data); err != nil {
		info.Message = strings.TrimPrefix(err.Error(), ErrAttachmentNotAllowed.Error()+": ")
		return info
	}
	info.Allowed = true
	kind := attachmentKinds[strings.ToLower(filepath.Ext(a.Name))]
	info.TrackingPossible = kind == "office"
	info.Tracking = info.TrackingPossible && containsAttachmentTracking(kind, data)
	return info
}

// checkAttachment applies the policy to a decoded file.
func checkAttachment(name string, data []byte) error {
	if strings.TrimSpace(name) == "" {
		return attachmentError("the file has no name")
	}
	if strings.ContainsAny(name, `/\`) {
		return attachmentError("the file name must not contain a path")
	}
	ext := strings.ToLower(filepath.Ext(name))
	if macroExtensions[ext] {
		return attachmentError("%s files can contain macros and cannot be sent. Save the file as .xlsx, .docx or .pptx", ext)
	}
	kind, ok := attachmentKinds[ext]
	if !ok {
		return attachmentError("files of type %q cannot be sent. Allowed: %s", ext, strings.Join(AllowedAttachmentExtensions(), ", "))
	}
	if len(data) == 0 {
		return attachmentError("the file is empty")
	}
	if len(data) > MaxAttachmentSize {
		return attachmentError("the file is larger than %d MB", MaxAttachmentSize>>20)
	}
	switch kind {
	case "office":
		return checkOfficeFile(ext, data)
	case "pdf":
		return checkPDF(data)
	case "image":
		return checkImage(ext, data)
	case "text":
		if bytes.IndexByte(data, 0) >= 0 || !utf8.Valid(data) {
			return attachmentError("%s files must be plain UTF-8 text", ext)
		}
	}
	return nil
}

// externalTemplate finds a relationship that loads a document template from
// elsewhere ("remote template"): it can bring in macros the file itself
// does not contain.
var externalTemplate = regexp.MustCompile(`(?i)relationships/attachedTemplate"[^>]*TargetMode="External"|TargetMode="External"[^>]*relationships/attachedTemplate"`)

// checkOfficeFile refuses Office files that carry or fetch active content,
// whatever their extension says: a macro project, ActiveX controls,
// embedded OLE objects (which can package a program) and remote templates.
func checkOfficeFile(ext string, data []byte) error {
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return attachmentError("the file is not a valid %s file", ext)
	}
	for _, f := range z.File {
		lower := strings.ToLower(f.Name)
		switch {
		case strings.HasSuffix(lower, "vbaproject.bin") || strings.Contains(lower, "vbadata"):
			return attachmentError("the file contains macros. Save it as a file without macros")
		case strings.Contains(lower, "/activex/"):
			return attachmentError("the file contains ActiveX controls")
		case strings.Contains(lower, "/embeddings/") && strings.HasSuffix(lower, ".bin"):
			return attachmentError("the file contains an embedded object (OLE). Remove it")
		}
		if lower == "[content_types].xml" || strings.HasSuffix(lower, ".rels") {
			content, err := readZipFile(f)
			if err != nil {
				return attachmentError("the file is not a valid %s file", ext)
			}
			if lower == "[content_types].xml" && bytes.Contains(bytes.ToLower(content), []byte("macroenabled")) {
				return attachmentError("the file is macro-enabled. Save it as a file without macros")
			}
			if externalTemplate.Match(content) {
				return attachmentError("the file loads a template from another address. Remove the template link")
			}
		}
	}
	return nil
}

// activePDF finds PDF features that run or open something: JavaScript,
// launching a program and embedded files. A PDF can hide them in
// compressed streams, so this is a safeguard, not a guarantee.
var activePDF = regexp.MustCompile(`/(JavaScript|JS|Launch|EmbeddedFiles?|RichMedia)\b`)

func checkPDF(data []byte) error {
	if !bytes.HasPrefix(data, []byte("%PDF-")) {
		return attachmentError("the file is not a valid PDF")
	}
	if m := activePDF.Find(data); m != nil {
		return attachmentError("the PDF contains %s. Export it again without scripts or embedded files", string(m))
	}
	return nil
}

func checkImage(ext string, data []byte) error {
	ok := false
	switch ext {
	case ".png":
		ok = bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n"))
	case ".jpg", ".jpeg":
		ok = bytes.HasPrefix(data, []byte{0xff, 0xd8, 0xff})
	case ".gif":
		ok = bytes.HasPrefix(data, []byte("GIF87a")) || bytes.HasPrefix(data, []byte("GIF89a"))
	}
	if !ok {
		return attachmentError("the file is not a valid %s image", ext)
	}
	return nil
}

// trackingVariable finds {{.AttachmentTrackingURL}}, also URL encoded.
var trackingVariable = regexp.MustCompile(`(?i)(\{\{\s*\.AttachmentTrackingURL\s*\}\}|%7b%7b(\.|%2e)AttachmentTrackingURL%7d%7d)`)

// containsAttachmentTracking reports whether the file links a picture to
// the attachment tracking address.
func containsAttachmentTracking(kind string, data []byte) bool {
	has := func(text string) bool {
		if trackingVariable.MatchString(text) {
			return true
		}
		for _, m := range urlInText.FindAllString(text, -1) {
			if isAttachmentTrackingURL(m) {
				return true
			}
		}
		return false
	}
	if kind != "office" {
		return has(string(data))
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return false
	}
	for _, f := range z.File {
		ext := filepath.Ext(f.Name)
		if ext != ".xml" && ext != ".rels" {
			continue
		}
		content, err := readZipFile(f)
		if err == nil && has(string(content)) {
			return true
		}
	}
	return false
}

// readZipFile reads one member of an archive, at most MaxAttachmentSize
// bytes, so a crafted archive cannot exhaust memory.
func readZipFile(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	b, err := io.ReadAll(io.LimitReader(rc, MaxAttachmentSize+1))
	if err != nil {
		return nil, err
	}
	if len(b) > MaxAttachmentSize {
		return nil, errors.New("archive member too large")
	}
	return b, nil
}
