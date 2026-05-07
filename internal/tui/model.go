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
	StateDomainSelect AppState = iota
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

	return Model{
		state:     StateDomainSelect,
		config:    config,
		apiClient: api.NewClient(config),
		spinner:   s,
		table:     t,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		fetchDomains(m.apiClient),
	)
}
