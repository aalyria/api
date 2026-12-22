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
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/gosuri/uiprogress"
)

// The filled part of a progress bar, between its brackets, spells barName.
// With fewer filled cells than the name has letters it shows that many
// leading letters. With more, the letter after the capital repeats, so the
// name stretches with progress:
//
//	[Aal...................]
//	[Aaaaaaaaaalyria.......]
const (
	barName  = "Aalyria"
	barTrack = '.'

	// barWidth is the number of cells in a bar, its two brackets included.
	barWidth = 70
	// barInner is the number of cells between the brackets.
	barInner = barWidth - 2
)

// barCells returns the cells of a bar of the given width with filled of
// them done.
func barCells(filled, width int) []byte {
	filled = min(max(filled, 0), width)
	cells := bytes.Repeat([]byte{barTrack}, width)
	if filled < len(barName) {
		copy(cells, barName[:filled])
		return cells
	}
	repeats := filled - len(barName) + 1
	cells[0] = barName[0]
	for i := range repeats {
		cells[1+i] = barName[1]
	}
	copy(cells[1+repeats:], barName[2:])
	return cells
}

// filledCells reports how many of the cells between the ends are filled in
// the bar that uiprogress drew at the start of frame, and whether frame
// starts with such a bar: a left end, fill, at most one head, empty cells
// and a right end, barWidth cells in all.
func filledCells(frame []byte) (filled int, ok bool) {
	if len(frame) < barWidth || frame[0] != uiprogress.LeftEnd || frame[barWidth-1] != uiprogress.RightEnd {
		return 0, false
	}
	inner := frame[1 : barWidth-1]
	fill := 0
	for fill < len(inner) && inner[fill] == uiprogress.Fill {
		fill++
	}
	rest := inner[fill:]
	switch {
	case len(rest) == 0:
		return fill, true
	case rest[0] == uiprogress.Head:
		// The head is the last filled cell.
		filled = fill + 1
		rest = rest[1:]
	case fill > 0:
		return 0, false
	}
	for _, cell := range rest {
		if cell != uiprogress.Empty {
			return 0, false
		}
	}
	return filled, true
}

// rgb is a colour as 0xRRGGBB.
type rgb uint32

// Colours of Aalyria's palette.
const (
	// paletteBlue keeps a contrast of at least 3:1 on white and on black.
	paletteBlue rgb = 0x6387e5
	// paletteDeepBlue has a contrast of nearly 8:1 on white and under 3:1 on
	// black.
	paletteDeepBlue rgb = 0x3c527c
	// paletteGrey keeps a contrast of at least 3:1 on white and on black.
	paletteGrey rgb = 0x8792a6
)

// channels returns the red, green and blue of c, each from 0 to 255.
func (c rgb) channels() (r, g, b int) {
	return int(c >> 16 & 0xff), int(c >> 8 & 0xff), int(c & 0xff)
}

// barColor is the colour support of the terminal a bar is written to.
type barColor int

const (
	// barColorNone draws the bar as plain text.
	barColorNone barColor = iota
	// barColor256 uses the nearest colours of the 256-colour palette.
	barColor256
	// barColorTrue uses 24-bit colour.
	barColorTrue
)

// barStyle is how bars are drawn on a terminal.
type barStyle struct {
	// color is the colour support of the terminal.
	color barColor
	// name is the colour of the name.
	name rgb
}

// detectBarStyle returns the style for the output, given whether it is a
// terminal, the operating system and the environment.
func detectBarStyle(isTerminal bool, goos string, getenv func(string) string) barStyle {
	return barStyle{
		color: detectBarColor(isTerminal, goos, getenv),
		name:  nameColor(getenv("COLORFGBG")),
	}
}

// detectBarColor returns the colour support of the output. The Windows
// console is left plain: it reads escape sequences only after a mode switch,
// and the live writer under uiprogress drives it through the console API
// instead.
func detectBarColor(isTerminal bool, goos string, getenv func(string) string) barColor {
	term := getenv("TERM")
	if !isTerminal || goos == "windows" || getenv("NO_COLOR") != "" || term == "" || term == "dumb" {
		return barColorNone
	}
	switch getenv("COLORTERM") {
	case "truecolor", "24bit":
		return barColorTrue
	}
	return barColor256
}

// nameColor returns the colour of the name on a terminal whose COLORFGBG
// variable has the given value. Some terminals report their colours there as
// "foreground;background", each a number from 0 to 15 in the 16-colour
// palette. The name is the deep blue on a background reported as light.
// Otherwise, and when the terminal does not say, it is the blue that reads
// on either.
func nameColor(colorFgBg string) rgb {
	fields := strings.Split(colorFgBg, ";")
	background, err := strconv.Atoi(fields[len(fields)-1])
	if err != nil {
		return paletteBlue
	}
	// White is 7, and 9 to 15 are the bright forms of the colours 1 to 7.
	if background == 7 || (background >= 9 && background <= 15) {
		return paletteDeepBlue
	}
	return paletteBlue
}

// Font weights of an SGR escape sequence.
const (
	sgrBold   = 1
	sgrNormal = 22
)

// sgrReset is the escape sequence that ends colour and weight.
const sgrReset = "\x1b[0m"

// sgr returns the escape sequence that selects a font weight and the
// foreground colour nearest to col that the terminal supports.
func (c barColor) sgr(weight int, col rgb) string {
	if c == barColorTrue {
		r, g, b := col.channels()
		return fmt.Sprintf("\x1b[%d;38;2;%d;%d;%dm", weight, r, g, b)
	}
	return fmt.Sprintf("\x1b[%d;38;5;%dm", weight, xterm256(col))
}

// xterm256 returns the index of the colour nearest to col in the 6x6x6 cube
// of the 256-colour palette.
func xterm256(col rgb) int {
	r, g, b := col.channels()
	return 16 + 36*cubeLevel(r) + 6*cubeLevel(g) + cubeLevel(b)
}

// cubeLevel returns which of the six intensities of the colour cube is
// nearest to v.
func cubeLevel(v int) int {
	levels := [...]int{0, 95, 135, 175, 215, 255}
	nearest := 0
	for i, level := range levels {
		if abs(v-level) < abs(v-levels[nearest]) {
			nearest = i
		}
	}
	return nearest
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// barPainter redraws the progress bars in the frames written through it as
// the stretched name and passes everything else on unchanged. It replaces a
// bar cell for cell after the live writer under uiprogress has measured the
// frame. That writer counts a line's bytes to find the lines it has to
// redraw, so colour escape sequences in the bar itself would break its
// count.
type barPainter struct {
	out io.Writer
	// name, track and reset are the escape sequences that start the name,
	// start the brackets and the track, and end the bar. All three are empty
	// when the bar is plain.
	name, track, reset string
}

// fdBarPainter is a barPainter over a file. The live writer asks its output
// for a file descriptor to move the cursor of a Windows console.
type fdBarPainter struct {
	*barPainter
	fd uintptr
}

// Fd returns the file descriptor of the underlying file.
func (p fdBarPainter) Fd() uintptr { return p.fd }

// newBarPainter returns a writer to out that redraws progress bars in the
// given style: the name in bold in the style's colour, the brackets and the
// track in grey.
func newBarPainter(out io.Writer, style barStyle) io.Writer {
	p := &barPainter{out: out}
	if style.color != barColorNone {
		p.name = style.color.sgr(sgrBold, style.name)
		p.track = style.color.sgr(sgrNormal, paletteGrey)
		p.reset = sgrReset
	}
	if f, ok := out.(interface{ Fd() uintptr }); ok {
		return fdBarPainter{barPainter: p, fd: f.Fd()}
	}
	return p
}

// Write writes frame to the underlying writer with each bar redrawn.
func (p *barPainter) Write(frame []byte) (int, error) {
	var painted bytes.Buffer
	rest := frame
	for {
		i := bytes.IndexByte(rest, uiprogress.LeftEnd)
		if i < 0 {
			break
		}
		filled, ok := filledCells(rest[i:])
		if !ok {
			painted.Write(rest[:i+1])
			rest = rest[i+1:]
			continue
		}
		painted.Write(rest[:i])
		p.paint(&painted, barCells(filled, barInner))
		rest = rest[i+barWidth:]
	}
	painted.Write(rest)
	if _, err := p.out.Write(painted.Bytes()); err != nil {
		return 0, err
	}
	return len(frame), nil
}

// paint writes one bar: a bracket, the cells, which are the name and then
// the track, and a bracket.
func (p *barPainter) paint(w *bytes.Buffer, cells []byte) {
	name := bytes.IndexByte(cells, barTrack)
	if name < 0 {
		name = len(cells)
	}
	w.WriteString(p.track)
	w.WriteByte(uiprogress.LeftEnd)
	w.WriteString(p.name)
	w.Write(cells[:name])
	w.WriteString(p.track)
	w.Write(cells[name:])
	w.WriteByte(uiprogress.RightEnd)
	w.WriteString(p.reset)
}
