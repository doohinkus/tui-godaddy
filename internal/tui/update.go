package tui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/textinput"
	"tui-godaddy-cname/internal/api"
	"tui-godaddy-cname/internal/config"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		return m.handleKeyPress(msg)

	case domainsLoadedMsg:
		m.domains = msg.domains
		if len(m.domains) == 0 {
			m.state = StateError
			m.err = fmt.Errorf("no domains found")
		} else {
			m.state = StateDomainSelect
		}
		return m, nil

	case recordsLoadedMsg:
		m.records = msg.records
		m.updateTable()
		m.state = StateRecordList
		return m, nil

	case recordAddedMsg:
		m.statusMsg = "Record added successfully"
		return m, fetchRecords(m.apiClient, m.selectedDomain)

	case recordDeletedMsg:
		m.statusMsg = "Record deleted successfully"
		return m, fetchRecords(m.apiClient, m.selectedDomain)

	case credentialsSetMsg:
		m.config.APIKey = msg.apiKey
		m.config.APISecret = msg.apiSecret
		if !config.IsValid(m.config) {
			m.state = StateCredentials
			m.err = nil
			m.initCredentialsForm()
			return m, nil
		}
		m.apiClient = api.NewClient(m.config)
		m.state = StateLoading
		return m, fetchDomains(m.apiClient)

	case errMsg:
		m.state = StateError
		m.err = msg.err
		return m, nil

	case tea.WindowSizeMsg:
		m.table.SetWidth(msg.Width)
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m Model) handleKeyPress(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch m.state {
	case StateCredentials:
		return m.handleCredentialsKeys(msg)
	case StateDomainSelect:
		return m.handleDomainSelectKeys(msg)
	case StateRecordList:
		return m.handleRecordListKeys(msg)
	case StateAddRecord, StateEditRecord:
		return m.handleFormKeys(msg)
	case StateDeleteConfirm:
		return m.handleDeleteConfirmKeys(msg)
	case StateError:
		if msg.String() == "q" || msg.String() == "enter" {
			m.quitting = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m Model) handleDomainSelectKeys(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		m.quitting = true
		return m, tea.Quit
	case "enter":
		if len(m.domains) > 0 {
			m.selectedDomain = m.domains[m.domainCursor].Domain
			m.state = StateLoading
			return m, fetchRecords(m.apiClient, m.selectedDomain)
		}
	case "up", "k":
		if m.domainCursor > 0 {
			m.domainCursor--
		}
	case "down", "j":
		if m.domainCursor < len(m.domains)-1 {
			m.domainCursor++
		}
	}
	return m, nil
}

func (m Model) handleRecordListKeys(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		m.quitting = true
		return m, tea.Quit
	case "esc", "b":
		m.state = StateDomainSelect
		m.records = nil
		return m, nil
	case "a", "n":
		m.initAddForm()
		m.state = StateAddRecord
	case "e":
		if len(m.records) > 0 {
			m.initEditForm()
			m.state = StateEditRecord
		}
	case "d", "delete":
		if len(m.records) > 0 {
			m.state = StateDeleteConfirm
		}
	case "r":
		m.state = StateLoading
		return m, fetchRecords(m.apiClient, m.selectedDomain)
	default:
		var cmd tea.Cmd
		m.table, cmd = m.table.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m Model) handleFormKeys(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.state = StateRecordList
		return m, nil
	case "tab", "shift+tab":
		if msg.String() == "tab" {
			m.focusIndex = (m.focusIndex + 1) % len(m.textInputs)
		} else {
			m.focusIndex = (m.focusIndex - 1 + len(m.textInputs)) % len(m.textInputs)
		}
	case "enter":
		return m.saveRecord()
	}

	for i := range m.textInputs {
		if i == m.focusIndex {
			m.textInputs[i].Focus()
		} else {
			m.textInputs[i].Blur()
		}
	}

	var cmd tea.Cmd
	m.textInputs[m.focusIndex], cmd = m.textInputs[m.focusIndex].Update(msg)
	return m, cmd
}

func (m Model) handleDeleteConfirmKeys(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "n":
		m.state = StateRecordList
	case "y", "enter":
		record := m.records[m.table.Cursor()]
		m.state = StateLoading
		return m, deleteRecord(m.apiClient, m.selectedDomain, record.Name)
	}
	return m, nil
}

func (m *Model) initAddForm() {
	m.textInputs = make([]textinput.Model, 3)
	m.textInputs[0] = textinput.New()
	m.textInputs[0].Placeholder = "subdomain (e.g., www)"
	m.textInputs[0].Focus()

	m.textInputs[1] = textinput.New()
	m.textInputs[1].Placeholder = "target (e.g., example.com)"

	m.textInputs[2] = textinput.New()
	m.textInputs[2].Placeholder = "ttl (min 600, default 3600)"
	m.focusIndex = 0
}

func (m *Model) initEditForm() {
	record := m.records[m.table.Cursor()]
	m.textInputs = make([]textinput.Model, 3)
	m.textInputs[0] = textinput.New()
	m.textInputs[0].SetValue(record.Name)

	m.textInputs[1] = textinput.New()
	m.textInputs[1].SetValue(record.Data)

	m.textInputs[2] = textinput.New()
	m.textInputs[2].SetValue(fmt.Sprintf("%d", record.TTL))
	m.focusIndex = 0
}

func (m Model) saveRecord() (tea.Model, tea.Cmd) {
	record := api.DNSRecord{
		Type: "CNAME",
		Name: m.textInputs[0].Value(),
		Data: m.textInputs[1].Value(),
		TTL:  3600,
	}
	if m.textInputs[2].Value() != "" {
		fmt.Sscanf(m.textInputs[2].Value(), "%d", &record.TTL)
	}
	if record.TTL < 600 {
		record.TTL = 600
	}

	m.state = StateLoading
	return m, addRecord(m.apiClient, m.selectedDomain, record)
}

func (m *Model) initCredentialsForm() {
	m.textInputs = make([]textinput.Model, 2)
	m.textInputs[0] = textinput.New()
	m.textInputs[0].Placeholder = "GoDaddy API Key"
	m.textInputs[0].Focus()

	m.textInputs[1] = textinput.New()
	m.textInputs[1].Placeholder = "GoDaddy API Secret"
	m.textInputs[1].EchoMode = textinput.EchoPassword
	m.focusIndex = 0
}

func (m Model) handleCredentialsKeys(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "tab", "shift+tab":
		if msg.String() == "tab" {
			m.focusIndex = (m.focusIndex + 1) % len(m.textInputs)
		} else {
			m.focusIndex = (m.focusIndex - 1 + len(m.textInputs)) % len(m.textInputs)
		}
	case "enter":
		return m.saveCredentials()
	case "q", "ctrl+c":
		m.quitting = true
		return m, tea.Quit
	}

	for i := range m.textInputs {
		if i == m.focusIndex {
			m.textInputs[i].Focus()
		} else {
			m.textInputs[i].Blur()
		}
	}

	var cmd tea.Cmd
	m.textInputs[m.focusIndex], cmd = m.textInputs[m.focusIndex].Update(msg)
	return m, cmd
}

func (m Model) saveCredentials() (tea.Model, tea.Cmd) {
	return m, func() tea.Msg {
		return credentialsSetMsg{
			apiKey:    m.textInputs[0].Value(),
			apiSecret: m.textInputs[1].Value(),
		}
	}
}

func (m *Model) updateTable() {
	rows := make([]table.Row, len(m.records))
	for i, r := range m.records {
		ttl := fmt.Sprintf("%d", r.TTL)
		if ttl == "0" {
			ttl = "3600"
		}
		rows[i] = table.Row{r.Name, r.Data, ttl}
	}
	m.table.SetRows(rows)
}
