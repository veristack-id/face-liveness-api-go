// Face liveness: is this a real, present person, or a photo, screen or mask?
//
// Usage: go run ./examples/liveness [-threshold 0.7] [-json] [selfie.jpg ...]
//
// With no images it checks every liveness-*.jpg sample.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/veristack-id/face-liveness-api-go/internal/exutil"
	"github.com/veristack-id/face-liveness-api-go/veristack"
)

var label = map[string]string{"live": "LIVE   ", "spoof": "SPOOF  ", "no_face": "NO FACE"}

func main() {
	threshold := flag.Float64("threshold", 0, "liveness threshold (default: the API's)")
	asJSON := flag.Bool("json", false, "print the full response")
	flag.Parse()
	vs := exutil.Client()

	files := flag.Args()
	for i, f := range files {
		files[i] = exutil.ImagePath(f, "")
	}
	if len(files) == 0 {
		files, _ = filepath.Glob(filepath.Join(exutil.SamplesDir(), "liveness-*.jpg"))
		sort.Strings(files)
	}
	var opts *veristack.Options
	if *threshold > 0 {
		opts = &veristack.Options{Threshold: veristack.Float(*threshold)}
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		exutil.Check(err)
		res, err := vs.CheckLiveness(context.Background(), veristack.ImageFromBytes(filepath.Base(file), data), opts)
		exutil.Check(err)
		if *asJSON || len(files) == 1 {
			exutil.Show("POST /face/liveness", res.Raw)
		}
		score := "  -  "
		if res.Score != nil {
			score = fmt.Sprintf("%.3f", *res.Score)
		}
		hint := ""
		if issues := veristack.CaptureIssues(res.CaptureChecks); len(issues) > 0 {
			hint = "retake? " + strings.Join(issues, ", ")
		}
		name := label[res.Decision]
		if name == "" {
			name = res.Decision
		}
		fmt.Printf("%s %s  %-26s %s\n", name, score, filepath.Base(file), hint)
	}
}
