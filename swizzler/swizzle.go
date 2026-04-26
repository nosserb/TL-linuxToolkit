package swizzler

import (
	"image"
)

// DivRoundUp calcule (n + d - 1) / d
func DivRoundUp(n, d int) int {
	return (n + d - 1) / d
}

// GobAddress calcule l'index exact d'un pixel selon la logique Nvidia/Switch
func GobAddress(x, y, widthInGobs, bytesPerElement, blockHeight int) int {
	xBytes := x * bytesPerElement

	gobAddress := (y/(8*blockHeight))*512*blockHeight*widthInGobs +
		(xBytes/64)*512*blockHeight +
		((y%(8*blockHeight))/8)*512

	xInGob := xBytes % 64
	yInGob := y % 8

	return gobAddress +
		((xInGob%64)/32)*256 +
		((yInGob%8)/2)*64 +
		((xInGob%32)/16)*32 +
		(yInGob%2)*16 +
		(xInGob % 16)
}

// Deswizzle reconstruit l'image RGBA8 à partir des données brutes
func Deswizzle(data []byte, width, height, blockHeight int) *image.RGBA {
	bpe := 4 // RGBA8 = 4 octets par pixel
	widthInGobs := DivRoundUp(width*bpe, 64)
	dest := image.NewRGBA(image.Rect(0, 0, width, height))

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			swizzledIdx := GobAddress(x, y, widthInGobs, bpe, blockHeight)
			linearIdx := (y*width + x) * bpe

			// On vérifie que l'index est bien dans les limites du fichier
			if swizzledIdx+3 < len(data) {
				dest.Pix[linearIdx] = data[swizzledIdx]
				dest.Pix[linearIdx+1] = data[swizzledIdx+1]
				dest.Pix[linearIdx+2] = data[swizzledIdx+2]
				dest.Pix[linearIdx+3] = data[swizzledIdx+3]
			}
		}
	}
	return dest
}
