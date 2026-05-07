package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
)

func (m Model) View() tea.View {
	if m.quitting {
		return tea.NewView("Goodbye!\n")
	}

	var s strings.Builder

	switch m.state {
	case StateDomainSelect:
		s.WriteString(m.renderDomainSelect())
	case StateRecordList:
		s.WriteString(m.renderRecordList())
	case StateAddRecord, StateEditRecord:
		s.WriteString(m.renderForm())
	case StateDeleteConfirm:
		s.WriteString(m.renderDeleteConfirm())
	case StateLoading:
		s.WriteString(m.renderLoading())
	case StateError:
		s.WriteString(m.renderError())
	}

	return tea.NewView(s.String())
}

func (m Model) renderDomainSelect() string {
	var s strings.Builder
	s.WriteString(titleStyle.Render("Select Domain"))
	s.WriteString("\n\n")

	for i, d := range m.domains {
		cursor := "  "
		if m.domainCursor == i {
			cursor = cursorStyle.Render("> ")
		}
		s.WriteString(fmt.Sprintf("%s%s\n", cursor, domainStyle.Render(d.Domain)))
	}

	s.WriteString("\n")
	s.WriteString(helpStyle.Render("↑/↓: navigate • enter: select • q: quit"))
	return s.String()
}

func (m Model) renderRecordList() string {
	var s strings.Builder
	s.WriteString(titleStyle.Render(fmt.Sprintf("CNAME Records: %s", m.selectedDomain)))
	s.WriteString("\n")

	if m.statusMsg != "" {
		s.WriteString(statusStyle.Render(m.statusMsg) + "\n")
		m.statusMsg = ""
	}

	s.WriteString(m.table.View())
	s.WriteString("\n\n")
	s.WriteString(helpStyle.Render("a: add • e: edit • d: delete • r: refresh • b: back • q: quit"))
	return s.String()
}

func (m Model) renderForm() string {
	var s strings.Builder
	if m.state == StateAddRecord {
		s.WriteString(titleStyle.Render("Add CNAME Record"))
	} else {
		s.WriteString(titleStyle.Render("Edit CNAME Record"))
	}
	s.WriteString("\n\n")

	labels := []string{"Subdomain:", "Target:", "TTL:"}
	for i, input := range m.textInputs {
		s.WriteString(fmt.Sprintf("%s %s\n", labels[i], input.View()))
	}

	s.WriteString("\n")
	s.WriteString(helpStyle.Render("tab: next field • enter: save • esc: cancel"))
	return s.String()
}

func (m Model) renderDeleteConfirm() string {
	var s strings.Builder
	s.WriteString(titleStyle.Render("Confirm Delete"))
	s.WriteString("\n\n")
	s.WriteString(fmt.Sprintf("Delete record: %s → %s?\n\n",
		m.records[m.table.Cursor()].Name,
		m.records[m.table.Cursor()].Data))
	s.WriteString(helpStyle.Render("y: confirm • n/esc: cancel"))
	return s.String()
}

func (m Model) renderLoading() string {
	return fmt.Sprintf("\n %s Loading...\n", m.spinner.View())
}

func (m Model) renderError() string {
	return fmt.Sprintf("\n Error: %v\n\n Press q or enter to quit.\n", m.err)
}
