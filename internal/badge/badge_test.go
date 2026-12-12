// SPDX-FileCopyrightText: Copyright 2026 The Minder Authors
// SPDX-License-Identifier: Apache-2.0

package badge

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFromProfileStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		status string
		want   Status
	}{
		{"success", StatusPassing},
		{"failure", StatusFailing},
		{"error", StatusError},
		{"skipped", StatusSkipped},
		{"pending", StatusPending},
		{"", StatusPending},
		{"unknown", StatusPending},
	}

	for _, tt := range tests {
		t.Run(tt.status, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, FromProfileStatus(tt.status))
		})
	}
}

func TestFromCounts(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		total    int64
		failures int64
		errors   int64
		want     Status
	}{
		{"no evaluations", 0, 0, 0, StatusPending},
		{"all passing", 10, 0, 0, StatusPassing},
		{"failure wins over pass", 10, 2, 0, StatusFailing},
		{"error wins over failure", 10, 2, 1, StatusError},
		{"error alone", 1, 0, 1, StatusError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, FromCounts(tt.total, tt.failures, tt.errors))
		})
	}
}

func TestRender(t *testing.T) {
	t.Parallel()

	svg := Render("security-baseline", StatusPassing, "")

	assert.Contains(t, svg, `<svg xmlns="http://www.w3.org/2000/svg"`)
	assert.Contains(t, svg, `role="img"`)
	assert.Contains(t, svg, `<title>security-baseline: passing</title>`)
	assert.Contains(t, svg, `>security-baseline<`)
	assert.Contains(t, svg, `>passing<`)
	assert.Contains(t, svg, "#2ea44f")
}

func TestRenderUsesStatusColor(t *testing.T) {
	t.Parallel()

	tests := []struct {
		status Status
		color  string
	}{
		{StatusPassing, "#2ea44f"},
		{StatusFailing, "#d1242f"},
		{StatusError, "#bf8700"},
		{StatusPending, "#6e7781"},
		{StatusSkipped, "#6e7781"},
	}

	for _, tt := range tests {
		t.Run(string(tt.status), func(t *testing.T) {
			t.Parallel()
			assert.Contains(t, Render("profile", tt.status, ""), tt.color)
		})
	}
}

func TestRenderEscapesText(t *testing.T) {
	t.Parallel()

	svg := Render(`<script>alert("x")</script>`, StatusFailing, `<title>&"`)

	assert.NotContains(t, svg, "<script>")
	assert.Contains(t, svg, "&lt;script&gt;")
	assert.Contains(t, svg, `&lt;title&gt;&amp;&quot;`)
}

func TestRenderDefaultsLabel(t *testing.T) {
	t.Parallel()

	svg := Render("  ", StatusPending, "")
	assert.Contains(t, svg, ">minder<")
	assert.Contains(t, svg, `<title>minder: pending</title>`)
}

func TestRenderTruncatesLongLabel(t *testing.T) {
	t.Parallel()

	svg := Render("a-very-long-profile-name-that-goes-on-and-on-forever", StatusPassing, "")
	assert.Contains(t, svg, "a-very-long-profile-name-that-..")
	assert.NotContains(t, svg, "forever")
}

func TestTruncate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		in   string
		n    int
		want string
	}{
		{"short", 10, "short"},
		{"exactly10!", 10, "exactly10!"},
		{"this is too long", 10, "this is .."},
		{"abcd", 2, "ab"},
		{"héllo wörld", 8, "héllo .."},
	}

	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, truncate(tt.in, tt.n))
		})
	}
}
