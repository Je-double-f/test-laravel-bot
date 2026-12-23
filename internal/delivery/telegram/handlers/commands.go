package handlers

import (
	"monitor-bot/internal/application/interfaces"
	"monitor-bot/internal/application/usecases"
)

type Commands struct {
	ViewProfile    usecases.ViewProfile
	LinkAccount    usecases.LinkAccount
	RequestReset   usecases.RequestReset
	ListAccounts   usecases.ListAccounts
	ChangeStatus   usecases.ChangeStatus
	ListLogs       usecases.ListLogs
	LogDetails     usecases.LogDetails
	ShowStatistics usecases.ShowStatistics
	ServiceStatus  usecases.ServiceStatus
}

func New(accounts interfaces.Accounts, queries interfaces.Queries) Commands {
	return Commands{ViewProfile: usecases.ViewProfile{API: accounts},
		LinkAccount:    usecases.LinkAccount{API: accounts},
		RequestReset:   usecases.RequestReset{API: accounts},
		ListAccounts:   usecases.ListAccounts{API: accounts},
		ChangeStatus:   usecases.ChangeStatus{API: accounts},
		ListLogs:       usecases.ListLogs{API: queries},
		LogDetails:     usecases.LogDetails{API: queries},
		ShowStatistics: usecases.ShowStatistics{API: queries},
		ServiceStatus:  usecases.ServiceStatus{API: queries, Accounts: accounts}}
}
