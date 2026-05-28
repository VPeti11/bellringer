package main

import (
	"fmt"
	"net/http"
	"time"
	"os"
)

var edgeServer *http.Server

func startEdgeServer() {

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=UTF-8")
		fmt.Fprint(w, html2)
	})

	mux.HandleFunc("/nextring-ws", func(w http.ResponseWriter, r *http.Request) {

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()

		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()

		for range ticker.C {

			_, nextTime, found := getNextEvent()

			countdown := "--:--:--"

			if found {
				diff := time.Until(nextTime)
				if diff > 0 {
					h := int(diff.Hours())
					m := int(diff.Minutes()) % 60
					s := int(diff.Seconds()) % 60
					countdown = fmt.Sprintf("%02d:%02d:%02d", h, m, s)
				} else {
					countdown = "00:00:00"
				}
			}

			msg := map[string]string{
				"countdown": countdown,
			}

			if err := conn.WriteJSON(msg); err != nil {
				break
			}
		}
	})
	mux.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
	filePath := "br.ico"

	f, err := os.Open(filePath)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()

	stat, err := f.Stat()
	if err != nil {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "image/x-icon")
	http.ServeContent(w, r, "br.ico", stat.ModTime(), f)
	})
	
	var serverStartedAt = time.Now()
	
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		w.Header().Set("Server", "BellRinger/IWS 10.1")
		w.Header().Set("X-Backend-Server", "BellRinger/IWS 10.1 ")
		w.Header().Set("X-Started-At", serverStartedAt.Format(time.RFC3339))

		mux.ServeHTTP(w, r)
	})

	edgeServer = &http.Server{
		Addr:              "0.0.0.0:2233",
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		
	}

	go func() {
		if err := edgeServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			addLog("EDGE SERVER ERROR: " + err.Error())
		}
	}()
}