package tui

import "github.com/kenyounot123/prq/internal/app"

const (
	pinnedMinHeight  = 10
	moreRowMinHeight = 5
	blankLine        = -1
)

type region struct {
	lines    []int
	heading  bool
	viewport int
	moreRow  bool
	top      int
}

type listScroll struct{ lane, rest int }

type listLayout struct {
	pinned     bool
	lane, rest region
}

func regionLines(rows []listRow, from, to int) []int {
	var lines []int
	for index := from; index < to; index++ {
		if rows[index].isHeader() {
			if index == from {
				continue
			}
			lines = append(lines, blankLine)
		}
		lines = append(lines, index)
	}
	return lines
}

func readyRowCount(rows []listRow) int {
	for index, row := range rows {
		if row.group != app.StatusReady {
			return index
		}
	}
	return len(rows)
}

func scrollingRegion(lines []int, height int) region {
	r := region{lines: lines, heading: height >= 2}
	r.viewport = max(0, height)
	if r.heading {
		r.viewport--
	}
	if len(lines) > r.viewport && height >= moreRowMinHeight {
		r.viewport--
		r.moreRow = true
	}
	return r
}

func (m Model) layout(rows []listRow, height int) listLayout {
	split := readyRowCount(rows)
	focus := m.selected
	if height < pinnedMinHeight || split == len(rows) {
		rest := scrollingRegion(regionLines(rows, 0, len(rows)), height)
		rest.top = rest.scrolledTo(rows, m.scroll.rest, focus)
		return listLayout{rest: rest}
	}

	const headingRows, gapRows = 1, 1
	laneLines := regionLines(rows, 0, split)
	restLines := regionLines(rows, split, len(rows))
	available := height - gapRows
	laneHeight := min(
		headingRows+max(1, len(laneLines)),
		max(height/2, available-headingRows-len(restLines)),
	)
	lane := scrollingRegion(laneLines, laneHeight)
	rest := scrollingRegion(restLines, available-laneHeight)
	lane.top = lane.scrolledTo(rows, m.scroll.lane, focus)
	rest.top = rest.scrolledTo(rows, m.scroll.rest, focus)
	return listLayout{pinned: true, lane: lane, rest: rest}
}

func (r region) scrolledTo(rows []listRow, top, focus int) int {
	top = min(max(top, 0), max(0, len(r.lines)-r.viewport))
	for line, row := range r.lines {
		if row != focus {
			continue
		}
		if line < top {
			top = line
		}
		if r.viewport > 0 && line >= top+r.viewport {
			top = line - r.viewport + 1
		}
		break
	}
	for top > 0 && top < len(r.lines) && !isPullRequestLine(rows, r.lines[top]) {
		top++
	}
	return top
}

func isPullRequestLine(rows []listRow, line int) bool {
	return line != blankLine && !rows[line].isHeader()
}

func (r region) visible() []int {
	return r.lines[min(r.top, len(r.lines)):min(r.top+r.viewport, len(r.lines))]
}

func (r region) hidden(rows []listRow) (above, below int) {
	for line, row := range r.lines {
		switch {
		case !isPullRequestLine(rows, row):
		case line < r.top:
			above++
		case line >= r.top+r.viewport:
			below++
		}
	}
	return above, below
}

func (m Model) settledScroll() listScroll {
	layout := m.layout(m.rows(), m.bodyHeight())
	if !layout.pinned {
		return listScroll{lane: m.scroll.lane, rest: layout.rest.top}
	}
	return listScroll{lane: layout.lane.top, rest: layout.rest.top}
}
