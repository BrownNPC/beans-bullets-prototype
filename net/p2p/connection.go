package p2p

import (
	"log/slog"

	"github.com/pion/webrtc/v4"
)

type P2PHost struct {
	Answerer
	cfg webrtc.Configuration
	log *slog.Logger
}

func NewP2PHost(a Answerer, cfg webrtc.Configuration, logger *slog.Logger) P2PHost {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return P2PHost{Answerer: a, cfg: cfg, log: logger}
}
func (h *P2PHost) Listen() error {
	for {
		offer, err := h.Answerer.Answer()
		if err != nil {
			return err
		}
		pc, err := webrtc.NewPeerConnection(h.cfg)
		if err != nil {
			return err
		}
		go h.acceptPeer(offer, pc)
	}
}

func (h *P2PHost) acceptPeer(offer IncomingOffer, pc *webrtc.PeerConnection) {
	if err := pc.SetRemoteDescription(webrtc.SessionDescription{
		Type: webrtc.SDPTypeOffer,
		SDP:  offer.Offer,
	}); err != nil {
		h.log.Error("Failed to accept peer", "error", err)
		return
	}
	pc.OnICEConnectionStateChange(func(connectionState webrtc.ICEConnectionState) {
		if connectionState == webrtc.ICEConnectionStateFailed ||
			connectionState == webrtc.ICEConnectionStateClosed {
			_ = pc.Close()
		}
	})

	// Create channel that is blocked until ICE Gathering is complete
	gatherComplete := webrtc.GatheringCompletePromise(pc)

	answer, err := pc.CreateAnswer(nil)
	if err != nil {
		h.log.Error("Failed to create answer", "error", err)
		return
	} else if err = pc.SetLocalDescription(answer); err != nil {
		h.log.Error("Failed to set answer as local description", "error", err)
		return
	}
	// Block until ICE Gathering is complete, disabling trickle ICE
	<-gatherComplete

	// send the answer.
	offer.SendAnswer(pc.LocalDescription().SDP)
}
