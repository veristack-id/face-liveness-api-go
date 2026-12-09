# Face liveness detection API client for Go: stop photo, screen replay and mask spoofs in selfies

![Go 1.22+](https://img.shields.io/badge/go-%3E%3D1.22-00ADD8?logo=go&logoColor=white)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)
[![API docs](https://img.shields.io/badge/docs-veristack.id-155737)](https://veristack.id/docs?utm_source=github&utm_medium=readme&utm_campaign=face-liveness-api-go&utm_content=badge#face-liveness)

[![Sign in with GitHub to get a free API key](https://img.shields.io/badge/Free%20API%20key-Sign%20in%20with%20GitHub%20%E2%86%92-155737?style=for-the-badge&logo=github&logoColor=white)](https://veristack.id/api/v1/auth/github?source=gh-facelive-go&next=/account)

**New to Veristack?** [Sign in with GitHub](https://veristack.id/api/v1/auth/github?source=gh-facelive-go&next=/account) and your API key and free starting balance are ready in your account.

Go 1.22+ client and runnable examples for the [Veristack face liveness API](https://veristack.id/apis/face-liveness?utm_source=github&utm_medium=readme&utm_campaign=face-liveness-api-go&utm_content=intro), built on the standard library (`net/http`, no dependencies). A local browser demo is included. `CheckLiveness()` tells a live, physically present person from a printed photo, a screen replay or a mask, and the capture report lets you ask for a retake instead of turning away a genuine person with a poor photo.

Looking for another language? See [face-liveness-api-javascript](https://github.com/veristack-ai/face-liveness-api-javascript), [face-liveness-api-python](https://github.com/veristack-ai/face-liveness-api-python) and [face-liveness-api-ruby](https://github.com/veristack-ai/face-liveness-api-ruby).

**[API reference](https://veristack.id/docs?utm_source=github&utm_medium=readme&utm_campaign=face-liveness-api-go&utm_content=quicklinks#face-liveness)** |
**[Try it in the browser](https://veristack.id/playground?utm_source=github&utm_medium=readme&utm_campaign=face-liveness-api-go&utm_content=quicklinks)** |
**[Product page](https://veristack.id/apis/face-liveness?utm_source=github&utm_medium=readme&utm_campaign=face-liveness-api-go&utm_content=quicklinks)**

| Endpoint | What it does | Client method |
|---|---|---|
| `POST /face/liveness` | Tells a live person from a printed photo, screen replay or mask, with a score and a capture report | `CheckLiveness()`, `CheckLivenessBase64()` |

## Setup

Go 1.22+ and no dependencies. Get your API key from your [Veristack account](https://veristack.id/api/v1/auth/github?source=gh-facelive-go&next=/account) (sign in with GitHub), then set it in `.env`.

```bash
cp .env.example .env     # set VERISTACK_API_KEY
```

## Command-line examples

With no arguments, each example uses the images in `samples/`.

Go's `flag` package expects flags before file names, for example `go run ./examples/liveness -threshold 0.8 selfie.jpg`.

```bash
go run ./examples/liveness                                # checks every liveness-*.jpg sample
go run ./examples/liveness -threshold 0.8 -json selfie.jpg  # your own selfie

go run ./examples/gate                                    # accept, retake or reject for each sample
go run ./examples/gate selfie.jpg                         # one selfie

go run ./examples/base64 selfie.jpg                       # same call, image sent as base64 JSON
```

## Browser demo

The demo runs with your own key. If you do not have one yet, you can [get a free API key by signing in with GitHub](https://veristack.id/api/v1/auth/github?source=gh-facelive-go&next=/account).

```bash
go run ./web                   # http://localhost:3052
```

Pick a selfie (or click one of the sample photos) and optionally move the threshold slider. The page shows the decision, the score and the capture report (facing the camera, covered face, eyes closed, mouth open, small face, quality, lighting).

The browser only talks to `web/server.go`, which adds `X-API-Key` and forwards only `/face/liveness`. The key never reaches the browser.

## Using the client

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/veristack-ai/face-liveness-api-go/veristack"
)

func main() {
	ctx := context.Background()
	vs, _ := veristack.New(os.Getenv("VERISTACK_API_KEY"))

	img, _ := veristack.ImageFromFile("selfie.jpg")

	res, _ := vs.CheckLiveness(ctx, img, nil)
	fmt.Println(res.Decision)                                // "live", "spoof" or "no_face"
	fmt.Println(veristack.CaptureIssues(res.CaptureChecks)) // e.g. [move closer]

	outcome, reason := veristack.Gate(res) // "accept", "retake" or "reject"
	fmt.Println(outcome, reason)
}
```

Errors are `*veristack.Error` values with `Status`, `Code`, `Message` and `RequestID`; use `errors.As` to read them. The snippet skips error handling to stay short.

## Reading the results

- The result has a `decision` (`live`, `spoof` or `no_face`), a `score` from 0 to 1, the `policy` that was applied (`threshold` and its `source`: `vendor_default`, `configured` or `request`) and `warnings`.
- `capture_checks` can be `null`. When it reports a poor capture (facing away, face covered, eyes closed, face too small, low quality, bad lighting), ask for a new selfie instead of rejecting the person. `Gate()` does this for you.
- A photo without a face is not an error: you get `200` with `decision: "no_face"`.
- The default threshold (0.7) is not calibrated for your traffic. Pass your own `threshold` once you have test data.
- Liveness checks a single image. To also check that the selfie matches the photo on an ID, see the [face recognition examples](https://github.com/veristack-ai/face-recognition-api-go) or `POST /verify`.
- Errors look like `{"error": {"code", "message"}, "request_id"}`. `401` means a bad key, `402` a balance that is too low and `503` an engine that can't serve the request right now. Quote the `request_id` if you contact support.

The `liveness-*.jpg` sample images come from the playground on veristack.id. See `samples/ATTRIBUTION.txt`.

## FAQ

**How do I detect a spoofed selfie in Go?**  
Call `vs.CheckLiveness(ctx, img, nil)` and read `Decision`. `spoof` means the image looks like a photo, screen replay or mask. `Gate()` turns it into accept, retake or reject.

**Why is a good selfie sometimes rejected?**  
A dark, blurry or off-angle photo can look like a spoof. Check `capture_checks` and ask for a retake before you reject. `CaptureIssues` lists the reasons in plain words.

**Does liveness also match the face to an ID?**  
No. It only checks that a real person is present. Matching is a separate call, `POST /face/compare`, or use `POST /verify` to run both with the ID in one request.

## Learn more

- [Product page](https://veristack.id/apis/face-liveness?utm_source=github&utm_medium=readme&utm_campaign=face-liveness-api-go&utm_content=learn-more)
- [KYC onboarding use case](https://veristack.id/use-cases/kyc-onboarding?utm_source=github&utm_medium=readme&utm_campaign=face-liveness-api-go&utm_content=learn-more)
- [API reference](https://veristack.id/docs?utm_source=github&utm_medium=readme&utm_campaign=face-liveness-api-go&utm_content=learn-more#face-liveness)
- [Pricing](https://veristack.id/pricing?utm_source=github&utm_medium=readme&utm_campaign=face-liveness-api-go&utm_content=learn-more)

## Other Veristack examples

| API | JavaScript | Python | Go | Ruby |
|---|---|---|---|---|
| Face recognition | [JavaScript](https://github.com/veristack-ai/face-recognition-api-javascript) | [Python](https://github.com/veristack-ai/face-recognition-api-python) | [Go](https://github.com/veristack-ai/face-recognition-api-go) | [Ruby](https://github.com/veristack-ai/face-recognition-api-ruby) |
| Face liveness | [JavaScript](https://github.com/veristack-ai/face-liveness-api-javascript) | [Python](https://github.com/veristack-ai/face-liveness-api-python) | **this repo** | [Ruby](https://github.com/veristack-ai/face-liveness-api-ruby) |
| ID document verification | [JavaScript](https://github.com/veristack-ai/id-document-verification-api-javascript) | [Python](https://github.com/veristack-ai/id-document-verification-api-python) | [Go](https://github.com/veristack-ai/id-document-verification-api-go) | [Ruby](https://github.com/veristack-ai/id-document-verification-api-ruby) |
| Document liveness | [JavaScript](https://github.com/veristack-ai/document-liveness-api-javascript) | [Python](https://github.com/veristack-ai/document-liveness-api-python) | [Go](https://github.com/veristack-ai/document-liveness-api-go) | [Ruby](https://github.com/veristack-ai/document-liveness-api-ruby) |
| Synthetic test documents | [JavaScript](https://github.com/veristack-ai/synthetic-test-documents-api-javascript) | [Python](https://github.com/veristack-ai/synthetic-test-documents-api-python) | [Go](https://github.com/veristack-ai/synthetic-test-documents-api-go) | [Ruby](https://github.com/veristack-ai/synthetic-test-documents-api-ruby) |

## About Veristack

[Veristack](https://veristack.id/?utm_source=github&utm_medium=readme&utm_campaign=face-liveness-api-go&utm_content=about) provides developer APIs for face recognition, face liveness,
ID document verification, document liveness and synthetic test documents, all behind one API key.
Questions or integration help: [veristack.id](https://veristack.id/?utm_source=github&utm_medium=readme&utm_campaign=face-liveness-api-go&utm_content=contact).

Ready to build? [Get your free API key with GitHub](https://veristack.id/api/v1/auth/github?source=gh-facelive-go&next=/account).
