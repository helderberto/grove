package ui

func (m *Model) move(delta int) {
	before := m.cursor
	m.cursor += delta
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor > len(m.items)-1 {
		m.cursor = max(len(m.items)-1, 0)
	}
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
}
