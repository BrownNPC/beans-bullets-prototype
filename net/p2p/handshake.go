/*
# Offerer

The Offerer interface sends a full SDP offer including ICE Candidates, and recieves a full answer
that also includes ICE Candidates.

# Network ID
NetworkID is an opaque string that uniquely identifies the client.
It should be treated as an opaque string that is unique to each client.

The client includes its own NetworkID in a call to [Offerer.Offer]

The signaling server can use this value to identify which client is connecting,
route the offer to the appropriate host, and return the answer.
*/
package p2p

// NetworkID is an opaque string that uniquely identifies the client.
// It should be treated as an opaque string that is unique to each client.
type NetworkID = string

// Offerer sends an SDP Offer and gets a SDP Answer.
// both contain the complete offer/answer including all ICE candidates.
//
// NetworkID is an opaque string that uniquely identifies the client.
type Offerer interface {
	Offer(sdp string, networkId NetworkID) (sdpAnswer string, err error)
}

// IncomingOffer is the SDP offer forwarded to the Answerer.
type IncomingOffer struct {
	NetworkID
	// Offer is the full SDP offer including ICE Candidates.
	Offer string

	SendAnswer func(answer string) error
}

// An Answerer provides the capability to answer incoming offers.
type Answerer interface {
	// Connection is lost if error is returned.
	Answer() (IncomingOffer, error)
	// Identity can be implementatin dependant.
	// It is something the offerer uses to connect to the Answerer.
	// For example: a room id, a server URL, or a player's username.
	Identity() string
	Close() error
}
