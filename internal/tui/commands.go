package tui

import (
	tea "charm.land/bubbletea/v2"
	"tui-godaddy-cname/internal/api"
)

func fetchDomains(client *api.Client) tea.Cmd {
	return func() tea.Msg {
		domains, err := client.GetDomains()
		if err != nil {
			return errMsg{err: err}
		}
		return domainsLoadedMsg{domains: domains}
	}
}

func fetchRecords(client *api.Client, domain string) tea.Cmd {
	return func() tea.Msg {
		records, err := client.GetCNAMERecords(domain)
		if err != nil {
			return errMsg{err: err}
		}
		return recordsLoadedMsg{records: records}
	}
}

func addRecord(client *api.Client, domain string, record api.DNSRecord) tea.Cmd {
	return func() tea.Msg {
		err := client.AddCNAMERecord(domain, record)
		if err != nil {
			return errMsg{err: err}
		}
		return recordAddedMsg{}
	}
}

func deleteRecord(client *api.Client, domain, name string) tea.Cmd {
	return func() tea.Msg {
		err := client.DeleteCNAMERecord(domain, name)
		if err != nil {
			return errMsg{err: err}
		}
		return recordDeletedMsg{}
	}
}
