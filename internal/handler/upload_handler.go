package handler

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UploadHandler struct{}

func NewUploadHandler() *UploadHandler {
	return &UploadHandler{}
}

const maxUploadSize = 25 * 1024 * 1024 // 25 MB

var allowedExtensions = map[string]bool{
	".pdf":  true,
	".doc":  true,
	".docx": true,
	".xls":  true,
	".xlsx": true,
	".ppt":  true,
	".pptx": true,
	".png":  true,
	".jpg":  true,
	".jpeg": true,
	".webp": true,
	".gif":  true,
	".mp3":  true,
	".wav":  true,
	".ogg":  true,
	".mp4":  true,
	".mkv":  true,
	".webm": true,
}

var allowedMimePrefixesByExt = map[string][]string{
	".pdf":  {"application/pdf"},
	".doc":  {"application/msword", "application/octet-stream", "application/x-ole-storage"},
	".docx": {"application/zip", "application/vnd.openxmlformats-officedocument"},
	".xls":  {"application/vnd.ms-excel", "application/octet-stream", "application/x-ole-storage"},
	".xlsx": {"application/zip", "application/vnd.openxmlformats-officedocument"},
	".ppt":  {"application/vnd.ms-powerpoint", "application/octet-stream", "application/x-ole-storage"},
	".pptx": {"application/zip", "application/vnd.openxmlformats-officedocument"},
	".png":  {"image/png"},
	".jpg":  {"image/jpeg"},
	".jpeg": {"image/jpeg"},
	".webp": {"image/webp"},
	".gif":  {"image/gif"},
	".mp3":  {"audio/mpeg", "application/octet-stream"},
	".wav":  {"audio/wave", "audio/wav", "audio/x-wav", "application/octet-stream"},
	".ogg":  {"audio/ogg", "application/ogg", "video/ogg"},
	".mp4":  {"video/mp4", "application/octet-stream"},
	".mkv":  {"video/x-matroska", "application/octet-stream"},
	".webm": {"video/webm", "application/octet-stream"},
}

func isAllowedDetectedMime(ext, detected string) bool {
	prefixes, ok := allowedMimePrefixesByExt[ext]
	if !ok {
		return false
	}
	lower := strings.ToLower(detected)
	for _, p := range prefixes {
		if strings.HasPrefix(lower, p) {
			return true
		}
	}
	return false
}

func (h *UploadHandler) UploadFile(c *gin.Context) {
	// Enforce hard body limit beyond trusting Content-Length header
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUploadSize+1024*1024)

	if c.Request.ContentLength > maxUploadSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Ukuran file melebihi batas maksimum 25 MB"})
		return
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File tidak ditemukan atau melebihi batas ukuran 25 MB"})
		return
	}

	if fileHeader.Size > maxUploadSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Ukuran file melebihi batas maksimum 25 MB"})
		return
	}

	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	if !allowedExtensions[ext] {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Tipe file %s tidak diizinkan", ext)})
		return
	}

	src, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal membaca file unggahan"})
		return
	}
	sniffBuf := make([]byte, 512)
	n, readErr := src.Read(sniffBuf)
	_ = src.Close()
	if readErr != nil && readErr != io.EOF {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memverifikasi isi file"})
		return
	}
	detectedMime := http.DetectContentType(sniffBuf[:n])
	if !isAllowedDetectedMime(ext, detectedMime) {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Konten file (%s) tidak sesuai dengan ekstensi %s", detectedMime, ext)})
		return
	}

	uploadDir := "./uploads"
	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat direktori upload"})
		return
	}

	newFilename := fmt.Sprintf("%s%s", uuid.New().String(), ext)
	dst := filepath.Join(uploadDir, newFilename)

	if err := c.SaveUploadedFile(fileHeader, dst); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan file"})
		return
	}

	fileURL := fmt.Sprintf("/uploads/%s", newFilename)
	c.JSON(http.StatusOK, gin.H{
		"message":  "Upload berhasil",
		"url":      fileURL,
		"filename": fileHeader.Filename,
		"size":     fileHeader.Size,
	})
}

// GET /uploads/:filename (protected by AuthRequired)
func (h *UploadHandler) ServeUpload(c *gin.Context) {
	safeName := filepath.Base(c.Param("filename"))
	if safeName == "" || safeName == "." || safeName == ".." {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nama file tidak valid"})
		return
	}

	targetPath := filepath.Join("./uploads", safeName)
	info, err := os.Stat(targetPath)
	if err != nil || info.IsDir() {
		c.JSON(http.StatusNotFound, gin.H{"error": "File tidak ditemukan"})
		return
	}

	c.File(targetPath)
}
