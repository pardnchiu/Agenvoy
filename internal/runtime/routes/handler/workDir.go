package handler

import (
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"

	go_pkg_filesystem "github.com/pardnchiu/go-pkg/filesystem"
	go_pkg_filesystem_reader "github.com/pardnchiu/go-pkg/filesystem/reader"

	"github.com/pardnchiu/agenvoy/configs"
	"github.com/pardnchiu/agenvoy/internal/app"
	"github.com/pardnchiu/agenvoy/internal/filesystem"
	"github.com/pardnchiu/go-pkg/utils/msg"
)

var hiddenHomeFolders = func() []string {
	var list []string
	if err := json.Unmarshal(configs.HiddenHomeFolder, &list); err != nil {
		panic(msg.Wrap(msg.Internal, "json: Unmarshal", "embedded hidden_home_folder", err))
	}
	return list
}()

type workDirEntry struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

func CheckWorkDir() gin.HandlerFunc {
	return func(c *gin.Context) {
		resolved, err := app.ResolveWorkDir(c.Query("path"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"path": resolved})
	}
}

func ListWorkDir() gin.HandlerFunc {
	return func(c *gin.Context) {
		home, err := filesystem.RealHome()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": msg.Trace("os: UserHomeDir", "", err).Error()})
			return
		}

		raw := strings.TrimSpace(c.Query("path"))
		dir := home
		if raw != "" && raw != "/" {
			dir, err = go_pkg_filesystem.AbsPath(home, raw, go_pkg_filesystem.AbsPathOption{})
		}
		if err != nil || !isListable(home, dir) {
			c.JSON(http.StatusForbidden, gin.H{"error": msg.New(msg.Denied, "path", "%q is not a listable folder under $HOME", raw).Error()})
			return
		}
		if !go_pkg_filesystem_reader.Exists(dir) {
			c.JSON(http.StatusNotFound, gin.H{"error": msg.New(msg.NotFound, "path", "%q", raw).Error()})
			return
		}
		if !go_pkg_filesystem_reader.IsDir(dir) {
			c.JSON(http.StatusBadRequest, gin.H{"error": msg.New(msg.Invalid, "path", "%q: not a directory", raw).Error()})
			return
		}

		dirs, err := go_pkg_filesystem_reader.ListDirs(dir)
		if errors.Is(err, fs.ErrPermission) {
			c.JSON(http.StatusForbidden, gin.H{"error": msg.New(msg.Denied, "path", "%q: %w", raw, err).Error()})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": msg.Trace("go_pkg_filesystem_reader: ListDirs", raw, err).Error()})
			return
		}

		list := make([]workDirEntry, 0, len(dirs))
		for _, one := range dirs {
			if strings.HasPrefix(one.Name, ".") || (dir == home && slices.Contains(hiddenHomeFolders, one.Name)) {
				continue
			}
			real, err := go_pkg_filesystem.RealPath(one.Path)
			if err != nil || !isListable(home, real) {
				continue
			}
			list = append(list, workDirEntry{Type: "folder", Name: one.Name})
		}
		c.JSON(http.StatusOK, list)
	}
}

func isListable(home, realPath string) bool {
	return filesystem.IsWithin(home, realPath) && !filesystem.IsDeniedPath(realPath) && !filesystem.IsSensitivePath(realPath)
}
