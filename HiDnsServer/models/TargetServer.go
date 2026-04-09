package models

import (
	"net/http"
)

type TargetServer struct {
	HostName      string
	ServerHandler http.Handler
}
