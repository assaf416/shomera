package main

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

// OCR passport service.
// Engine: the system `ocrmypdf` (snap) which bundles tesseract and accepts an image
// directly, emitting plain text via --sidecar. NOTE: the snap `home` interface cannot
// read system /tmp or hidden (dot) dirs, so the work dir must be a non-hidden path
// under $HOME — we use ./ocr-work (doc-manager runs from under the user's home).
const ocrWorkDir = "ocr-work"

// runPassportOCR writes the image, runs OCR, returns the raw text.
func runPassportOCR(imgBytes []byte, ext string) (string, error) {
	if err := os.MkdirAll(ocrWorkDir, 0755); err != nil {
		return "", err
	}
	base := filepath.Join(ocrWorkDir, newToken()[:12])
	imgPath := base + ext
	pdfPath := base + ".pdf"
	txtPath := base + ".txt"
	defer func() { os.Remove(imgPath); os.Remove(pdfPath); os.Remove(txtPath) }()

	if err := os.WriteFile(imgPath, imgBytes, 0644); err != nil {
		return "", err
	}
	// --image-dpi assumed for raw images; --sidecar emits the OCR plain text.
	cmd := exec.Command("ocrmypdf", "--image-dpi", "300", "--sidecar", txtPath, "--quiet", "--optimize", "0", imgPath, pdfPath)
	out, err := cmd.CombinedOutput()
	if err != nil {
		// ocrmypdf can exit non-zero yet still have produced the sidecar; try to read it
		if b, rerr := os.ReadFile(txtPath); rerr == nil && len(b) > 0 {
			return string(b), nil
		}
		return "", fmt.Errorf("ocr failed: %v: %s", err, strings.TrimSpace(string(out)))
	}
	b, err := os.ReadFile(txtPath)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// ---- MRZ (TD3 passport) parsing -------------------------------------------

type passportFields struct {
	DocumentType   string `json:"document_type"`
	IssuingCountry string `json:"issuing_country"`
	Surname        string `json:"surname"`
	GivenNames     string `json:"given_names"`
	PassportNumber string `json:"passport_number"`
	Nationality    string `json:"nationality"`
	BirthDate      string `json:"birth_date"`
	Sex            string `json:"sex"`
	ExpiryDate     string `json:"expiry_date"`
	PersonalNumber string `json:"personal_number"`
	MRZFound       bool   `json:"mrz_found"`
}

// cleanMRZ keeps only the TD3 charset and normalises common OCR confusions in a line.
func mrzLineCandidate(line string) string {
	s := strings.ToUpper(strings.TrimSpace(line))
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "«", "<")
	s = strings.ReplaceAll(s, "K<", "<<") // occasional misread
	keep := strings.Map(func(r rune) rune {
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '<' {
			return r
		}
		return -1
	}, s)
	return keep
}

func ymdToDate(s string) string {
	if len(s) != 6 {
		return s
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return s
		}
	}
	return s[4:6] + "/" + s[2:4] + "/" + s[0:2] // DD/MM/YY
}

func nameClean(s string) string {
	return strings.TrimSpace(strings.ReplaceAll(s, "<", " "))
}

// parseMRZ scans OCR text for two TD3 lines (≈44 chars, '<'-padded) and extracts fields.
func parseMRZ(text string) passportFields {
	var pf passportFields
	lines := strings.Split(text, "\n")
	cands := []string{}
	for _, ln := range lines {
		c := mrzLineCandidate(ln)
		if len(c) >= 28 && strings.Count(c, "<") >= 3 {
			cands = append(cands, c)
		}
	}
	// find a line starting with the document type 'P' followed by its pair
	for i := 0; i+1 < len(cands); i++ {
		l1, l2 := cands[i], cands[i+1]
		if !strings.HasPrefix(l1, "P") {
			continue
		}
		pf.MRZFound = true
		for len(l1) < 44 {
			l1 += "<"
		}
		for len(l2) < 44 {
			l2 += "<"
		}
		pf.DocumentType = strings.Trim(l1[0:1], "<")
		pf.IssuingCountry = strings.Trim(l1[2:5], "<")
		names := strings.SplitN(l1[5:44], "<<", 2)
		pf.Surname = nameClean(names[0])
		if len(names) > 1 {
			pf.GivenNames = nameClean(names[1])
		}
		pf.PassportNumber = strings.Trim(l2[0:9], "<")
		pf.Nationality = strings.Trim(l2[10:13], "<")
		pf.BirthDate = ymdToDate(l2[13:19])
		pf.Sex = strings.Trim(l2[20:21], "<")
		pf.ExpiryDate = ymdToDate(l2[21:27])
		pf.PersonalNumber = strings.Trim(l2[28:42], "<")
		break
	}
	return pf
}

// POST /api/v1/ocr/passport — multipart image → JSON passport fields + raw OCR text
func apiOCRPassport(c *gin.Context) {
	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(400, gin.H{"error": "image file required (field 'image')"})
		return
	}
	f, err := file.Open()
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer f.Close()
	buf := make([]byte, file.Size)
	if _, err := f.Read(buf); err != nil && file.Size > 0 {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext == "" {
		ext = ".png"
	}
	text, err := runPassportOCR(buf, ext)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"fields":   parseMRZ(text),
		"raw_text": text,
	})
}

// GET /ocr — test page to upload an image and see the OCR result
func ocrTestPage(c *gin.Context) {
	d := base("ocr", "OCR דרכונים")
	c.HTML(http.StatusOK, "layout.html", d)
}
