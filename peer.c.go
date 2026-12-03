package main

import (
	. "github.com/kitsudotfun/kitsunet/internal"
	. "github.com/kitsudotfun/kyuubi/api/defs"
)

/*
#include <stdbool.h>
#include <stdint.h>
*/
import "C"

//export KtPeerDisconnect
func KtPeerDisconnect(id C.uint32_t) C.bool {
	err := IKtPeerDisconnect(PeerID(id))
	if err != nil {
		lastError = err
		return false
	}

	return true
}

//export GMS_KtPeerDisconnect
func GMS_KtPeerDisconnect(id C.double) C.double {
	err := IKtPeerDisconnect(PeerID(id))
	if err != nil {
		lastError = err
		return 0
	}

	return 1
}
