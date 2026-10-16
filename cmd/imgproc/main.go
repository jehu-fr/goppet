// Command imgproc downscales PNG images to a maximum dimension. It is an
// optional build helper: large source art can be shrunk before being placed in
// the pack, keeping the embedded binary small.
//
//	go run ./cmd/imgproc -in placeholder -out pack -max 1024
package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/draw"
)

var (
	flagIn  = flag.String("in", "placeholder", "input directory")
	flagOut = flag.String("out", "assets", "output directory")
	flagMax = flag.Int("max", 1024, "maximum width/height in pixels")
)

func main() {
	flag.Parse()

	if err := os.MkdirAll(*flagOut, 0o755); err != nil {
		log.Fatalf("Failed to create output directory: %v", err)
	}

	files, err := os.ReadDir(*flagIn)
	if err != nil {
		log.Fatalf("Failed to read input directory: %v", err)
	}

	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(strings.ToLower(file.Name()), ".png") {
			continue
		}
		processImage(file.Name())
	}
}

func processImage(filename string) {
	inputPath := filepath.Join(*flagIn, filename)
	outputPath := filepath.Join(*flagOut, filename)

	inputFile, err := os.Open(inputPath)
	if err != nil {
		log.Printf("Failed to open %s: %v", filename, err)
		return
	}
	defer inputFile.Close()

	src, _, err := image.Decode(inputFile)
	if err != nil {
		log.Printf("Failed to decode %s: %v", filename, err)
		return
	}

	bounds := src.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	newW, newH := w, h

	if w > *flagMax || h > *flagMax {
		ratio := float64(w) / float64(h)
		if w > h {
			newW = *flagMax
			newH = int(float64(*flagMax) / ratio)
		} else {
			newH = *flagMax
			newW = int(float64(*flagMax) * ratio)
		}
	}

	dst := image.NewRGBA(image.Rect(0, 0, newW, newH))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)

	outputFile, err := os.Create(outputPath)
	if err != nil {
		log.Printf("Failed to create output file %s: %v", outputPath, err)
		return
	}
	defer outputFile.Close()

	encoder := png.Encoder{CompressionLevel: png.BestCompression}
	if err := encoder.Encode(outputFile, dst); err != nil {
		log.Printf("Failed to encode %s: %v", filename, err)
		return
	}

	fmt.Printf("Processed %s: %dx%d -> %dx%d\n", filename, w, h, newW, newH)
}
