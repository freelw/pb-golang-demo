package main

import (
	"log"

	"github.com/r--w/pocketbase"
)

type SessionRecord struct {
	ID        string `json:"id"`
	ProjectID string `json:"project_id"`
	Duration  *int   `json:"duration"` // Duration in minutes, nil means no timeout
}

func main() {
	client := pocketbase.NewClient("https://api.lexmount.net/pb",
		pocketbase.WithAdminEmailPassword("wangli@lexmount.com", "rKNBhQkwvQtK1us"))
	collection := pocketbase.CollectionSet[SessionRecord](client, "sessions")

	stream, err := collection.Subscribe()
	if err != nil {
		log.Fatal(err)
	}
	defer stream.Unsubscribe()
	<-stream.Ready()
	for ev := range stream.Events() {
		log.Print(ev.Action, ev.Record)
	}
}
