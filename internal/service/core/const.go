package core

import "time"

const (
	StartLinkResponseTimeout  = 5 * time.Second
	FinishLinkResponseTimeout = 1 * time.Second
	FinishLinkResponseRetries = 3
	TCPRequestTimeout         = 3 * time.Second
)

const (
	SlogGroupName = "CORE"
	SlogAuthor    = "core"
)
