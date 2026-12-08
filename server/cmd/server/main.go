package main

import (
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"qingzhou/server/internal/handler"
	"qingzhou/server/internal/storage"
	"qingzhou/server/internal/webdist"
	"strings"

	"github.com/gin-gonic/gin"
)

func main() {
	// Storage directory
	dataDir := "./storage"
	_ = os.MkdirAll(dataDir, 0755)
	uploadDir := filepath.Join(dataDir, "uploads")
	_ = os.MkdirAll(uploadDir, 0755)

	dbPath := filepath.Join(dataDir, "qingzhou.db")
	store, err := storage.NewStorage(dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	h := handler.NewHandler(store, uploadDir)

	r := gin.Default()

	// Security headers + CORS
	r.Use(func(c *gin.Context) {
		// CORS: wildcard origin for self-hosted single-user platform
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		// Security headers
		c.Writer.Header().Set("X-Content-Type-Options", "nosniff")
		c.Writer.Header().Set("X-Frame-Options", "DENY")
		c.Writer.Header().Set("Referrer-Policy", "no-referrer")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	})

	// Static route for avatars and card images
	r.Static("/uploads", uploadDir)

	// API Routes
	h.RegisterRoutes(r)

	// Serve Frontend Static Distribution: Disk first (for local live dev), embedded fallback (for standalone single binary)
	webDistPaths := []string{"./web/dist", "../web/dist"}
	var webDist string
	for _, p := range webDistPaths {
		if info, err := os.Stat(p); err == nil && info.IsDir() {
			webDist = p
			break
		}
	}

	if webDist != "" {
		r.Static("/assets", filepath.Join(webDist, "assets"))
		r.NoRoute(func(c *gin.Context) {
			path := c.Request.URL.Path
			if strings.HasPrefix(path, "/api") || strings.HasPrefix(path, "/uploads") {
				c.JSON(http.StatusNotFound, gin.H{"error": "Not Found"})
				return
			}
			c.File(filepath.Join(webDist, "index.html"))
		})
		log.Printf("📦 Serving Web UI from local disk: %s", webDist)
	} else if httpFS, rawFS, ok := webdist.GetFS(); ok {
		fileServer := http.FileServer(httpFS)
		r.NoRoute(func(c *gin.Context) {
			path := c.Request.URL.Path
			if strings.HasPrefix(path, "/api") || strings.HasPrefix(path, "/uploads") {
				c.JSON(http.StatusNotFound, gin.H{"error": "Not Found"})
				return
			}

			cleanPath := strings.TrimPrefix(path, "/")
			// reject path traversal attempts
			if strings.Contains(cleanPath, "..") {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid path"})
				return
			}
			cleanPath = filepath.Clean("/" + cleanPath)
			if cleanPath != "" {
				if f, err := rawFS.Open(cleanPath); err == nil {
					_ = f.Close()
					fileServer.ServeHTTP(c.Writer, c.Request)
					return
				}
			}

			indexFile, err := rawFS.Open("index.html")
			if err != nil {
				c.String(http.StatusNotFound, "index.html not found in embedded frontend")
				return
			}
			defer indexFile.Close()

			stat, _ := indexFile.Stat()
			http.ServeContent(c.Writer, c.Request, "index.html", stat.ModTime(), indexFile.(io.ReadSeeker))
		})
		log.Printf("📦 Serving Web UI from embedded single binary distribution")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🚀 Qingzhou RP Engine Server listening on port %s ...", port)
	log.Printf("🔗 Visit http://localhost:%s in your browser", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Server startup failed: %v", err)
	}
}
