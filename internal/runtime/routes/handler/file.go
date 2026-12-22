package handler

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"

	go_pkg_filesystem "github.com/pardnchiu/go-pkg/filesystem"
	go_pkg_filesystem_reader "github.com/pardnchiu/go-pkg/filesystem/reader"

	"github.com/pardnchiu/agenvoy/internal/filesystem"
	toolsfile "github.com/pardnchiu/agenvoy/internal/tools/file"
)

func resolveFilePath(raw string) (string, int, error) {
	absPath, code, err := resolveOpenPath(raw)
	if err != nil {
		return "", code, err
	}
	if filesystem.IsSensitivePath(absPath) {
		return "", http.StatusForbidden, os.ErrPermission
	}
	return absPath, 0, nil
}

func resolveOpenPath(raw string) (string, int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", http.StatusBadRequest, os.ErrInvalid
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", http.StatusInternalServerError, err
	}
	absPath, err := go_pkg_filesystem.AbsPath(home, raw, go_pkg_filesystem.AbsPathOption{HomeOnly: true})
	if err != nil {
		return "", http.StatusForbidden, err
	}
	if filesystem.IsDeniedPath(absPath) {
		return "", http.StatusForbidden, os.ErrPermission
	}
	return absPath, 0, nil
}

func GetFile() gin.HandlerFunc {
	return func(c *gin.Context) {
		absPath, code, err := resolveFilePath(c.Query("path"))
		if err != nil {
			c.JSON(code, gin.H{"error": err.Error()})
			return
		}

		info, err := os.Stat(absPath)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if info.IsDir() {
			c.JSON(http.StatusBadRequest, gin.H{"error": "path is a directory"})
			return
		}

		c.Header("Content-Security-Policy", "sandbox allow-scripts allow-popups allow-popups-to-escape-sandbox; frame-ancestors 'self'")
		c.File(absPath)
	}
}

func OpenFile() gin.HandlerFunc {
	return func(c *gin.Context) {
		absPath, code, err := resolveOpenPath(c.Query("path"))
		if err != nil {
			c.JSON(code, gin.H{"error": err.Error()})
			return
		}
		reveal := c.Query("reveal") == "true" || filesystem.IsSensitivePath(absPath)
		if reveal && !go_pkg_filesystem_reader.IsDir(absPath) {
			absPath = filepath.Dir(absPath)
		}
		result, err := toolsfile.OpenFile(c.Request.Context(), "", "", absPath)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"result": result})
	}
}
