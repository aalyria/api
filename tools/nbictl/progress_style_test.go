// Copyright (c) Aalyria Technologies, Inc., and its affiliates.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package nbictl

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

// nativeBar returns the bar uiprogress draws with the given number of its
// barWidth cells filled.
func nativeBar(filled int) string {
	cells := []byte(strings.Repeat("=", filled) + strings.Repeat("-", barWidth-filled))
	if filled > 0 && filled < barWidth {
		cells[filled-1] = '>'
	}
	cells[0], cells[barWidth-1] = '[', ']'
	return string(cells)
}

// stretchedName returns the name stretched over the given number of cells,
// which must be at least the length of the name.
func stretchedName(filled int) string {
	return "A" + strings.Repeat("a", filled-len("Aalyria")+1) + "lyria"
}

// Escape sequences of the bar's colours in 24-bit colour.
const (
	blueBold     = "\x1b[1;38;2;99;135;229m"
	deepBlueBold = "\x1b[1;38;2;60;82;124m"
	grey         = "\x1b[22;38;2;135;146;166m"
)

func TestBarCells(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		filled int
		want   string
	}{
		{name: "nothing_done", filled: 0, want: "............"},
		{name: "negative", filled: -3, want: "............"},
		{name: "first_letter", filled: 1, want: "A..........."},
		{name: "part_of_the_name", filled: 3, want: "Aal........."},
		{name: "one_short_of_the_name", filled: 6, want: "Aalyri......"},
		{name: "whole_name", filled: 7, want: "Aalyria....."},
		{name: "stretched", filled: 10, want: "Aaaaalyria.."},
		{name: "full", filled: 12, want: "Aaaaaaalyria"},
		{name: "more_than_the_width", filled: 15, want: "Aaaaaaalyria"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := string(barCells(tt.filled, 12)); got != tt.want {
				t.Errorf("barCells(%d, 12) = %q, want %q", tt.filled, got, tt.want)
			}
		})
	}
}

func TestFilledCells(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		frame      string
		wantFilled int
		wantOK     bool
	}{
		{name: "nothing_done", frame: nativeBar(0), wantFilled: 0, wantOK: true},
		{name: "one_cell_under_the_left_end", frame: nativeBar(1), wantFilled: 0, wantOK: true},
		{name: "head_only", frame: nativeBar(2), wantFilled: 1, wantOK: true},
		{name: "half", frame: nativeBar(35), wantFilled: 34, wantOK: true},
		{name: "head_in_the_last_cell", frame: nativeBar(barWidth - 1), wantFilled: barInner, wantOK: true},
		{name: "full", frame: nativeBar(barWidth), wantFilled: barInner, wantOK: true},
		{name: "text_after_the_bar", frame: nativeBar(10) + "  14% 2ms\n", wantFilled: 9, wantOK: true},
		{name: "empty_frame", frame: "", wantOK: false},
		{name: "shorter_than_a_bar", frame: nativeBar(35)[:barWidth-1], wantOK: false},
		{name: "no_left_end", frame: "=" + nativeBar(35)[1:], wantOK: false},
		{name: "no_right_end", frame: nativeBar(35)[:barWidth-1] + "-", wantOK: false},
		{name: "other_text_in_brackets", frame: "[" + strings.Repeat(" ", barInner) + "]", wantOK: false},
		{name: "fill_without_a_head", frame: "[==" + strings.Repeat("-", barInner-2) + "]", wantOK: false},
		{name: "fill_after_the_head", frame: "[=>=" + strings.Repeat("-", barInner-3) + "]", wantOK: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			gotFilled, gotOK := filledCells([]byte(tt.frame))
			if gotFilled != tt.wantFilled || gotOK != tt.wantOK {
				t.Errorf("filledCells(%q) = %d, %v, want %d, %v", tt.frame, gotFilled, gotOK, tt.wantFilled, tt.wantOK)
			}
		})
	}
}

func TestDetectBarStyle(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		isTerminal bool
		goos       string
		env        map[string]string
		want       barStyle
	}{
		{
			name:       "terminal",
			isTerminal: true,
			goos:       "linux",
			env:        map[string]string{"TERM": "xterm-256color"},
			want:       barStyle{color: barColor256, name: paletteBlue},
		},
		{
			name:       "truecolor",
			isTerminal: true,
			goos:       "linux",
			env:        map[string]string{"TERM": "xterm-256color", "COLORTERM": "truecolor"},
			want:       barStyle{color: barColorTrue, name: paletteBlue},
		},
		{
			name:       "24bit_on_a_light_background",
			isTerminal: true,
			goos:       "darwin",
			env:        map[string]string{"TERM": "xterm-256color", "COLORTERM": "24bit", "COLORFGBG": "0;15"},
			want:       barStyle{color: barColorTrue, name: paletteDeepBlue},
		},
		{
			name:       "not_a_terminal",
			isTerminal: false,
			goos:       "linux",
			env:        map[string]string{"TERM": "xterm-256color", "COLORTERM": "truecolor"},
			want:       barStyle{color: barColorNone, name: paletteBlue},
		},
		{
			name:       "no_color",
			isTerminal: true,
			goos:       "linux",
			env:        map[string]string{"TERM": "xterm-256color", "NO_COLOR": "1"},
			want:       barStyle{color: barColorNone, name: paletteBlue},
		},
		{
			name:       "dumb_terminal",
			isTerminal: true,
			goos:       "linux",
			env:        map[string]string{"TERM": "dumb"},
			want:       barStyle{color: barColorNone, name: paletteBlue},
		},
		{
			name:       "no_term",
			isTerminal: true,
			goos:       "linux",
			env:        map[string]string{},
			want:       barStyle{color: barColorNone, name: paletteBlue},
		},
		{
			name:       "windows",
			isTerminal: true,
			goos:       "windows",
			env:        map[string]string{"TERM": "xterm-256color", "COLORTERM": "truecolor"},
			want:       barStyle{color: barColorNone, name: paletteBlue},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			getenv := func(key string) string { return tt.env[key] }
			if got := detectBarStyle(tt.isTerminal, tt.goos, getenv); got != tt.want {
				t.Errorf("detectBarStyle(%v, %q, %v) = %+v, want %+v", tt.isTerminal, tt.goos, tt.env, got, tt.want)
			}
		})
	}
}

func TestNameColor(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		colorFgBg string
		want      rgb
	}{
		{name: "not_set", colorFgBg: "", want: paletteBlue},
		{name: "black_background", colorFgBg: "15;0", want: paletteBlue},
		{name: "dark_blue_background", colorFgBg: "7;4", want: paletteBlue},
		{name: "bright_black_background", colorFgBg: "15;8", want: paletteBlue},
		{name: "white_background", colorFgBg: "0;7", want: paletteDeepBlue},
		{name: "bright_white_background", colorFgBg: "0;15", want: paletteDeepBlue},
		{name: "bright_yellow_background", colorFgBg: "0;11", want: paletteDeepBlue},
		{name: "three_fields", colorFgBg: "0;default;15", want: paletteDeepBlue},
		{name: "default_background", colorFgBg: "0;default", want: paletteBlue},
		{name: "outside_the_palette", colorFgBg: "0;231", want: paletteBlue},
		{name: "not_a_number", colorFgBg: "light", want: paletteBlue},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := nameColor(tt.colorFgBg); got != tt.want {
				t.Errorf("nameColor(%q) = %#06x, want %#06x", tt.colorFgBg, got, tt.want)
			}
		})
	}
}

func TestXterm256(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		col  rgb
		want int
	}{
		{name: "black", col: 0x000000, want: 16},
		{name: "white", col: 0xffffff, want: 231},
		{name: "blue", col: paletteBlue, want: 68},
		{name: "deep_blue", col: paletteDeepBlue, want: 60},
		{name: "grey", col: paletteGrey, want: 103},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := xterm256(tt.col); got != tt.want {
				t.Errorf("xterm256(%#06x) = %d, want %d", tt.col, got, tt.want)
			}
		})
	}
}

func TestBarPainter_Write(t *testing.T) {
	t.Parallel()

	// A frame as uiprogress draws it, with 35 and none of the 70 cells filled.
	const twoBars = `upserting entities       5/10 [=================================>----------------------------------]  50% 12ms
upserting relationships  0/4  [--------------------------------------------------------------------]   0% 0s
`
	const twoBarsPlain = `upserting entities       5/10 [Aaaaaaaaaaaaaaaaaaaaaaaaaaaaalyria..................................]  50% 12ms
upserting relationships  0/4  [....................................................................]   0% 0s
`
	dots := func(n int) string { return strings.Repeat(".", n) }

	tests := []struct {
		name  string
		style barStyle
		frame string
		want  string
	}{
		{
			name:  "plain",
			style: barStyle{color: barColorNone, name: paletteBlue},
			frame: twoBars,
			want:  twoBarsPlain,
		},
		{
			name:  "truecolor",
			style: barStyle{color: barColorTrue, name: paletteBlue},
			frame: nativeBar(35) + "  50%\n",
			want:  grey + "[" + blueBold + stretchedName(34) + grey + dots(34) + "]" + sgrReset + "  50%\n",
		},
		{
			name:  "deep_blue_for_a_light_background",
			style: barStyle{color: barColorTrue, name: paletteDeepBlue},
			frame: nativeBar(35) + "  50%\n",
			want:  grey + "[" + deepBlueBold + stretchedName(34) + grey + dots(34) + "]" + sgrReset + "  50%\n",
		},
		{
			name:  "nothing_done",
			style: barStyle{color: barColorTrue, name: paletteBlue},
			frame: nativeBar(0) + "   0%\n",
			want:  grey + "[" + blueBold + grey + dots(barInner) + "]" + sgrReset + "   0%\n",
		},
		{
			name:  "full",
			style: barStyle{color: barColorTrue, name: paletteBlue},
			frame: nativeBar(barWidth) + " 100%\n",
			want:  grey + "[" + blueBold + stretchedName(barInner) + grey + "]" + sgrReset + " 100%\n",
		},
		{
			name:  "256_colours",
			style: barStyle{color: barColor256, name: paletteBlue},
			frame: nativeBar(barWidth) + " 100%\n",
			want:  "\x1b[22;38;5;103m[\x1b[1;38;5;68m" + stretchedName(barInner) + "\x1b[22;38;5;103m]" + sgrReset + " 100%\n",
		},
		{
			name:  "text_that_is_not_a_bar",
			style: barStyle{color: barColorTrue, name: paletteBlue},
			frame: "deleted [2 of 3] entities [====>\n",
			want:  "deleted [2 of 3] entities [====>\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var out bytes.Buffer
			n, err := newBarPainter(&out, tt.style).Write([]byte(tt.frame))
			if err != nil || n != len(tt.frame) {
				t.Fatalf("Write(%q) = %d, %v, want %d, nil", tt.frame, n, err, len(tt.frame))
			}
			if got := out.String(); got != tt.want {
				t.Errorf("Write(%q) wrote %q, want %q", tt.frame, got, tt.want)
			}
		})
	}
}

func TestBarPainter_WriteError(t *testing.T) {
	t.Parallel()

	frame := []byte(nativeBar(35) + "\n")
	n, err := newBarPainter(failingWriter{}, barStyle{}).Write(frame)
	if n != 0 || !errors.Is(err, errWriteFailed) {
		t.Errorf("Write(%q) = %d, %v, want 0, %v", frame, n, err, errWriteFailed)
	}
}

type fileLikeBuffer struct {
	bytes.Buffer
	fd uintptr
}

func (b *fileLikeBuffer) Fd() uintptr { return b.fd }

func TestNewBarPainter_KeepsFileDescriptor(t *testing.T) {
	t.Parallel()

	type fdWriter interface{ Fd() uintptr }

	file := &fileLikeBuffer{fd: 7}
	painter, ok := newBarPainter(file, barStyle{}).(fdWriter)
	if !ok {
		t.Fatalf("newBarPainter(file) has no Fd method, want the file's")
	}
	if got := painter.Fd(); got != file.fd {
		t.Errorf("newBarPainter(file).Fd() = %d, want %d", got, file.fd)
	}

	if _, ok := newBarPainter(&bytes.Buffer{}, barStyle{}).(fdWriter); ok {
		t.Errorf("newBarPainter(buffer) has an Fd method, want none")
	}
}

// TestSyncProgress_DrawsStretchedName intentionally does NOT call t.Parallel;
// see TestModelSync_WithProgressOn for why tests that create a progress
// renderer must not run concurrently.
func TestSyncProgress_DrawsStretchedName(t *testing.T) {
	tests := []struct {
		name  string
		style barStyle
		want  string
	}{
		{
			name:  "plain",
			style: barStyle{color: barColorNone, name: paletteBlue},
			want:  "[" + stretchedName(34) + strings.Repeat(".", 34) + "]  50%",
		},
		{
			name:  "colour",
			style: barStyle{color: barColor256, name: paletteBlue},
			want:  "[\x1b[1;38;5;68m" + stretchedName(34),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			sp := newSyncProgressTo(true, &out, tt.style)
			bar := sp.AddBar("upserting entities", 10)
			bar.IncrBy(5)
			sp.Start()
			sp.Stop()

			got := out.String()
			if !strings.Contains(got, tt.want) {
				t.Errorf("a bar at 5 of 10 was drawn as %q, want it to contain %q", got, tt.want)
			}
			if strings.Contains(got, "=>") {
				t.Errorf("a bar at 5 of 10 was drawn as %q, want no bar in uiprogress's own style", got)
			}
		})
	}
}
