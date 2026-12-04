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

// attachmentKinds are the file types an attachment may have, mapped to how
// they are checked. "office" is a macro-free Office file (.xlsx, .docx,
// .pptx); "office-macro" is a macro-enabled one (.xlsm, .docm, …), which
// may carry a VBA macro project. The old binary Office formats
// (.xls/.doc/.ppt), programs, scripts, archives and HTML are not on the
// list: they cannot be inspected in a useful way, and a simulation does
// not need them.
var attachmentKinds = map[string]string{
	".xlsx": "office",
	".docx": "office",
	".pptx": "office",
	".xlsm": "office-macro",
	".docm": "office-macro",
	".pptm": "office-macro",
	".xltm": "office-macro",
	".dotm": "office-macro",
	".potm": "office-macro",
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
	return []string{
		".xlsx", ".docx", ".pptx",
		".xlsm", ".docm", ".pptm", ".xltm", ".dotm", ".potm",
		".pdf", ".png", ".jpg", ".jpeg", ".gif", ".txt", ".csv", ".ics",
	}
}

// legacyOfficeExtensions are the old binary Office formats. They are
// refused because they cannot be inspected for macros or active content
// the way the XML-based formats can, and many mail gateways block them.
var legacyOfficeExtensions = map[string]bool{
	".xls": true, ".xlsb": true, ".xlam": true, ".xla": true, ".xlt": true,
	".doc": true, ".dot": true,
	".ppt": true, ".pot": true, ".pps": true, ".ppam": true, ".ppsm": true,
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
	// Tracking reports whether the file contains a picture or a text
	// linked to the attachment tracking address (or the
	// {{.AttachmentTrackingURL}} variable), so that opening it can be
	// recorded.
	Tracking bool `json:"tracking"`
	// TrackingPossible is true for Office files, the only allowed type that
	// loads a linked picture from the network or can run a macro.
	TrackingPossible bool `json:"tracking_possible"`
	// Macros is true when the file carries a VBA macro project.
	Macros bool `json:"macros"`
}

// InspectAttachment checks an attachment against the policy and looks for
// the tracking address.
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
	isOffice := kind == "office" || kind == "office-macro"
	info.TrackingPossible = isOffice
	info.Tracking = isOffice && containsAttachmentTracking(kind, data)
	info.Macros = kind == "office-macro" && officeHasMacros(data)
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
	if legacyOfficeExtensions[ext] {
		return attachmentError("the old %s format cannot be sent. Save the file as .xlsx, .xlsm, .docx, .docm, .pptx or .pptm", ext)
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
		return checkOfficeFile(ext, data, false)
	case "office-macro":
		return checkOfficeFile(ext, data, true)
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
// does not contain, from an address HookLine cannot inspect and cannot
// personalise per recipient.
var externalTemplate = regexp.MustCompile(`(?i)relationships/attachedTemplate"[^>]*TargetMode="External"|TargetMode="External"[^>]*relationships/attachedTemplate"`)

// isMacroPart reports whether a file inside an Office archive is part of a
// VBA macro project.
func isMacroPart(lowerName string) bool {
	return strings.HasSuffix(lowerName, "vbaproject.bin") || strings.Contains(lowerName, "vbadata")
}

// officeHasMacros reports whether an Office archive carries a VBA macro
// project.
func officeHasMacros(data []byte) bool {
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return false
	}
	for _, f := range z.File {
		if isMacroPart(strings.ToLower(f.Name)) {
			return true
		}
	}
	return false
}

// checkOfficeFile inspects an Office file. Macros are refused unless
// allowMacros is set (the macro-enabled formats .xlsm, .docm, …). Whatever
// the format, a file that loads a template from another address is always
// refused: HookLine can neither review nor personalise what that address
// serves. A macro-free format that nonetheless carries a macro project is
// refused as well, since the extension does not match the content.
func checkOfficeFile(ext string, data []byte, allowMacros bool) error {
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return attachmentError("the file is not a valid %s file", ext)
	}
	for _, f := range z.File {
		lower := strings.ToLower(f.Name)
		switch {
		case isMacroPart(lower):
			if !allowMacros {
				return attachmentError("the file contains macros. Save it as a file without macros, or use a macro format (.xlsm, .docm, .pptm)")
			}
		case strings.Contains(lower, "/activex/"):
			if !allowMacros {
				return attachmentError("the file contains ActiveX controls")
			}
		case strings.Contains(lower, "/embeddings/") && strings.HasSuffix(lower, ".bin"):
			if !allowMacros {
				return attachmentError("the file contains an embedded object (OLE). Remove it")
			}
		}
		if lower == "[content_types].xml" || strings.HasSuffix(lower, ".rels") {
			content, err := readZipFile(f)
			if err != nil {
				return attachmentError("the file is not a valid %s file", ext)
			}
			if !allowMacros && lower == "[content_types].xml" && bytes.Contains(bytes.ToLower(content), []byte("macroenabled")) {
				return attachmentError("the file is macro-enabled. Save it as a file without macros, or use a macro format (.xlsm, .docm, .pptm)")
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

// containsAttachmentTracking reports whether the file links a picture or a
// text to the attachment tracking address. For an Office file it looks in
// the XML parts, where a linked picture, a cell, a defined name or a
// document property holds the address; a macro reads it from there so that
// each recipient gets their own.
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
	if kind != "office" && kind != "office-macro" {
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
