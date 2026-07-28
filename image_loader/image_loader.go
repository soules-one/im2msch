package imageloader

import (
	"fmt"
	"im2mlog/common"
	"im2mlog/drawtree"
	"image"
	"image/png"
	"os"
	"sort"

	"golang.org/x/image/draw"
)

func BuildTopPalette(img [][]common.Pixel, maxColors int) []common.Pixel {
	if maxColors <= 0 {
		return nil
	}

	counts := make(map[common.Pixel]int)
	for y := range img {
		for x := range img[y] {
			counts[img[y][x]]++
		}
	}

	items := make([]common.ColorCount, 0, len(counts))
	for p, c := range counts {
		items = append(items, common.ColorCount{P: p, C: c})
	}

	if len(items) <= maxColors {
		palette := make([]common.Pixel, 0, len(items))
		for _, item := range items {
			palette = append(palette, item.P)
		}
		return palette
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].C > items[j].C
	})
	centroids := make([]common.Pixel, maxColors)
	for i := 0; i < maxColors; i++ {
		centroids[i] = items[i].P
	}

	for iter := 0; iter < 10; iter++ {
		sums := make([][4]int, maxColors)
		clusterCounts := make([]int, maxColors)

		for p, count := range counts {
			bestIdx := 0
			bestDist := common.ColorDistanceSq(p, centroids[0])
			for i := 1; i < maxColors; i++ {
				d := common.ColorDistanceSq(p, centroids[i])
				if d < bestDist {
					bestDist = d
					bestIdx = i
				}
			}
			sums[bestIdx][0] += int(p[0]) * count
			sums[bestIdx][1] += int(p[1]) * count
			sums[bestIdx][2] += int(p[2]) * count
			sums[bestIdx][3] += int(p[3]) * count
			clusterCounts[bestIdx] += count
		}

		changed := false
		for i := 0; i < maxColors; i++ {
			if clusterCounts[i] == 0 {
				continue
			}
			newP := common.Pixel{
				uint8(sums[i][0] / clusterCounts[i]),
				uint8(sums[i][1] / clusterCounts[i]),
				uint8(sums[i][2] / clusterCounts[i]),
				uint8(sums[i][3] / clusterCounts[i]),
			}
			if !newP.IsEqual(centroids[i]) {
				centroids[i] = newP
				changed = true
			}
		}

		if !changed {
			break
		}
	}

	return centroids
}

func NearestColor(p common.Pixel, palette []common.Pixel) common.Pixel {
	if len(palette) == 0 {
		return p
	}

	best := palette[0]
	bestDist := common.ColorDistanceSq(p, best)

	for i := 1; i < len(palette); i++ {
		d := common.ColorDistanceSq(p, palette[i])
		if d < bestDist {
			bestDist = d
			best = palette[i]
		}
	}

	return best
}

func ApplyPalette(img [][]common.Pixel, palette []common.Pixel) {
	if len(palette) == 0 {
		return
	}

	cache := make(map[common.Pixel]common.Pixel)

	for y := range img {
		for x := range img[y] {
			p := img[y][x]

			if v, ok := cache[p]; ok {
				img[y][x] = v
				continue
			}

			nc := NearestColor(p, palette)
			cache[p] = nc
			img[y][x] = nc
		}
	}
}

func LoadAsRGBA(filePath string, w, h int) ([][]common.Pixel, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	img, format, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	fmt.Println("Format:", format)

	rgba := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(rgba, rgba.Bounds(), img, img.Bounds(), draw.Over, nil)

	width := rgba.Bounds().Dx()
	height := rgba.Bounds().Dy()
	res := make([][]common.Pixel, height)

	for y := 0; y < height; y++ {
		res[y] = make([]common.Pixel, width)
		for x := 0; x < width; x++ {
			idx := y*rgba.Stride + x*4
			r := rgba.Pix[idx]
			g := rgba.Pix[idx+1]
			b := rgba.Pix[idx+2]
			a := rgba.Pix[idx+3]

			if a == 0 {
				// fully trasparent pixel is changed to black
				res[y][x] = common.Pixel{0, 0, 0, 255}
			} else {
				// semi transparent pixel losses transparency (A:255)
				res[y][x] = common.Pixel{r, g, b, 255}
			}

			if common.PaletteStep > 1 {
				res[y][x] = QuantizePixel(res[y][x], common.PaletteStep)
			}
		}
	}

	return res, nil
}

func QuantizeChannel(v uint8, step int) uint8 {
	if step <= 1 {
		return v
	}

	x := int(v)
	q := ((x + step/2) / step) * step

	if q < 0 {
		q = 0
	}
	if q > 255 {
		q = 255
	}

	return uint8(q)
}

func QuantizePixel(p common.Pixel, step int) common.Pixel {
	if step <= 1 {
		return p
	}

	return common.Pixel{
		QuantizeChannel(p[0], step),
		QuantizeChannel(p[1], step),
		QuantizeChannel(p[2], step),
		p[3],
	}
}

func SaveDrawPartsAsPNG(parts [][]*drawtree.DrawNode, filepath string, w, h int) error {
	img := image.NewRGBA(image.Rect(0, 0, w, h))

	drawNode := func(n *drawtree.DrawNode) {
		if n == nil {
			return
		}

		for yy := n.Y; yy < n.Y+n.H; yy++ {
			if yy < 0 || yy >= h {
				continue
			}

			for xx := n.X; xx < n.X+n.W; xx++ {
				if xx < 0 || xx >= w {
					continue
				}

				idx := yy*img.Stride + xx*4

				img.Pix[idx+0] = n.P[0]
				img.Pix[idx+1] = n.P[1]
				img.Pix[idx+2] = n.P[2]
				img.Pix[idx+3] = n.P[3]
			}
		}
	}

	for _, part := range parts {
		for _, n := range part {
			drawNode(n)
		}
	}

	file, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer file.Close()

	return png.Encode(file, img)
}
