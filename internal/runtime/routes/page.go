package routes

import (
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/pardnchiu/go-pkg/utils/msg"

	agenvoy_webui "github.com/pardnchiu/agenvoy-webui"
	"github.com/pardnchiu/agenvoy/internal/filesystem"
)

var pageOption = agenvoy_webui.Option{EnableLine: true}

func servePageFile(c *gin.Context, path string) {
	raw, err := os.ReadFile(path)
	if err != nil {
		c.String(http.StatusNotFound, err.Error())
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", agenvoy_webui.Render(raw, pageOption))
}

func readPage(name string) ([]byte, error) {
	raw, err := agenvoy_webui.FS.ReadFile(name)
	if err != nil {
		return nil, msg.Wrap(msg.Internal, "agenvoy_webui: FS.ReadFile", name, err)
	}
	return agenvoy_webui.Render(raw, pageOption), nil
}

func registPage(r *gin.Engine) gin.HandlerFunc {
	if dir := os.Getenv("AGENVOY_PAGE_DIR"); dir != "" {
		noStore := func(c *gin.Context) { c.Header("Cache-Control", "no-store") }
		path := filepath.Join(dir, "index.html")
		index := func(c *gin.Context) {
			noStore(c)
			servePageFile(c, path)
		}
		r.GET("/", index)
		for group, tabs := range PAGE_GROUPS {
			registPages(r, group, tabs, func(c *gin.Context, tab string) {
				noStore(c)
				servePageFile(c, filepath.Join(dir, group, tab+".html"))
			})
		}
		r.GET("/sw.js", func(c *gin.Context) {
			c.Header("Cache-Control", "no-cache")
			c.Data(http.StatusOK, "text/javascript; charset=utf-8", []byte(swTeardown))
		})
		r.Group("/public", noStore).Static("/", filepath.Join(dir, "public"))
		r.Static("/vendor", filesystem.VendorDir)
		return index
	}

	public, err := fs.Sub(agenvoy_webui.FS, "public")
	if err != nil {
		panic(err)
	}
	r.StaticFS("/public", http.FS(public))
	r.Static("/vendor", filesystem.VendorDir)

	raw, err := readPage("index.html")
	if err != nil {
		panic(err)
	}
	index := func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", raw)
	}
	r.GET("/", index)

	for group, tabs := range PAGE_GROUPS {
		pageRaw := make(map[string][]byte, len(tabs))
		for _, tab := range tabs {
			content, err := readPage(group + "/" + tab + ".html")
			if err != nil {
				panic(err)
			}
			pageRaw[tab] = content
		}
		registPages(r, group, tabs, func(c *gin.Context, tab string) {
			c.Data(http.StatusOK, "text/html; charset=utf-8", pageRaw[tab])
		})
	}

	sw, err := swWorker()
	if err != nil {
		panic(err)
	}
	r.GET("/sw.js", func(c *gin.Context) {
		c.Header("Cache-Control", "no-cache")
		c.Data(http.StatusOK, "text/javascript; charset=utf-8", []byte(sw))
	})
	return index
}

var PAGE_GROUPS = map[string][]string{
	"monitor":  {"usage", "history", "lessons", "details", "daemon"},
	"config":   {"model", "connector", "keychain", "system"},
	"features": {"roles", "schedule", "tools", "skills", "hooks"},
}

func registPages(r *gin.Engine, group string, tabs []string, serve func(c *gin.Context, tab string)) {
	r.GET("/"+group, func(c *gin.Context) {
		c.Redirect(http.StatusFound, "/"+group+"/"+tabs[0])
	})
	r.GET("/"+group+"/:tab", func(c *gin.Context) {
		tab := c.Param("tab")
		if !slices.Contains(tabs, tab) {
			c.Redirect(http.StatusFound, "/"+group+"/"+tabs[0])
			return
		}
		serve(c, tab)
	})
}

const swTeardown = `self.addEventListener("install", function () {
  self.skipWaiting();
});

self.addEventListener("activate", function (event) {
  event.waitUntil(
    caches
      .keys()
      .then(function (keys) {
        return Promise.all(keys.map(function (key) { return caches.delete(key); }));
      })
      .then(function () { return self.registration.unregister(); })
      .then(function () { return self.clients.matchAll({ type: "window" }); })
      .then(function (list) {
        list.forEach(function (one) { one.navigate(one.url); });
      })
  );
});
`
