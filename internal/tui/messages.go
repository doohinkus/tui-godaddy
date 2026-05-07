package tui

import "tui-godaddy-cname/internal/api"

type domainsLoadedMsg struct {
	domains []api.Domain
}

type recordsLoadedMsg struct {
	records []api.DNSRecord
}

type recordAddedMsg struct{}

type recordDeletedMsg struct{}

type credentialsSetMsg struct {
	apiKey    string
	apiSecret string
}

type errMsg struct {
	err error
}

func (e errMsg) Error() string {
	return e.err.Error()
}
