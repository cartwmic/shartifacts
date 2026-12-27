package server

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/LaneBirmingham/shartifacts/internal/store"
)

type sourceHeaders struct{ Origin, Thread, Sender string }

func sourceOf(r *http.Request) sourceHeaders {
	h := sourceHeaders{Origin: strings.TrimSpace(r.Header.Get("X-Origin")), Thread: strings.TrimSpace(r.Header.Get("X-Thread")), Sender: agentName(r)}
	if h.Sender == "" {
		if h.Thread == "shartifact-publish" {
			h.Sender = h.Thread
		} else if ip, ok := parseForwardedAddr(r.Header.Get("X-Real-IP")); ok {
			h.Sender = ip.String()
		} else if ip, ok := parseForwardedAddr(r.RemoteAddr); ok {
			h.Sender = ip.String()
		}
	}
	return h
}

func (s *Server) createPage(route string, h sourceHeaders, writer string, in store.Input) (store.Artifact, error) {
	start := time.Now()
	request := rand.Text()
	thread := store.WriterThread(h.Thread)
	writer = store.WriterThread(writer)
	if thread == "" {
		thread = writer
	} else if writer != "" && writer != thread {
		log.Printf("action=create_page route=%s outcome=refused request=%s duration_us=%d reason=writer_conflict", route, request, time.Since(start).Microseconds())
		return store.Artifact{}, fmt.Errorf("writer_thread conflicts with X-Thread: use the creating thread")
	}
	if h.Origin != "" || thread != "" {
		in.Source = &store.Source{Origin: h.Origin, Thread: thread}
	}
	a, err := s.Store.Save("", in)
	if err != nil {
		reason := "invalid_page"
		var pathErr *os.PathError
		switch {
		case errors.Is(err, store.ErrContentTooLarge):
			reason = "content_too_large"
		case errors.As(err, &pathErr):
			reason = "storage"
		case in.Kind == store.FileKind:
			reason = "file"
		}
		log.Printf("action=create_page route=%s outcome=save_failed request=%s duration_us=%d reason=%s", route, request, time.Since(start).Microseconds(), reason)
		return store.Artifact{}, err
	}
	status := "unknown"
	if thread != "" {
		status = "recorded"
	} else if s.SenderLogDir != "" {
		logMissingWriter(s.SenderLogDir, h.Sender)
	}
	log.Printf("action=create_page route=%s outcome=created request=%s duration_us=%d writer=%s page=%s", route, request, time.Since(start).Microseconds(), status, a.ID)
	return a, nil
}

func logMissingWriter(dir, sender string) {
	if sender == "" {
		sender = "unknown"
	}
	line, _ := json.Marshal(sender)
	path := filepath.Join(dir, rand.Text()+".json")
	if err := os.WriteFile(path, append(line, '\n'), 0600); err != nil {
		log.Printf("action=log_missing_writer outcome=write_failed error=%q", err)
		return
	}
	time.AfterFunc(7*24*time.Hour, func() {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Printf("action=log_missing_writer outcome=expire_failed error=%q", err)
		}
	})
}
