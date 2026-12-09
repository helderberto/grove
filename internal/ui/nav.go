package ui

func (m *Model) move(delta int) {
	before := m.cursor
	m.cursor = m.seek(m.cursor+delta, delta)
	m.scroll()
	if m.cursor != before {
		m.resetPreview()
	}
}

func (m *Model) scroll() {
	h := m.layout().listH
	if h < 1 {
		return
	}
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+h {
		m.offset = m.cursor - h + 1
	}
	if m.cursor > 0 && m.cursor == m.offset && m.items[m.cursor-1].Header {
		m.offset--
	}
}

func (m Model) seek(target, dir int) int {
	last := len(m.items) - 1
	if last < 0 {
		return 0
	}
	target = min(max(target, 0), last)
	step := 1
	if dir < 0 {
		step = -1
	}
	for _, s := range []int{step, -step} {
		for i := target; i >= 0 && i <= last; i += s {
			if !m.items[i].Header {
				return i
			}
		}
	}
	return m.cursor
}
