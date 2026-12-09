package veristack

import (
	"context"
	"fmt"
	"strings"
)

// LivenessResult is the answer of POST /face/liveness.
type LivenessResult struct {
	Response
	Decision      string         `json:"decision"` // "live", "spoof" or "no_face"
	Score         *float64       `json:"score"`    // 0 to 1; nil when no face was found
	Policy        Policy         `json:"policy"`
	FacesDetected int            `json:"faces_detected"`
	CaptureChecks map[string]any `json:"capture_checks"` // can be nil
	Warnings      []string       `json:"warnings"`
}

// CheckLiveness tells a live, physically present person from a printed photo, a screen
// replay or a mask (POST /face/liveness).
func (c *Client) CheckLiveness(ctx context.Context, image Image, opts *Options) (*LivenessResult, error) {
	return decode[LivenessResult](c.postMultipart(ctx, "/face/liveness", []field{{"image", &image}}, map[string]string{"threshold": thresholdValue(threshold(opts))}))
}

// CheckLivenessBase64 is CheckLiveness with a base64 string (plain or data URL) sent as JSON.
func (c *Client) CheckLivenessBase64(ctx context.Context, b64 string, opts *Options) (*LivenessResult, error) {
	body := map[string]any{"image": imageJSON(b64)}
	if t := threshold(opts); t != nil {
		body["threshold"] = *t
	}
	return decode[LivenessResult](c.postJSON(ctx, "/face/liveness", body))
}

// CaptureIssues turns a liveness result's capture_checks into readable retake reasons, so
// you can ask for a better selfie instead of rejecting someone. It returns nil when the
// capture looks fine or the API did not report capture checks.
func CaptureIssues(checks map[string]any) []string {
	if checks == nil {
		return nil
	}
	var issues []string
	if v, ok := checks["frontal"].(bool); ok && !v {
		issues = append(issues, "look straight at the camera")
	}
	if v, _ := checks["occluded"].(bool); v {
		issues = append(issues, "face partly covered")
	}
	if v, _ := checks["eyes_closed"].(bool); v {
		issues = append(issues, "eyes closed")
	}
	if v, _ := checks["mouth_open"].(bool); v {
		issues = append(issues, "mouth open")
	}
	if v, _ := checks["small_face"].(bool); v {
		issues = append(issues, "move closer")
	}
	if checks["quality"] == "Low" {
		issues = append(issues, "low image quality")
	}
	if lum, ok := checks["luminance"].(string); ok && lum != "" && lum != "Normal" {
		issues = append(issues, strings.ToLower(lum)+" lighting")
	}
	return issues
}

// Gate turns a liveness result into an outcome for your own flow, with a reason:
// Accept (a live person), Retake (no face, or a poor capture) or Reject (a spoof on a
// good capture). A poor capture is a retake, so genuine people are not turned away by a
// bad photo.
func Gate(r *LivenessResult) (outcome, reason string) {
	switch r.Decision {
	case "live":
		return Accept, "A live person."
	case "no_face":
		return Retake, "No face found in the selfie."
	}
	if issues := CaptureIssues(r.CaptureChecks); len(issues) > 0 {
		return Retake, fmt.Sprintf("Poor capture: %s.", strings.Join(issues, ", "))
	}
	return Reject, "The selfie looks like a photo, screen or mask."
}
