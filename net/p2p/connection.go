package p2p

import "github.com/pion/webrtc/v4"

type Connection interface {
	UnOrdered() *webrtc.DataChannel
	Ordered() *webrtc.DataChannel
	PeerConnection() *webrtc.PeerConnection
}
