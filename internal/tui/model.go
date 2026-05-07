package tui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/textinput"
	"tui-godaddy-cname/internal/api"
)

type AppState int

const (
	StateCredentials AppState = iota
	StateDomainSelect
	StateRecordList
	StateAddRecord
	StateEditRecord
	StateDeleteConfirm
	StateLoading
	StateError
)

type Model struct {
	state          AppState
	config         api.Config
	apiClient      *api.Client

	domains        []api.Domain
	selectedDomain string
	domainCursor   int

	records        []api.DNSRecord

	table       table.Model
	textInputs  []textinput.Model
	focusIndex  int

	spinner     spinner.Model
	err         error
	statusMsg   string

	quitting    bool
}

func NewModel(config api.Config) Model {
	s := spinner.New()
	s.Spinner = spinner.Dot

	columns := []table.Column{
		{Title: "Name", Width: 20},
		{Title: "Target", Width: 40},
		{Title: "TTL", Width: 10},
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithFocused(true),
		table.WithHeight(10),
	)

	m := Model{
		state:   StateDomainSelect,
		config:  config,
		spinner: s,
		table:   t,
	}

	if config.APIKey == "" || config.APISecret == "" {
		m.state = StateCredentials
		m.initCredentialsForm()
	} else {
		m.apiClient = api.NewClient(config)
	}

	return m
}

func (m Model) Init() tea.Cmd {
	if m.state == StateCredentials {
		return m.spinner.Tick
	}
	return tea.Batch(
		m.spinner.Tick,
		fetchDomains(m.apiClient),
	)
}
