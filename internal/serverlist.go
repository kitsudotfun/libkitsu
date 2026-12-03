package internal

import (
	. "github.com/kitsudotfun/kyuubi/api/defs"
)

func IKtServerList() ([]Server, error) {
	var list ServerListResponse
	return list.Servers, apiCall("/server/list", sessionToken, ServerListRequest{}, &list)
}
