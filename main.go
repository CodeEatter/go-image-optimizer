package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	"image/jpeg"
	_ "image/jpeg"
	"image/png"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/gen2brain/webp"
)

type outFormat string

const (
	fmtWebP outFormat = "webp"
	fmtJPG  outFormat = "jpg"
	fmtPNG  outFormat = "png"
)

var (
	flagOutFmt    = flag.String("out", "webp", "출력 포맷: webp | jpg | png")
	flagQuality   = flag.Int("q", 85, "품질 (JPG/WEBP: 0-100, PNG에는 적용되지 않음)")
	flagLossless  = flag.Bool("lossless", false, "WebP 무손실 인코딩")
	flagMethod    = flag.Int("method", 4, "WebP 인코딩 방법(0~6)")
	flagPNGLevel  = flag.String("png-level", "default", "PNG 압축: fastest|default|best")
	flagBG        = flag.String("bg", "#ffffff", "JPG 변환 시 투명 배경색(hex RGB)")
	flagOutDir    = flag.String("outdir", "out", "출력 디렉터리")
	flagJobs      = flag.Int("jobs", 0, "동시 처리 개수(0=CPU 코어 수)")
	flagOverwrite = flag.Bool("overwrite", true, "기존 파일 덮어쓰기")
)

type jsonResult struct {
	Status bool   `json:"status"`
	File   string `json:"file,omitempty"`
	Error  string `json:"error,omitempty"`
}

func main() {
	flag.Parse()

	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)

	if flag.NArg() == 0 {
		_ = enc.Encode(jsonResult{Status: false, Error: "사용법: imgcvt [옵션] <파일/디렉터리...>"})
		os.Exit(2)
	}

	if err := os.MkdirAll(*flagOutDir, 0o755); err != nil {
		_ = enc.Encode(jsonResult{Status: false, Error: err.Error()})
		os.Exit(1)
	}

	files := collectInputs(flag.Args())
	if len(files) == 0 {
		_ = enc.Encode(jsonResult{Status: false, Error: "처리할 이미지가 없습니다"})
		os.Exit(1)
	}

	jobs := *flagJobs
	if jobs <= 0 {
		jobs = 4 // 필요하면 runtime.NumCPU()로 교체
	}

	process(files, jobs, enc)
}

func collectInputs(args []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, a := range args {
		matches, _ := filepath.Glob(a)
		if len(matches) == 0 {
			matches = []string{a}
		}
		for _, p := range matches {
			info, err := os.Stat(p)
			if err != nil {
				continue
			}
			if info.IsDir() {
				filepath.WalkDir(p, func(path string, d os.DirEntry, err error) error {
					if err != nil || d.IsDir() {
						return nil
					}
					if isCandidate(path) && !seen[path] {
						out = append(out, path)
						seen[path] = true
					}
					return nil
				})
			} else {
				if isCandidate(p) && !seen[p] {
					out = append(out, p)
					seen[p] = true
				}
			}
		}
	}
	return out
}

func isCandidate(p string) bool {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".jpg", ".jpeg", ".png":
		return true
	default:
		return false
	}
}

func process(files []string, workers int, enc *json.Encoder) {
	type task struct{ in string }
	type result struct {
		out string
		err error
	}

	tch := make(chan task)
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for t := range tch {
				out, _, _, err := convertOne(t.in)
				if err != nil {
					_ = enc.Encode(jsonResult{Status: false, Error: err.Error()})
					continue
				}
				_ = enc.Encode(jsonResult{Status: true, File: out})
			}
		}()
	}

	go func() {
		for _, f := range files {
			tch <- task{in: f}
		}
		close(tch)
	}()

	wg.Wait()
}

func convertOne(inPath string) (outPath string, inSize, outSize int64, err error) {
	fin, err := os.Open(inPath)
	if err != nil {
		return "", 0, 0, err
	}
	defer fin.Close()

	img, _, err := image.Decode(fin)
	if err != nil {
		return "", 0, 0, fmt.Errorf("디코딩 실패(%s): %w", filepath.Base(inPath), err)
	}

	inInfo, _ := fin.Stat()
	if inInfo != nil {
		inSize = inInfo.Size()
	}

	base := strings.TrimSuffix(filepath.Base(inPath), filepath.Ext(inPath))
	var ext string
	switch outFormat(strings.ToLower(*flagOutFmt)) {
	case fmtWebP:
		ext = ".webp"
	case fmtJPG:
		ext = ".jpg"
	case fmtPNG:
		ext = ".png"
	default:
		return "", 0, 0, fmt.Errorf("알 수 없는 출력 포맷: %s", *flagOutFmt)
	}
	outPath = filepath.Join(*flagOutDir, base+ext)

	if !*flagOverwrite {
		if _, err := os.Stat(outPath); err == nil {
			// 이미 존재하면 성공으로 간주
			return outPath, inSize, inSize, nil
		}
	}

	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return "", 0, 0, err
	}

	fout, err := os.Create(outPath)
	if err != nil {
		return "", 0, 0, err
	}
	bw := bufio.NewWriter(fout)

	switch outFormat(strings.ToLower(*flagOutFmt)) {
	case fmtWebP:
		opts := webp.Options{
			Lossless: *flagLossless,
			Quality:  clamp(*flagQuality, 0, 100),
			Method:   clamp(*flagMethod, 0, 6),
			Exact:    false,
		}
		err = webp.Encode(bw, img, opts)

	case fmtJPG:
		img = flattenIfAlpha(img, mustParseHex(*flagBG))
		err = jpeg.Encode(bw, img, &jpeg.Options{Quality: clamp(*flagQuality, 1, 100)})

	case fmtPNG:
		level := png.DefaultCompression
		switch strings.ToLower(*flagPNGLevel) {
		case "fastest":
			level = png.BestSpeed
		case "best":
			level = png.BestCompression
		}
		enc := png.Encoder{CompressionLevel: level}
		err = enc.Encode(bw, img)
	}

	if err != nil {
		_ = fout.Close()
		_ = os.Remove(outPath)
		return "", 0, 0, err
	}
	_ = bw.Flush()
	_ = fout.Close()

	outInfo, _ := os.Stat(outPath)
	if outInfo != nil {
		outSize = outInfo.Size()
	}
	_ = inSize
	_ = outSize
	return outPath, inSize, outSize, nil
}

func flattenIfAlpha(src image.Image, bg color.Color) image.Image {
	if !hasAlpha(src) {
		return src
	}
	b := src.Bounds()
	dst := image.NewRGBA(b)
	draw.Draw(dst, b, &image.Uniform{C: bg}, image.Point{}, draw.Src)
	draw.Draw(dst, b, src, b.Min, draw.Over)
	return dst
}

func hasAlpha(img image.Image) bool {
	switch img.(type) {
	case *image.NRGBA, *image.NRGBA64, *image.RGBA, *image.RGBA64, *image.Alpha:
		return true
	default:
		// Fallback: check if the color model is color.AlphaModel or color.Alpha16Model
		cm := img.ColorModel()
		return cm == color.AlphaModel || cm == color.Alpha16Model
	}
}
func mustParseHex(s string) color.RGBA {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) != 6 {
		return color.RGBA{R: 255, G: 255, B: 255, A: 255}
	}
	var r, g, b uint8
	fmt.Sscanf(s, "%02x%02x%02x", &r, &g, &b)
	return color.RGBA{R: r, G: g, B: b, A: 255}
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
