package mockapi

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"

	"github.com/gin-gonic/gin"
)

type downloadPackage struct {
	Filename string `json:"filename"`
	OS       string `json:"os"`
	Arch     string `json:"arch"`
	Format   string `json:"format"`
	Version  string `json:"version"`
}

var packageName = regexp.MustCompile(`^reqmocker-([0-9]+\.[0-9]+\.[0-9]+(?:-[A-Za-z0-9.-]+)?)-(windows|linux|macos)-(amd64|arm64)(\.tar\.gz|\.zip|\.pkg|-setup\.exe)$`)

func (s *Server) packages() ([]downloadPackage, error) {
	packages := []downloadPackage{}
	entries, err := os.ReadDir(s.config.DownloadsDir)
	if os.IsNotExist(err) {
		return packages, nil
	}
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		m := packageName.FindStringSubmatch(entry.Name())
		if m == nil || !entry.Type().IsRegular() {
			continue
		}
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			continue
		}
		packages = append(packages, downloadPackage{Filename: m[0], Version: m[1], OS: m[2], Arch: m[3], Format: m[4][1:]})
	}
	return packages, nil
}

func (s *Server) listDownloads(c *gin.Context) {
	packages, err := s.packages()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Downloads unavailable"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": packages})
}

func (s *Server) download(c *gin.Context) {
	packages, err := s.packages()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Downloads unavailable"})
		return
	}
	for _, pkg := range packages {
		if pkg.Filename == c.Param("filename") {
			c.Header("Content-Type", "application/octet-stream")
			c.FileAttachment(filepath.Join(s.config.DownloadsDir, pkg.Filename), pkg.Filename)
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "Package not found"})
}
