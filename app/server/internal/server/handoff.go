package server

import (
	"context"
	"log"
	"net/http"

	"github.com/marromugi/docslice/app/internal/dispatch"
	"github.com/marromugi/docslice/app/internal/store"
)

// paneOff is the state answered by an app that hands nothing to herdr.
const paneOff dispatch.PaneState = "off"

type handoff struct {
	State dispatch.PaneState `json:"state"`
	Note  string             `json:"note"`
	Left  bool               `json:"left"`  // something of the document is still to be written or answered
	Again bool               `json:"again"` // it can be handed to herdr again
}

// handoffOf reads where doc stands with herdr and whether there is anything to hand on again. On false it has answered
// the request. waiting is the comments sent that nothing was done about yet.
func handoffOf(w http.ResponseWriter, ctx context.Context, doc store.Document, deliveries Deliveries) (h handoff, waiting int, ok bool) {
	_, p, err := standing(doc)
	if err != nil {
		unread(w, doc, err)
		return handoff{}, 0, false
	}
	now, err := deliveries.Handoff(ctx, doc)
	if err != nil {
		log.Printf("document %d: read its pane: %v", doc.ID, err)
		http.Error(w, "herdr could not be asked about the document's pane", http.StatusBadGateway)
		return handoff{}, 0, false
	}
	h = handoff{State: now.State, Note: now.Note, Left: p.Waiting > 0 || p.State != stateWritten}
	h.Again = h.Left && doc.Kept && !h.State.Busy() && h.State != dispatch.PaneAway && h.State != paneOff
	return h, p.Waiting, true
}

// documentHandoff answers with where the document stands with herdr.
func documentHandoff(w http.ResponseWriter, r *http.Request, from Documents, deliveries Deliveries) {
	doc, ok := documentNamed(w, r, from)
	if !ok {
		return
	}
	if h, _, ok := handoffOf(w, r.Context(), doc, deliveries); ok {
		writeJSON(w, http.StatusOK, h, "the document's pane")
	}
}

// handAgain queues the document's work once more, when no job of it is on its way: the answering of the comments
// waiting, or else its slicing.
func handAgain(w http.ResponseWriter, r *http.Request, from Documents, deliveries Deliveries) {
	doc, ok := documentNamed(w, r, from)
	if !ok {
		return
	}
	h, waiting, ok := handoffOf(w, r.Context(), doc, deliveries)
	if !ok {
		return
	}
	if !h.Again {
		http.Error(w, "there is nothing to hand to herdr again", http.StatusConflict)
		return
	}
	hand := deliveries.Uploaded
	if waiting > 0 {
		if err := deliveries.BeforeSend(r.Context(), doc); err != nil {
			log.Printf("document %d: make ready to hand comments on: %v", doc.ID, err)
		}
		hand = deliveries.Sent
	}
	queued, err := hand(r.Context(), doc)
	if err != nil {
		log.Printf("document %d: hand it on again: %v", doc.ID, err)
		http.Error(w, "the document could not be handed to herdr", http.StatusInternalServerError)
		return
	}
	if !queued {
		http.Error(w, "herdr did not take the document; see that it is running", http.StatusConflict)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Queued bool `json:"queued"`
	}{true}, "that the document was handed on")
}
