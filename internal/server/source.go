package server

import (
	"crypto/rand"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/LaneBirmingham/shartifacts/internal/store"
)

type sourceHeaders struct {
	Origin, Thread      string
	outsideConversation bool
}

func sourceOf(r *http.Request) sourceHeaders {
	return sourceHeaders{Origin: strings.TrimSpace(r.Header.Get("X-Origin")), Thread: strings.TrimSpace(r.Header.Get("X-Thread"))}
}

func (s *Server) createPage(route string, h sourceHeaders, writer string, in store.Input) (store.Artifact, error) {
	start := time.Now()
	request := rand.Text()
	source, err := s.sourceForCreate(h, writer, route)
	if err != nil {
		log.Printf("action=create_page route=%s outcome=refused request=%s duration_us=%d reason=%q", route, request, time.Since(start).Microseconds(), err)
		return store.Artifact{}, err
	}
	in.Source = source
	a, err := s.Store.Save("", in)
	outcome, status := "created", "unknown"
	if err != nil {
		outcome = "save_failed"
	}
	if source != nil && source.Thread != "" {
		status = "recorded"
	}
	log.Printf("action=create_page route=%s outcome=%s request=%s duration_us=%d writer=%s page=%s", route, outcome, request, time.Since(start).Microseconds(), status, a.ID)
	return a, err
}

func (s *Server) sourceForCreate(h sourceHeaders, writer, route string) (*store.Source, error) {
	h.Thread = store.WriterThread(h.Thread)
	writer = store.WriterThread(writer)
	if h.Thread == "" {
		h.Thread = writer
	} else if writer != "" && writer != h.Thread {
		return nil, fmt.Errorf("writer_thread conflicts with X-Thread: use the creating thread")
	}
	if s.RequireSource && !h.outsideConversation {
		var missing []string
		if h.Origin == "" {
			missing = append(missing, "X-Origin")
		}
		if h.Thread == "" {
			missing = append(missing, "X-Thread")
		}
		if len(missing) > 0 {
			help := "set X-Origin to the machine label and X-Thread to the current T3CODE_THREAD_ID"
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
