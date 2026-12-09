// A selfie gate for your onboarding flow: accept, ask for a retake, or reject.
// A poor capture (dark, eyes closed, face covered) is a retake, not a rejection, so genuine
// people are not turned away by a bad photo.
//
// Usage: go run ./examples/gate [selfie.jpg ...]   (default: every liveness-*.jpg sample)
package main

import (
	"context"
	"flag"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/veristack-ai/face-liveness-api-go/internal/exutil"
	"github.com/veristack-ai/face-liveness-api-go/veristack"
)

func main() {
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
	for _, file := range files {
		res, err := vs.CheckLiveness(context.Background(), exutil.Image(file, ""), nil)
		exutil.Check(err)
		outcome, reason := veristack.Gate(res)
		fmt.Printf("%-7s %-26s %s\n", strings.ToUpper(outcome), filepath.Base(file), reason)
	}
}
