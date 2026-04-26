package main

import (
	"fmt"
	"html/template"
	"image/png"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"TL-linuxToolkit/swizzler" // Vérifie que ton go.mod utilise bien ce nom de module

	"github.com/klauspost/compress/zstd"
)

type PreviewData struct {
	SrcImage string
	FileName string
	SizeInfo string
}

func decompress(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	dec, err := zstd.NewReader(f)
	if err != nil {
		return nil, err
	}
	defer dec.Close()

	return io.ReadAll(dec)
}

func main() {
	cacheDir := "./previews_cache"
	os.MkdirAll(cacheDir, 0755)

	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		dirPath := r.URL.Query().Get("path")

		bhValue, _ := strconv.Atoi(r.URL.Query().Get("bh"))
		if bhValue == 0 {
			bhValue = 16
		} // Standard Tomodachi

		widthValue, _ := strconv.Atoi(r.URL.Query().Get("width"))
		if widthValue == 0 {
			widthValue = 256
		}

		offsetValue, _ := strconv.Atoi(r.URL.Query().Get("offset"))

		var previews []PreviewData

		if dirPath != "" {
			files, _ := os.ReadDir(dirPath)
			for _, f := range files {
				// FILTRE : Uniquement les fichiers canvas
				if strings.HasSuffix(f.Name(), ".canvas.zs") {
					fullPath := filepath.Join(dirPath, f.Name())
					raw, err := decompress(fullPath)
					if err != nil || len(raw) <= offsetValue {
						continue
					}

					data := raw[offsetValue:]

					// RGBA8 = 4 octets par pixel
					heightValue := len(data) / (widthValue * 4)
					if heightValue == 0 {
						heightValue = 1
					}

					img := swizzler.Deswizzle(data, widthValue, heightValue, bhValue)

					prevName := f.Name() + ".png"
					outPath := filepath.Join(cacheDir, prevName)
					out, _ := os.Create(outPath)
					png.Encode(out, img)
					out.Close()

					previews = append(previews, PreviewData{
						SrcImage: prevName,
						FileName: f.Name(),
						SizeInfo: fmt.Sprintf("%dx%d | BH:%d", widthValue, heightValue, bhValue),
					})
				}
			}
		}

		tmpl, err := template.ParseFiles("static/index.html")
		if err != nil {
			http.Error(w, "Template introuvable", 500)
			return
		}

		tmpl.Execute(w, map[string]interface{}{
			"Path":     dirPath,
			"Previews": previews,
			"BH":       bhValue,
			"Width":    widthValue,
			"Offset":   offsetValue,
		})
	})

	http.HandleFunc("/raw", func(w http.ResponseWriter, r *http.Request) {
		fileName := r.URL.Query().Get("file")
		http.ServeFile(w, r, filepath.Join(cacheDir, fileName))
	})

	fmt.Println("🎨 LTD Texture Lab : Prêt pour les .canvas.zs")
	fmt.Println("🌐 http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
