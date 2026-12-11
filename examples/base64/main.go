// Send the selfie as base64 in a JSON body instead of a file upload. Handy when the image
// already lives in memory or arrives from a browser or mobile app as a string.
//
// Usage: go run ./examples/base64 [selfie.jpg]
package main

import (
	"context"
	"flag"

	"github.com/veristack-id/face-liveness-api-go/internal/exutil"
)

func main() {
	flag.Parse()
	vs := exutil.Client()
	img := exutil.Image(flag.Arg(0), "liveness-live-1.jpg")
	res, err := vs.CheckLivenessBase64(context.Background(), img.Base64(), nil)
	exutil.Check(err)
	exutil.Show("POST /face/liveness (JSON)", res.Raw)
}
