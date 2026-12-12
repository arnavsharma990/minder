// SPDX-FileCopyrightText: Copyright 2026 The Minder Authors
// SPDX-License-Identifier: Apache-2.0

// Package badge renders small, self-contained SVG status badges.
package badge

import (
	"fmt"
	"strings"
)

const (
	svgHeight  = 20
	svgPadding = 10
	fontSize   = 11
	// maxLabelLength keeps a badge readable when a profile name is long.
	maxLabelLength = 32
)

// Status is the state shown on a badge.
type Status string

const (
	// StatusPassing indicates that all evaluated rules passed.
	StatusPassing Status = "passing"
	// StatusFailing indicates that at least one evaluated rule failed.
	StatusFailing Status = "failing"
	// StatusError indicates that at least one rule evaluation errored.
	StatusError Status = "error"
	// StatusPending indicates that no evaluation has completed yet.
	StatusPending Status = "pending"
	// StatusSkipped indicates that the evaluation was skipped.
	StatusSkipped Status = "skipped"
)

// FromProfileStatus maps the profile status stored in the database to a badge
// status.
func FromProfileStatus(status string) Status {
	switch status {
	case "success":
		return StatusPassing
	case "failure":
		return StatusFailing
	case "error":
		return StatusError
	case "skipped":
		return StatusSkipped
	default:
		return StatusPending
	}
}

// FromCounts derives the status of an entity-scoped badge from the latest
// evaluation counts. Errors take precedence over failures, which take
// precedence over passes.
func FromCounts(total, failures, errors int64) Status {
	switch {
	case errors > 0:
		return StatusError
	case failures > 0:
		return StatusFailing
	case total > 0:
		return StatusPassing
	default:
		return StatusPending
	}
}

// color returns the background colour used for the status section.
func (s Status) color() string {
	switch s {
	case StatusPassing:
		return "#2ea44f"
	case StatusFailing:
		return "#d1242f"
	case StatusError:
		return "#bf8700"
	default:
		return "#6e7781"
	}
}

// Render returns the SVG document for a badge.
//
// label is shown in the left section (the profile name), status in the right
// section, and title is used as the accessible name and hover tooltip.
func Render(label string, status Status, title string) string {
	label = truncate(strings.TrimSpace(label), maxLabelLength)
	if label == "" {
		label = "minder"
	}
	if title == "" {
		title = fmt.Sprintf("%s: %s", label, status)
	}

	labelWidth := textWidth(label) + svgPadding
	statusWidth := textWidth(string(status)) + svgPadding
	totalWidth := labelWidth + statusWidth

	labelX := float64(labelWidth) / 2
	statusX := float64(labelWidth) + float64(statusWidth)/2

	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" role="img" aria-label="%s">
  <title>%s</title>
  <g>
    <rect width="%d" height="%d" rx="3" fill="#555555"/>
    <rect x="%d" width="%d" height="%d" rx="3" fill="%s"/>
    <rect x="%d" width="%d" height="%d" fill="%s"/>
  </g>
  <g fill="#ffffff" text-anchor="middle" font-family="Verdana,Geneva,DejaVu Sans,sans-serif" font-size="%d">
    <text x="%.1f" y="14">%s</text>
    <text x="%.1f" y="14">%s</text>
  </g>
</svg>
`,
		totalWidth, svgHeight, escape(title),
		escape(title),
		labelWidth, svgHeight,
		labelWidth, statusWidth, svgHeight, status.color(),
		labelWidth, statusWidth-3, svgHeight, status.color(),
		fontSize,
		labelX, escape(label),
		statusX, escape(string(status)),
	)
}

// textWidth estimates the rendered width of text in pixels. ASCII characters
// are narrow; anything else is given a wider box.
func textWidth(text string) int {
	width := 0
	for _, r := range text {
		if r < 128 {
			width += 7
		} else {
			width += 12
		}
	}
	return width
}

// truncate shortens text to at most n characters.
func truncate(text string, n int) string {
	runes := []rune(text)
	if len(runes) <= n {
		return text
	}
	if n <= 2 {
		return string(runes[:n])
	}
	return string(runes[:n-2]) + ".."
}

// escape escapes text for inclusion in XML content and attributes.
func escape(text string) string {
	r := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
		"'", "&apos;",
	)
	return r.Replace(text)
}
