// Учебный статический сервер для лабораторной 1. Запуск: go run .   (откройте http://localhost:3000)
// Сервер НАМЕРЕННО настроен плохо: нет сжатия, нет кеширования, сторонний скрипт отдаётся медленно.
// В задании вы будете это исправлять (см. ASSIGNMENT-1-frontend.md).
package main

import (
	"log"
	"net/http"
	"strings"
	"time"
	"compress/gzip"
 	"path"
)

func main() {
 files := http.FileServer(http.Dir("public"))

 handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
  if strings.HasPrefix(r.URL.Path, "/thirdparty/") {
   time.Sleep(1 * time.Second)
  }

  ext := strings.ToLower(path.Ext(r.URL.Path))

  if ext == ".html" || ext == "" {
   w.Header().Set("Cache-Control", "no-cache")
  } else {
   w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
  }

  w.Header().Add("Vary", "Accept-Encoding")

  compressible := map[string]bool{
   ".html": true,
   ".css":  true,
   ".js":   true,
   ".svg":  true,
   ".json": true,
  }

  acceptsGzip := strings.Contains(r.Header.Get("Accept-Encoding"), "gzip")

  if acceptsGzip && compressible[ext] && r.Method != http.MethodHead {
   w.Header().Set("Content-Encoding", "gzip")
   w.Header().Del("Content-Length")

   gz := gzip.NewWriter(w)
   defer gz.Close()

   files.ServeHTTP(gzipResponseWriter{Writer: gz, ResponseWriter: w}, r)
   return
  }

  files.ServeHTTP(w, r)
 })

 log.Println("сайт: http://localhost:3000")
 log.Fatal(http.ListenAndServe(":3000", handler))
}

type gzipResponseWriter struct {
 http.ResponseWriter
 Writer *gzip.Writer
}

func (w gzipResponseWriter) Write(b []byte) (int, error) {
 return w.Writer.Write(b)
}