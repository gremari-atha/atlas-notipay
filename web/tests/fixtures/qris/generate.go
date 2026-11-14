//go:build ignore

// Run from the repository root: go run web/tests/fixtures/qris/generate.go
package main

import (
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"os"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/qr"
)

const payload = "00020101021126330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0163045A50"
const directory = "web/tests/fixtures/qris/"

func main() {
	valid := symbol(payload)
	writePNG("valid.png", valid)
	f, err := os.Create(directory + "valid.jpg")
	check(err)
	check(jpeg.Encode(f, valid, &jpeg.Options{Quality: 90}))
	check(f.Close())
	writePNG("invalid-crc.png", symbol(payload[:len(payload)-4]+"0000"))
	writePNG("dynamic.png", symbol("00020101021226330016ID.CO.SHOPEE.WWW01091234567895204581253033605802ID5910TOKO ATLAS6007JAKARTA61051234562130709OUTLET-0163041AB9"))
	writePNG("malformed.png", symbol("not a QRIS payload"))
	writePNG("no-qr.png", white(570, 570))
	writePNG("oversized-dimensions.png", white(4001, 4000))
	pair := white(1140, 570)
	draw.Draw(pair, valid.Bounds(), valid, image.Point{}, draw.Src)
	draw.Draw(pair, image.Rect(570, 0, 1140, 570), symbol("not a QRIS payload"), image.Point{}, draw.Src)
	writePNG("ambiguous.png", pair)
}

func symbol(text string) image.Image {
	code, err := qr.Encode(text, qr.M, qr.Auto)
	check(err)
	code, err = barcode.Scale(code, 490, 490)
	check(err)
	canvas := white(570, 570)
	draw.Draw(canvas, image.Rect(40, 40, 530, 530), code, image.Point{}, draw.Src)
	return canvas
}

func white(width, height int) *image.RGBA {
	canvas := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(canvas, canvas.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	return canvas
}

func writePNG(name string, canvas image.Image) {
	f, err := os.Create(directory + name)
	check(err)
	check(png.Encode(f, canvas))
	check(f.Close())
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}
