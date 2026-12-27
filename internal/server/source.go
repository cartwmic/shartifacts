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

func (s *Server) sourceForCreate(h sourceHeaders, writer string) (*store.Source, error) {
	h.Thread = store.WriterThread(h.Thread)
	writer = store.WriterThread(writer)
	if h.Thread == "" {
		h.Thread = writer
	} else if writer != "" && writer != h.Thread {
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
			log.Printf("create_artifact refused: missing header %s (SHARTIFACTS_REQUIRE_SOURCE is on)", strings.Join(missing, ", "))
			return nil, fmt.Errorf("missing header %s: set X-Origin and X-Thread on the connection or supply the missing thread as writer_thread on create_artifact", strings.Join(missing, " and "))
		}
	}
	if h.Origin == "" && h.Thread == "" {
		return nil, nil
	}
	return &store.Source{Origin: h.Origin, Thread: h.Thread}, nil
}
