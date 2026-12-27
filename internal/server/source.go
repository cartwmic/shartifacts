package server

import (
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/LaneBirmingham/shartifacts/internal/store"
)

type sourceHeaders struct{ Origin, Thread string }

func sourceOf(r *http.Request) sourceHeaders {
	return sourceHeaders{strings.TrimSpace(r.Header.Get("X-Origin")), strings.TrimSpace(r.Header.Get("X-Thread"))}
}

func (s *Server) sourceForCreate(h sourceHeaders, writer, route string) (*store.Source, error) {
	h.Thread = store.WriterThread(h.Thread)
	writer = store.WriterThread(writer)
	if h.Thread == "" {
		h.Thread = writer
	} else if writer != "" && writer != h.Thread {
		log.Printf("route=%s outcome=refused reason=writer_conflict", route)
		return nil, fmt.Errorf("writer_thread conflicts with X-Thread: use the creating thread")
	}
	if s.RequireSource {
		var missing []string
		if h.Origin == "" {
			missing = append(missing, "X-Origin")
		}
		if h.Thread == "" {
			missing = append(missing, "X-Thread")
		}
		if len(missing) > 0 {
			log.Printf("route=%s outcome=refused missing=%s", route, strings.Join(missing, ","))
			help := "set X-Origin and X-Thread on the connection"
			if route == "create_artifact" && h.Thread == "" {
				help += " or pass the current T3CODE_THREAD_ID as writer_thread with X-Origin"
			}
			return nil, fmt.Errorf("missing header %s: %s", strings.Join(missing, " and "), help)
		}
	}
	if h.Origin == "" && h.Thread == "" {
		return nil, nil
	}
	return &store.Source{Origin: h.Origin, Thread: h.Thread}, nil
}
